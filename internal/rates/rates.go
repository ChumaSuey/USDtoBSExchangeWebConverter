// Package rates aggregates Venezuelan exchange rates from external providers.
package rates

import (
	"context"
	"errors"
	"math"
	"sort"
	"sync"
	"time"
)

// Kind describes what a rate represents.
type Kind string

const (
	KindOfficial Kind = "official"
	KindMarket   Kind = "market"
)

// Rate is a single VES-per-unit quote.
type Rate struct {
	ID            string    `json:"id"`
	Currency      string    `json:"currency"`
	Source        string    `json:"source"`
	Kind          Kind      `json:"kind"`
	Value         float64   `json:"value"`
	EffectiveDate string    `json:"effective_date,omitempty"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Snapshot is the payload served to clients.
type Snapshot struct {
	FetchedAt time.Time `json:"fetched_at"`
	Stale     bool      `json:"stale"`
	BrechaPct *float64  `json:"brecha_pct"`
	Rates     []Rate    `json:"rates"`
}

// Provider fetches the rates it owns.
type Provider interface {
	Name() string
	Fetch(ctx context.Context) ([]Rate, error)
}

// ProviderConfig wires a provider to a cache duration.
type ProviderConfig struct {
	Provider Provider
	TTL      time.Duration
}

// Service aggregates and caches providers.
type Service struct {
	providers []*cachedProvider
}

// NewService builds a service from the given providers.
func NewService(configs ...ProviderConfig) *Service {
	s := &Service{}
	for _, cfg := range configs {
		ttl := cfg.TTL
		if ttl <= 0 {
			ttl = 5 * time.Minute
		}
		s.providers = append(s.providers, newCachedProvider(cfg.Provider, ttl))
	}
	return s
}

// ProviderHealth reports the cache state of one provider without hitting the network.
type ProviderHealth struct {
	Cached     bool    `json:"cached"`
	AgeSeconds float64 `json:"age_seconds"`
	LastError  string  `json:"last_error,omitempty"`
}

// Health returns the current provider state.
func (s *Service) Health() map[string]ProviderHealth {
	out := make(map[string]ProviderHealth, len(s.providers))
	for _, p := range s.providers {
		out[p.provider.Name()] = p.health()
	}
	return out
}

// Snapshot returns the aggregated rates, fetching providers concurrently when
// they have no cached data. A provider failure degrades the snapshot instead of
// failing the whole response, as long as at least one rate is available.
func (s *Service) Snapshot(ctx context.Context) (Snapshot, error) {
	type outcome struct {
		rates     []Rate
		fetchedAt time.Time
		stale     bool
		err       error
	}

	outcomes := make([]outcome, len(s.providers))
	var wg sync.WaitGroup
	for i, provider := range s.providers {
		wg.Add(1)
		go func(i int, provider *cachedProvider) {
			defer wg.Done()
			rates, fetchedAt, stale, err := provider.get(ctx)
			outcomes[i] = outcome{rates: rates, fetchedAt: fetchedAt, stale: stale, err: err}
		}(i, provider)
	}
	wg.Wait()

	var (
		snapshot   Snapshot
		oldest     time.Time
		haveRates  bool
		errorsSeen []error
	)

	for _, out := range outcomes {
		if out.err != nil {
			errorsSeen = append(errorsSeen, out.err)
			snapshot.Stale = true
			continue
		}
		if len(out.rates) == 0 {
			continue
		}
		haveRates = true
		snapshot.Rates = append(snapshot.Rates, out.rates...)
		if out.stale {
			snapshot.Stale = true
		}
		if oldest.IsZero() || out.fetchedAt.Before(oldest) {
			oldest = out.fetchedAt
		}
	}

	if !haveRates {
		if len(errorsSeen) > 0 {
			return Snapshot{}, errors.Join(errorsSeen...)
		}
		return Snapshot{}, errors.New("rates: no data available")
	}

	sortRates(snapshot.Rates)
	snapshot.FetchedAt = oldest
	snapshot.BrechaPct = brecha(snapshot.Rates)
	return snapshot, nil
}

func sortRates(rates []Rate) {
	sort.SliceStable(rates, func(i, j int) bool {
		if rates[i].Kind != rates[j].Kind {
			return rates[i].Kind == KindOfficial
		}
		if rankI, rankJ := currencyRank(rates[i].Currency), currencyRank(rates[j].Currency); rankI != rankJ {
			return rankI < rankJ
		}
		if rates[i].Currency != rates[j].Currency {
			return rates[i].Currency < rates[j].Currency
		}
		return rates[i].ID < rates[j].ID
	})
}

// currencyRank keeps USD first in the UI, then EUR, then anything else.
func currencyRank(currency string) int {
	switch currency {
	case "USD":
		return 0
	case "EUR":
		return 1
	default:
		return 2
	}
}

// brecha is the spread between the official and market USD rate, in percent.
func brecha(rates []Rate) *float64 {
	var official, market *Rate
	for i := range rates {
		rate := &rates[i]
		if rate.Currency != "USD" {
			continue
		}
		switch rate.Kind {
		case KindOfficial:
			official = rate
		case KindMarket:
			market = rate
		}
	}
	if official == nil || market == nil || official.Value <= 0 {
		return nil
	}
	value := math.Round(((market.Value-official.Value)/official.Value)*100*100) / 100
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return nil
	}
	return &value
}
