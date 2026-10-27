package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"usd-to-bs-converter/internal/rates"
)

type stubProvider struct {
	name  string
	rates []rates.Rate
	err   error
}

func (s stubProvider) Name() string { return s.name }

func (s stubProvider) Fetch(context.Context) ([]rates.Rate, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.rates, nil
}

func testRates() []rates.Rate {
	now := time.Date(2026, 10, 26, 21, 0, 0, 0, time.UTC)
	return []rates.Rate{
		{ID: "usd_bcv", Currency: "USD", Source: "BCV", Kind: rates.KindOfficial, Value: 100, EffectiveDate: "2026-10-23", UpdatedAt: now},
		{ID: "eur_bcv", Currency: "EUR", Source: "BCV", Kind: rates.KindOfficial, Value: 120, EffectiveDate: "2026-10-23", UpdatedAt: now},
		{ID: "usd_paralelo", Currency: "USD", Source: "Paralelo", Kind: rates.KindMarket, Value: 120, UpdatedAt: now},
	}
}

func newTestAPI(t *testing.T, provider rates.Provider) *API {
	t.Helper()

	staticDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("<!doctype html><title>app</title>"), 0o600); err != nil {
		t.Fatalf("write index: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(staticDir, "assets"), 0o755); err != nil {
		t.Fatalf("mkdir assets: %v", err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, "assets", "app.js"), []byte("console.log(1)"), 0o600); err != nil {
		t.Fatalf("write asset: %v", err)
	}

	service := rates.NewService(rates.ProviderConfig{Provider: provider, TTL: time.Minute})
	return &API{rates: service, staticDir: staticDir, version: "test"}
}

func doRequest(handler http.Handler, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, nil)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestRatesEndpointReturnsSnapshot(t *testing.T) {
	api := newTestAPI(t, stubProvider{name: "stub", rates: testRates()})
	handler := newHandler(api, "")

	response := doRequest(handler, http.MethodGet, "/api/rates", nil)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got := response.Header().Get("Cache-Control"); !strings.Contains(got, "max-age=30") {
		t.Errorf("Cache-Control = %q, want max-age=30", got)
	}

	var snapshot rates.Snapshot
	if err := json.Unmarshal(response.Body.Bytes(), &snapshot); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(snapshot.Rates) != 3 {
		t.Errorf("len(rates) = %d, want 3", len(snapshot.Rates))
	}
	if snapshot.BrechaPct == nil || *snapshot.BrechaPct != 20 {
		t.Errorf("brecha_pct = %v, want 20", snapshot.BrechaPct)
	}
}

func TestRatesEndpointRejectsPost(t *testing.T) {
	api := newTestAPI(t, stubProvider{name: "stub", rates: testRates()})
	response := doRequest(newHandler(api, ""), http.MethodPost, "/api/rates", nil)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", response.Code)
	}
}

func TestRatesEndpointFailsWhenUpstreamIsDown(t *testing.T) {
	api := newTestAPI(t, stubProvider{name: "stub", err: errors.New("down")})
	response := doRequest(newHandler(api, ""), http.MethodGet, "/api/rates", nil)

	if response.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", response.Code)
	}
	if !strings.Contains(response.Body.String(), "rates_unavailable") {
		t.Errorf("body = %q, want rates_unavailable", response.Body.String())
	}
}

func TestUnknownAPIPathReturnsJSON404(t *testing.T) {
	api := newTestAPI(t, stubProvider{name: "stub", rates: testRates()})
	response := doRequest(newHandler(api, ""), http.MethodGet, "/api/nope", nil)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", response.Code)
	}
	if !strings.Contains(response.Body.String(), "not_found") {
		t.Errorf("body = %q, want not_found", response.Body.String())
	}
}

func TestHealthEndpointReportsProviderState(t *testing.T) {
	api := newTestAPI(t, stubProvider{name: "stub", rates: testRates()})
	handler := newHandler(api, "")

	degraded := doRequest(handler, http.MethodGet, "/healthz", nil)
	var health healthResponse
	if err := json.Unmarshal(degraded.Body.Bytes(), &health); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if health.Status != "degraded" {
		t.Errorf("status = %q, want degraded before first fetch", health.Status)
	}

	doRequest(handler, http.MethodGet, "/api/rates", nil)

	ok := doRequest(handler, http.MethodGet, "/healthz", nil)
	if err := json.Unmarshal(ok.Body.Bytes(), &health); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if health.Status != "ok" {
		t.Errorf("status = %q, want ok", health.Status)
	}
	if !health.Providers["stub"].Cached {
		t.Error("providers[stub].Cached = false, want true")
	}
}

func TestHealthIncludesProviderError(t *testing.T) {
	api := newTestAPI(t, stubProvider{name: "stub", err: errors.New("451 blocked")})
	handler := newHandler(api, "")

	doRequest(handler, http.MethodGet, "/api/rates", nil)
	response := doRequest(handler, http.MethodGet, "/healthz", nil)

	var health healthResponse
	if err := json.Unmarshal(response.Body.Bytes(), &health); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if health.Status != "degraded" {
		t.Errorf("status = %q, want degraded", health.Status)
	}
	if !strings.Contains(health.Providers["stub"].LastError, "451") {
		t.Errorf("last_error = %q, want the upstream error", health.Providers["stub"].LastError)
	}
}

func TestStaticAssetsAndSPAFallback(t *testing.T) {
	api := newTestAPI(t, stubProvider{name: "stub", rates: testRates()})
	handler := newHandler(api, "")

	index := doRequest(handler, http.MethodGet, "/", nil)
	if index.Code != http.StatusOK || !strings.Contains(index.Body.String(), "<title>app</title>") {
		t.Fatalf("GET / = %d %q", index.Code, index.Body.String())
	}
	if got := index.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("index Cache-Control = %q, want no-cache", got)
	}

	asset := doRequest(handler, http.MethodGet, "/assets/app.js", nil)
	if asset.Code != http.StatusOK {
		t.Fatalf("GET /assets/app.js = %d", asset.Code)
	}
	if got := asset.Header().Get("Cache-Control"); !strings.Contains(got, "immutable") {
		t.Errorf("asset Cache-Control = %q, want immutable", got)
	}

	spa := doRequest(handler, http.MethodGet, "/tasas", nil)
	if spa.Code != http.StatusOK || !strings.Contains(spa.Body.String(), "<title>app</title>") {
		t.Errorf("SPA fallback = %d %q", spa.Code, spa.Body.String())
	}

	missing := doRequest(handler, http.MethodGet, "/assets/missing.js", nil)
	if missing.Code != http.StatusNotFound {
		t.Errorf("missing asset = %d, want 404", missing.Code)
	}
}

func TestIndexExplainsMissingBuild(t *testing.T) {
	service := rates.NewService(rates.ProviderConfig{
		Provider: stubProvider{name: "stub", rates: testRates()},
		TTL:      time.Minute,
	})
	api := &API{rates: service, staticDir: t.TempDir(), version: "test"}

	response := doRequest(newHandler(api, ""), http.MethodGet, "/", nil)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", response.Code)
	}
	if !strings.Contains(response.Body.String(), "pnpm build") {
		t.Errorf("body = %q, want build hint", response.Body.String())
	}
}

func TestSecurityHeaders(t *testing.T) {
	api := newTestAPI(t, stubProvider{name: "stub", rates: testRates()})
	response := doRequest(newHandler(api, ""), http.MethodGet, "/api/rates", nil)

	if response.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("missing nosniff header")
	}
	if response.Header().Get("Referrer-Policy") == "" {
		t.Error("missing Referrer-Policy")
	}
	if !strings.Contains(response.Header().Get("Content-Security-Policy"), "default-src 'self'") {
		t.Error("missing CSP")
	}
}

func TestCORSOnlyWhenConfigured(t *testing.T) {
	api := newTestAPI(t, stubProvider{name: "stub", rates: testRates()})

	sameOrigin := doRequest(newHandler(api, ""), http.MethodGet, "/api/rates", nil)
	if got := sameOrigin.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want empty", got)
	}

	handler := newHandler(api, "https://web.example")
	preflight := doRequest(handler, http.MethodOptions, "/api/rates", map[string]string{
		"Origin": "https://web.example",
	})
	if preflight.Code != http.StatusNoContent {
		t.Errorf("preflight status = %d, want 204", preflight.Code)
	}
	if got := preflight.Header().Get("Access-Control-Allow-Origin"); got != "https://web.example" {
		t.Errorf("Access-Control-Allow-Origin = %q", got)
	}

	other := doRequest(handler, http.MethodGet, "/api/rates", map[string]string{
		"Origin": "https://evil.example",
	})
	if got := other.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("unexpected CORS header for foreign origin: %q", got)
	}
}
