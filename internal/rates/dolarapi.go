package rates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	dolarAPIBaseURL = "https://ve.dolarapi.com/v1"
	maxBodyBytes    = 1 << 20
)

// Venezuela has no daylight saving time.
var caracas = time.FixedZone("VET", -4*60*60)

// DolarAPI reads official BCV rates (and the USD parallel reference) from
// ve.dolarapi.com.
type DolarAPI struct {
	BaseURL string
	Client  *http.Client
	Now     func() time.Time
}

// Name identifies the provider in health output and logs.
func (p *DolarAPI) Name() string { return "dolarapi" }

type apiRate struct {
	Moneda             string  `json:"moneda"`
	Fuente             string  `json:"fuente"`
	Nombre             string  `json:"nombre"`
	Promedio           float64 `json:"promedio"`
	FechaActualizacion string  `json:"fechaActualizacion"`
}

type fetchSpec struct {
	path     string
	currency string
}

// Fetch requests USD and EUR concurrently. A partial response is preferred over
// failing everything: as long as one usable rate survives, no error is returned.
func (p *DolarAPI) Fetch(ctx context.Context) ([]Rate, error) {
	specs := []fetchSpec{
		{path: "/dolares", currency: "USD"},
		{path: "/euros", currency: "EUR"},
	}

	type result struct {
		rates []Rate
		err   error
	}
	results := make([]result, len(specs))

	var wg sync.WaitGroup
	for i, spec := range specs {
		wg.Add(1)
		go func(i int, spec fetchSpec) {
			defer wg.Done()
			rates, err := p.fetchCurrency(ctx, spec)
			results[i] = result{rates: rates, err: err}
		}(i, spec)
	}
	wg.Wait()

	var (
		all  []Rate
		errs []error
	)
	for _, res := range results {
		all = append(all, res.rates...)
		if res.err != nil {
			errs = append(errs, res.err)
		}
	}

	if len(all) > 0 {
		for _, err := range errs {
			slog.Warn("dolarapi partial failure", "error", err)
		}
		return all, nil
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("dolarapi: no usable rates: %w", errors.Join(errs...))
	}
	return nil, errors.New("dolarapi: response contained no usable rates")
}

func (p *DolarAPI) fetchCurrency(ctx context.Context, spec fetchSpec) ([]Rate, error) {
	base := strings.TrimRight(p.BaseURL, "/")
	if base == "" {
		base = dolarAPIBaseURL
	}
	url := base + spec.path

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("dolarapi: build request %s: %w", spec.path, err)
	}
	req.Header.Set("Accept", "application/json")

	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("dolarapi: fetch %s: %w", spec.path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, maxBodyBytes))
		return nil, fmt.Errorf("dolarapi: fetch %s: unexpected status %d", spec.path, resp.StatusCode)
	}

	var entries []apiRate
	decoder := json.NewDecoder(io.LimitReader(resp.Body, maxBodyBytes))
	if err := decoder.Decode(&entries); err != nil {
		return nil, fmt.Errorf("dolarapi: decode %s: %w", spec.path, err)
	}

	now := time.Now().UTC()
	if p.Now != nil {
		now = p.Now().UTC()
	}

	rates := make([]Rate, 0, len(entries))
	for _, entry := range entries {
		if rate, ok := p.toRate(entry, spec.currency, now); ok {
			rates = append(rates, rate)
		}
	}
	return rates, nil
}

func (p *DolarAPI) toRate(entry apiRate, currency string, now time.Time) (Rate, bool) {
	if !strings.EqualFold(entry.Moneda, currency) {
		return Rate{}, false
	}
	if entry.Promedio <= 0 || math.IsNaN(entry.Promedio) || math.IsInf(entry.Promedio, 0) {
		return Rate{}, false
	}

	rate := Rate{
		Currency:  currency,
		Value:     entry.Promedio,
		UpdatedAt: now,
	}

	switch strings.ToLower(entry.Fuente) {
	case "oficial":
		rate.ID = strings.ToLower(currency) + "_bcv"
		rate.Source = "BCV"
		rate.Kind = KindOfficial
	case "paralelo":
		// The parallel reference is only meaningful for USD in this app.
		if currency != "USD" {
			return Rate{}, false
		}
		rate.ID = "usd_paralelo"
		rate.Source = "Paralelo"
		rate.Kind = KindMarket
	default:
		return Rate{}, false
	}

	if parsed, err := time.Parse(time.RFC3339, entry.FechaActualizacion); err == nil {
		rate.UpdatedAt = parsed
		if rate.Kind == KindOfficial {
			rate.EffectiveDate = parsed.In(caracas).Format("2006-01-02")
		}
	}

	return rate, true
}
