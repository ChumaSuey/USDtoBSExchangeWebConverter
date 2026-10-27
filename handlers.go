package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"usd-to-bs-converter/internal/rates"
)

// API holds the HTTP dependencies.
type API struct {
	rates     *rates.Service
	staticDir string
	version   string
}

type apiError struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

type healthResponse struct {
	Status    string                          `json:"status"`
	Version   string                          `json:"version"`
	Providers map[string]rates.ProviderHealth `json:"providers"`
}

func newHandler(api *API, allowedOrigin string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/rates", api.handleRates)
	mux.HandleFunc("GET /healthz", api.handleHealth)
	mux.HandleFunc("GET /", api.handleIndex)

	var handler http.Handler = mux
	handler = securityHeaders(handler)
	handler = logRequests(handler)
	handler = recoverPanics(handler)
	handler = cors(allowedOrigin, handler)
	return handler
}

func (a *API) handleRates(w http.ResponseWriter, r *http.Request) {
	snapshot, err := a.rates.Snapshot(r.Context())
	if err != nil {
		slog.Error("rate snapshot failed", "error", err)
		writeJSON(w, http.StatusBadGateway, apiError{
			Error:   "rates_unavailable",
			Message: "No se pudieron obtener las tasas en este momento.",
		})
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=300")
	writeJSON(w, http.StatusOK, snapshot)
}

func (a *API) handleHealth(w http.ResponseWriter, _ *http.Request) {
	providers := a.rates.Health()
	status := "ok"
	for _, provider := range providers {
		if !provider.Cached || provider.LastError != "" {
			status = "degraded"
			break
		}
	}

	writeJSON(w, http.StatusOK, healthResponse{
		Status:    status,
		Version:   a.version,
		Providers: providers,
	})
}

// handleIndex serves built assets and falls back to index.html for client-side
// routes. API paths never reach the SPA fallback.
func (a *API) handleIndex(w http.ResponseWriter, r *http.Request) {
	urlPath := path.Clean("/" + r.URL.Path)

	if strings.HasPrefix(urlPath, "/api/") {
		writeJSON(w, http.StatusNotFound, apiError{
			Error:   "not_found",
			Message: "Ruta no encontrada.",
		})
		return
	}

	if file, ok := a.staticFile(urlPath); ok {
		setStaticCache(w, urlPath)
		http.ServeFile(w, r, file)
		return
	}

	// Do not serve the SPA shell for missing assets.
	if path.Ext(urlPath) != "" {
		http.NotFound(w, r)
		return
	}

	index := filepath.Join(a.staticDir, "index.html")
	info, err := os.Stat(index)
	if err != nil || info.IsDir() {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprint(w, "La interfaz no está compilada.\n\n"+
			"Desarrollo: cd frontend && pnpm dev\n"+
			"Producción: cd frontend && pnpm build\n")
		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, index)
}

func (a *API) staticFile(urlPath string) (string, bool) {
	if a.staticDir == "" {
		return "", false
	}
	cleaned := strings.TrimPrefix(urlPath, "/")
	if cleaned == "" {
		return "", false
	}

	base, err := filepath.Abs(a.staticDir)
	if err != nil {
		return "", false
	}
	full, err := filepath.Abs(filepath.Join(base, filepath.FromSlash(cleaned)))
	if err != nil {
		return "", false
	}
	if full != base && !strings.HasPrefix(full, base+string(os.PathSeparator)) {
		return "", false
	}

	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		return "", false
	}
	return full, true
}

func setStaticCache(w http.ResponseWriter, urlPath string) {
	switch {
	case strings.HasPrefix(urlPath, "/assets/"):
		// Vite fingerprints asset names, so they are safe to cache forever.
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	default:
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("encode response", "error", err)
	}
}

func securityHeaders(next http.Handler) http.Handler {
	const csp = "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; " +
		"script-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", csp)
		next.ServeHTTP(w, r)
	})
}

func cors(allowedOrigin string, next http.Handler) http.Handler {
	if allowedOrigin == "" {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == allowedOrigin {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		slog.Info("http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("panic recovered", "path", r.URL.Path, "panic", recovered, "stack", string(debug.Stack()))
				writeJSON(w, http.StatusInternalServerError, apiError{
					Error:   "internal_error",
					Message: "Ocurrió un error inesperado.",
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
