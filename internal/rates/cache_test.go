package rates

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}

func TestCachedProviderServesFreshDataWithoutRefetching(t *testing.T) {
	provider := &fakeProvider{name: "fake", rates: sampleRates()}
	cached := newCachedProvider(provider, time.Hour)

	first, _, stale, err := cached.get(context.Background())
	if err != nil {
		t.Fatalf("get() error = %v", err)
	}
	if stale {
		t.Error("stale = true on first fetch, want false")
	}
	if len(first) != 3 {
		t.Fatalf("len(rates) = %d, want 3", len(first))
	}

	if _, _, _, err := cached.get(context.Background()); err != nil {
		t.Fatalf("second get() error = %v", err)
	}
	if calls := provider.callCount(); calls != 1 {
		t.Errorf("provider calls = %d, want 1", calls)
	}
}

func TestCachedProviderReturnsStaleDataAndRevalidates(t *testing.T) {
	clock := newFakeClock()
	provider := &fakeProvider{name: "fake", rates: sampleRates()}
	cached := newCachedProvider(provider, time.Minute)
	cached.now = clock.Now

	if _, _, _, err := cached.get(context.Background()); err != nil {
		t.Fatalf("get() error = %v", err)
	}

	clock.Advance(2 * time.Minute)

	rates, _, stale, err := cached.get(context.Background())
	if err != nil {
		t.Fatalf("stale get() error = %v", err)
	}
	if !stale {
		t.Error("stale = false, want true")
	}
	if len(rates) != 3 {
		t.Errorf("len(rates) = %d, want 3", len(rates))
	}

	waitFor(t, func() bool { return provider.callCount() == 2 })
	waitFor(t, func() bool {
		health := cached.health()
		return health.Cached && health.AgeSeconds < 1
	})
}

func TestCachedProviderKeepsDataWhenRefreshFails(t *testing.T) {
	clock := newFakeClock()
	provider := &fakeProvider{name: "fake", rates: sampleRates()}
	cached := newCachedProvider(provider, time.Minute)
	cached.now = clock.Now

	if _, _, _, err := cached.get(context.Background()); err != nil {
		t.Fatalf("get() error = %v", err)
	}

	provider.setError(errors.New("boom"))
	clock.Advance(2 * time.Minute)

	rates, _, stale, err := cached.get(context.Background())
	if err != nil {
		t.Fatalf("stale get() error = %v", err)
	}
	if !stale || len(rates) != 3 {
		t.Fatalf("stale = %v, len(rates) = %d; want stale with 3 rates", stale, len(rates))
	}

	waitFor(t, func() bool { return cached.health().LastError != "" })
	health := cached.health()
	if !health.Cached {
		t.Error("Cached = false, want true")
	}
	if health.LastError != "boom" {
		t.Errorf("LastError = %q, want %q", health.LastError, "boom")
	}
}

func TestCachedProviderReturnsErrorWhenNoData(t *testing.T) {
	provider := &fakeProvider{name: "fake", err: errors.New("down")}
	cached := newCachedProvider(provider, time.Minute)

	if _, _, _, err := cached.get(context.Background()); err == nil {
		t.Fatal("get() error = nil, want error")
	}
}
