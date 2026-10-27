package rates

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeProvider struct {
	name string

	mu    sync.Mutex
	rates []Rate
	err   error
	calls int
}

func (p *fakeProvider) Name() string { return p.name }

func (p *fakeProvider) Fetch(context.Context) ([]Rate, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	if p.err != nil {
		return nil, p.err
	}
	return append([]Rate(nil), p.rates...), nil
}

func (p *fakeProvider) setError(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.err = err
}

func (p *fakeProvider) callCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

func sampleRates() []Rate {
	now := time.Date(2026, 10, 26, 21, 0, 0, 0, time.UTC)
	return []Rate{
		{ID: "usd_bcv", Currency: "USD", Source: "BCV", Kind: KindOfficial, Value: 100, EffectiveDate: "2026-10-23", UpdatedAt: now},
		{ID: "eur_bcv", Currency: "EUR", Source: "BCV", Kind: KindOfficial, Value: 120, EffectiveDate: "2026-10-23", UpdatedAt: now},
		{ID: "usd_paralelo", Currency: "USD", Source: "Paralelo", Kind: KindMarket, Value: 120, UpdatedAt: now},
	}
}

func TestSnapshotSortsRatesAndComputesBrecha(t *testing.T) {
	provider := &fakeProvider{name: "fake", rates: sampleRates()}
	service := NewService(ProviderConfig{Provider: provider, TTL: time.Hour})

	snapshot, err := service.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("Snapshot() error = %v", err)
	}

	if len(snapshot.Rates) != 3 {
		t.Fatalf("len(rates) = %d, want 3", len(snapshot.Rates))
	}
	wantIDs := []string{"usd_bcv", "eur_bcv", "usd_paralelo"}
	for i, want := range wantIDs {
		if snapshot.Rates[i].ID != want {
			t.Errorf("rates[%d].ID = %q, want %q", i, snapshot.Rates[i].ID, want)
		}
	}

	if snapshot.BrechaPct == nil {
		t.Fatal("BrechaPct = nil, want 20")
	}
	if got := *snapshot.BrechaPct; got != 20 {
		t.Errorf("BrechaPct = %v, want 20", got)
	}
	if snapshot.Stale {
		t.Error("Stale = true, want false")
	}
	if snapshot.FetchedAt.IsZero() {
		t.Error("FetchedAt is zero")
	}
}

func TestSnapshotWithoutMarketRateHasNoBrecha(t *testing.T) {
	provider := &fakeProvider{name: "fake", rates: sampleRates()[:2]}
	service := NewService(ProviderConfig{Provider: provider, TTL: time.Hour})

	snapshot, err := service.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("Snapshot() error = %v", err)
	}
	if snapshot.BrechaPct != nil {
		t.Errorf("BrechaPct = %v, want nil", *snapshot.BrechaPct)
	}
}

func TestSnapshotDegradesOnPartialFailure(t *testing.T) {
	good := &fakeProvider{name: "good", rates: sampleRates()}
	bad := &fakeProvider{name: "bad", err: errors.New("upstream down")}
	service := NewService(
		ProviderConfig{Provider: good, TTL: time.Hour},
		ProviderConfig{Provider: bad, TTL: time.Hour},
	)

	snapshot, err := service.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("Snapshot() error = %v", err)
	}
	if len(snapshot.Rates) != 3 {
		t.Errorf("len(rates) = %d, want 3", len(snapshot.Rates))
	}
	if !snapshot.Stale {
		t.Error("Stale = false, want true when a provider fails")
	}

	health := service.Health()
	if health["bad"].LastError == "" {
		t.Error("health[bad].LastError is empty")
	}
	if !health["good"].Cached {
		t.Error("health[good].Cached = false, want true")
	}
}

func TestSnapshotFailsWhenNoRatesAreAvailable(t *testing.T) {
	provider := &fakeProvider{name: "fake", err: errors.New("upstream down")}
	service := NewService(ProviderConfig{Provider: provider, TTL: time.Hour})

	if _, err := service.Snapshot(context.Background()); err == nil {
		t.Fatal("Snapshot() error = nil, want error")
	}
}

func TestBrechaGuardsAgainstZeroAndMissingRates(t *testing.T) {
	zero := []Rate{
		{Currency: "USD", Kind: KindOfficial, Value: 0},
		{Currency: "USD", Kind: KindMarket, Value: 120},
	}
	if got := brecha(zero); got != nil {
		t.Errorf("brecha(zero) = %v, want nil", *got)
	}

	missing := []Rate{{Currency: "USD", Kind: KindOfficial, Value: 100}}
	if got := brecha(missing); got != nil {
		t.Errorf("brecha(missing) = %v, want nil", *got)
	}
}
