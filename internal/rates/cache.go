package rates

import (
	"context"
	"log/slog"
	"math"
	"sync"
	"time"
)

// staleRevalidateTimeout bounds the background refresh of stale data.
const staleRevalidateTimeout = 10 * time.Second

type cachedProvider struct {
	provider Provider
	ttl      time.Duration
	now      func() time.Time

	mu         sync.Mutex
	rates      []Rate
	fetchedAt  time.Time
	haveData   bool
	refreshing bool
	lastErr    string

	fetchMu sync.Mutex
}

func newCachedProvider(provider Provider, ttl time.Duration) *cachedProvider {
	return &cachedProvider{
		provider: provider,
		ttl:      ttl,
		now:      time.Now,
	}
}

// get returns cached rates when fresh. When the data is stale it is returned
// immediately while a background refresh runs (stale-while-revalidate). With no
// data at all the fetch is synchronous and single-flighted.
func (c *cachedProvider) get(ctx context.Context) ([]Rate, time.Time, bool, error) {
	c.mu.Lock()
	if c.haveData {
		fresh := c.now().Sub(c.fetchedAt) < c.ttl
		rates, fetchedAt := c.rates, c.fetchedAt
		if fresh {
			c.mu.Unlock()
			return rates, fetchedAt, false, nil
		}
		if !c.refreshing {
			c.refreshing = true
			go c.refresh()
		}
		c.mu.Unlock()
		return rates, fetchedAt, true, nil
	}
	c.mu.Unlock()

	if err := c.load(ctx); err != nil {
		return nil, time.Time{}, false, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rates, c.fetchedAt, false, nil
}

func (c *cachedProvider) load(ctx context.Context) error {
	c.fetchMu.Lock()
	defer c.fetchMu.Unlock()

	// Another request may have filled the cache while we waited for the lock.
	c.mu.Lock()
	if c.haveData && c.now().Sub(c.fetchedAt) < c.ttl {
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()

	rates, err := c.provider.Fetch(ctx)

	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		c.lastErr = err.Error()
		if c.haveData {
			// Keep serving the previous snapshot.
			return nil
		}
		return err
	}
	if len(rates) == 0 {
		err := errNoRates
		c.lastErr = err.Error()
		if c.haveData {
			return nil
		}
		return err
	}

	c.rates = rates
	c.fetchedAt = c.now()
	c.haveData = true
	c.lastErr = ""
	return nil
}

func (c *cachedProvider) refresh() {
	defer func() {
		c.mu.Lock()
		c.refreshing = false
		c.mu.Unlock()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), staleRevalidateTimeout)
	defer cancel()

	if err := c.load(ctx); err != nil {
		slog.Warn("rate refresh failed", "provider", c.provider.Name(), "error", err)
	}
}

func (c *cachedProvider) health() ProviderHealth {
	c.mu.Lock()
	defer c.mu.Unlock()

	health := ProviderHealth{Cached: c.haveData, LastError: c.lastErr}
	if c.haveData {
		health.AgeSeconds = math.Round(c.now().Sub(c.fetchedAt).Seconds()*10) / 10
	}
	return health
}
