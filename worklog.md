# Worklog

- **Project:** Conversor BCV (`USDtoBSExchangeWebConverter`)
- **Date:** 2026-10-26
- **Status:** Phase 1 (mobile-first rework) complete and verified locally. Committed and pushed to GitHub. Not deployed yet.
- **Repo state:** committed on `main` (`origin` configured).

---

## 1. Goal

Turn the original 400 px demo card into a **mobile-first “Al Cambio lite”**: open the page, type an amount, get the correct BCV conversion with the rate's effective date, and copy/share it. No accounts, ads, app promo, or charts.

The UX baseline is the Tollcalcweb phone shell: narrow column, sticky header, sticky result bar, big touch targets, light/dark themes, safe-area handling.

## 2. Before / after

**Before**

- One fixed 400 px card with ~90 inline style objects.
- Direction toggle VES↔USD only, always returning three mixed-currency results (USD, EUR, USD) from one call.
- `/api/convert` fetched three upstream rates **per keystroke**, sequentially, with no timeout or cache.
- `NaN`/`Inf`/zero-rate inputs could produce an empty 200 response; JSON errors were labelled `text/plain`.
- Vite template CSS (`#root` 1126 px, hero/counter styles), unused assets, no tests.
- Rate date (`fechaActualizacion`) fetched but never shown.

**After**

- Single mobile column, sticky header + sticky result bar, CSS-variable theming, phone-mode preview on desktop.
- Pair calculator (VES↔USD, VES↔EUR, USD↔EUR via VES) with one row per source, tap-to-promote to the result bar.
- One endpoint (`GET /api/rates`) returning a cached snapshot; the browser does the math, so typing is instant and offline-friendly.
- Rates show **“Vigente desde”** (BCV) vs **“Actualizado”** (paralelo), plus brecha.
- Copy/share, stale/error states, persisted theme/pair/amount, keyboard shortcuts.
- 24 Go tests + 18 Vitest tests.

## 3. Decisions

| Area | Decision |
|---|---|
| Product | Al Cambio “lite”: calculator-first, no accounts/ads/charts |
| UX | Tollcalcweb phone shell, own branding |
| Interface | Hybrid: choose pair, show all sources for the same target currency |
| Data (now) | BCV USD/EUR + paralelo from DolarAPI |
| Data (deferred in phase 1) | Binance P2P USDT — discarded in phase 1.5 (see §14) |
| Backend | One `GET /api/rates` snapshot; `/api/convert` removed |
| Math | Client-side in `lib/convert.js` |
| Deploy | Render static site + Starter API, Virginia (not deployed) |
| History | Deferred (needs persistence) |

## 4. Architecture

```
Browser ──► Render Static Site (CDN) ──► convert.js
                  │
                  └─ GET /api/rates ──► Go API ──► DolarAPI
                                          │
                                          └─ in-memory cache (5 min,
                                             stale-while-revalidate)
```

- The frontend paints the last snapshot from `localStorage` immediately, then refreshes.
- The API fetches DolarAPI USD and EUR concurrently, assembles one normalized snapshot, and caches it.
- Conversion never triggers a network request.

## 5. Backend

### 5.1 `internal/rates` (new)

| File | Responsibility |
|---|---|
| `rates.go` | `Rate`, `Snapshot`, `Provider`, `Service`, sorting, brecha |
| `cache.go` | TTL cache, stale-while-revalidate, single-flight, stale-if-error, health |
| `dolarapi.go` | DolarAPI provider (USD/EUR in parallel, partial tolerance) |
| `errors.go` | `errNoRates` |
| `*_test.go` | 14 tests across provider, cache, service |

Detail:

- **Cache:** 5-minute TTL (`RATES_TTL`). Fresh data is served without upstream calls. Expired data is returned immediately while a background refresh runs. If the refresh fails, the last snapshot keeps being served and the error is recorded for `/healthz`.
- **Provider timeout:** shared `http.Client` with an 8 s timeout; each provider call inherits the request context (with a 10 s cap for background refreshes).
- **DolarAPI:** `GET /dolares` and `/euros` concurrently, 1 MB body cap, strict status checks, zero/NaN/Inf filtering. Partial success is allowed (e.g. EUR down still returns USD rates) and logged as `dolarapi partial failure`.
- **Normalization:** `value` is always VES per unit; `effective_date` comes from the BCV timestamp formatted in Caracas time (`America/Caracas`, fixed UTC−4); the paralelo keeps the source timestamp.
- **Brecha:** `(paralelo − BCV) / BCV`, rounded to 2 decimals, `null` when either rate is missing or the BCV value is ≤ 0. Based on the paralelo; the planned USDT basis was discarded (see §14).
- **Sorting:** official first (USD, EUR), then market sources.

### 5.2 HTTP layer (`main.go`, `handlers.go`)

- `GET /api/rates` → snapshot, `Cache-Control: public, max-age=30, stale-while-revalidate=300`.
- `GET /healthz` → always `200` while the process is alive; includes `status`, `version`, and per-provider cache state. Upstream failures do **not** fail the health check.
- `GET /` → serves built assets from `STATIC_DIR`:
  - `/assets/*` → `immutable` cache,
  - other files → 1 h,
  - `index.html` → `no-cache`,
  - unknown file extensions → 404,
  - extension-less routes → SPA fallback,
  - unknown `/api/*` → JSON 404.
- Missing build → `503` with a plain-text hint (`pnpm dev` / `pnpm build`).
- Go 1.22 method routing: `POST /api/rates` → 405 automatically.
- Server hardening: `ReadHeaderTimeout` 5 s, read 10 s, write 15 s, idle 60 s, max header 1 MB.
- Graceful shutdown on SIGINT/SIGTERM with a 15 s drain.
- JSON error helper (correct `application/json` content type) and encoder error logging.
- Security headers: CSP, `X-Frame-Options`, `Referrer-Policy`, `X-Content-Type-Options`.
- CORS only when `ALLOWED_ORIGIN` is set; preflight returns 204.
- Structured `log/slog` request logs (health checks excluded), panic recovery with stack trace.
- `version` injected at build with `-X main.version=...`.

### 5.3 Config

| Variable | Scope | Default | Purpose |
|---|---|---|---|
| `PORT` | Server | `8080` | HTTP port |
| `STATIC_DIR` | Server | `public` | Built frontend directory |
| `DOLARAPI_BASE_URL` | Server | `https://ve.dolarapi.com/v1` | Rate source |
| `RATES_TTL` | Server | `5m` | Snapshot cache |
| `ALLOWED_ORIGIN` | Server | empty | CORS allowlist for split hosting |
| `LOG_LEVEL` | Server | `info` | `debug`, `info`, `warn`, `error` |
| `VITE_API_BASE_URL` | Frontend build | empty | API origin for the static build |

## 6. Frontend

### 6.1 Shell & design

- `index.css`: design tokens for light/dark, reset, reduced-motion, `color-scheme`, system font stack.
- `index.html`: `lang="es"`, `viewport-fit=cover`, light/dark `theme-color`, description, custom favicon, external `theme-init.js` (no inline script, CSP-safe).
- `App.css`: 640 px column; sticky header with gradient; full-bleed, scroll-snap rate strip with edge fade; cards with 14 px radius; sticky footer with green result panel; 48 px controls; safe-area padding; `100dvh`; tabular numbers; phone-mode frame (390 px) on desktop.
- Phone details: 16 px+ form fonts (no iOS zoom), `inputMode="decimal"`, `enterKeyHint="done"`, `touch`-friendly active states, no hover-only actions.

### 6.2 Components

| Component | Role |
|---|---|
| `RateStrip` | Scrollable BCV USD/EUR + paralelo chips, effective/updated time, loading skeletons |
| `Converter` | Amount input, from/to selects, swap, live brecha line |
| `RateRow` | One source per row, tap to promote, active state, “≈” support |
| `ResultBar` | Sticky primary result, copy button, `aria-live` announcement |
| `Controls` | Limpiar / Compartir |
| `Notice` | Warning/error states with inline retry |
| `Icons` | Inline SVG icon set |

### 6.3 Hooks & logic

- `useRates` — fetch `/api/rates`, in-flight guard, 8 s timeout, 60 s refresh, refresh on visibility/online, `localStorage` cache (`cambio-rates-v1`).
- `useTheme` — `data-theme` + `color-scheme`, persisted (`cambio-theme`), reads the boot script's decision to avoid a flash.
- `usePersistentState` — pair (`cambio-pair-v1`), amount (`cambio-amount-v1`), phone mode (`cambio-phone-mode`).
- `lib/convert.js` — parsing, formatting, pair math, cross rates, brecha text, share text.
- `lib/clipboard.js` — async Clipboard API with `execCommand` fallback for LAN HTTP.

Parsing/formatting details:

- Accepts `1.234,56`, `1,234.56`, `1.234.567`, `0,5`; a single separator is decimal, repeated separators are grouping.
- Strips symbol prefixes (`Bs. 1.234` → `1.234`).
- `Intl.NumberFormat('es-VE')`: 2 decimals for amounts, up to 4 for rates.
- Caracas time for market timestamps; `dd/mm/yyyy` for effective dates.
- Cross rates go through VES with official BCV values.

Interactions:

- Typing updates results locally (verified: **0 extra API requests**).
- Tap a row → becomes the sticky result; copy carries source + effective date.
- Swap keeps the amount and reverses the pair.
- “Limpiar” clears the amount; share uses `navigator.share` or WhatsApp.
- Stale API → cached snapshot + warning + retry.
- Keyboard (desktop): `/` amount, `S` swap, `C` copy, `Esc` clear.

### 6.4 Accessibility

- Labelled amount/selects, `aria-pressed` on rows and toggles, `aria-live` result, `role="alert"` errors, focus-visible rings, 44–48 px targets, contrast-checked dark/light tokens.

### 6.5 Removed

- Template CSS, `frontend/README.md`, `icons.svg`, `react.svg`, `vite.svg`, `hero.png`, all inline style objects.

## 7. Tests & QA

### Automated

| Suite | Result |
|---|---|
| `go test ./...` | **24 tests pass** (10 handler, 5 service, 4 cache, 5 provider) |
| `go vet ./...` | clean |
| `gofmt -l .` | clean |
| `pnpm test` | **18 tests pass** |
| `pnpm lint` | clean |
| `pnpm install --frozen-lockfile` | clean (lockfile in sync) |
| `pnpm build` | 208 kB JS (65.7 kB gzip), 12.2 kB CSS (3.2 kB gzip) |

Coverage highlights: cache freshness/stale/error paths, partial provider failure, brecha guards, DolarAPI mapping and invalid entries, method/CORS/security/static/SPA behavior, amount parsing, cross rates, formatting, share text.

### Browser QA (headless Edge + CDP)

- **390×844** and **360×800**, light and dark: `scrollWidth == innerWidth`, no page overflow, 2 real result rows (the USDT placeholder present at the time was removed in §14).
- Live snapshot: USD BCV `886,2271`, EUR `993,0884`, paralelo `1.003,6137`, brecha `13,25%`.
- Typing `2000` → `$ 2,26`, zero extra requests.
- Tap Paralelo → `$ 1,99`; swap → `Bs. 2.007.227,30`.
- Theme toggle persists `dark`.
- Blocking `/api/rates` + reload → cached rates still render with “Mostrando las últimas tasas guardadas”; retry recovers.
- Copy verified via clipboard read: `Bs. 1.000,00 = $ 1,13 (BCV, vigente desde 23/10/2026)`.
- Dev proxy: Vite `:5173` → Go `:8080` (`/api/rates` 200).
- Smoke: `/healthz` ok, `/assets/*` immutable, SPA fallback 200, unknown API 404, `POST /api/rates` 405.

### Not verified

- `docker build` — Docker is not installed on this machine (Dockerfile is practice only).
- Real iPhone/Android keyboard and native share sheet.
- Render deployment.

## 8. Tooling, build & deploy

- **Dockerfile:** multi-stage Node 22 → Go 1.26 → Alpine 3.22; non-root user; `-trimpath -ldflags="-s -w"`; `VERSION` build arg; `HEALTHCHECK` on `/healthz`; `TZ=America/Caracas`; ca-certificates + tzdata.
- **`.dockerignore`:** excludes `.git`, `node_modules`, local `public/`, docs, logs, binaries; fixes the host-`node_modules` overwrite bug and shrinks the build context.
- **`render.yaml`:** static site (free CDN) + Docker API (Starter, Virginia), `/healthz`, CORS origin, API base URL, SPA rewrite; persistent disk commented out for phase 3.
- **`.gitattributes` / `.editorconfig`:** LF normalization and Go tabs; fixes the CRLF `gofmt` noise.
- **`.gitignore`:** `/public/`, `/data/`, env files, logs, binaries.
- **`frontend/package.json`:** pinned `pnpm@11.5.2`, Vitest scripts, `conversor-bcv` name.
- **`vite.config.js`:** `outDir: ../public`, dev proxy, Vitest config.
- **`README.md`:** rewritten with requirements, dev/prod commands, API contract, config, Docker, Render notes, scope, sources/disclaimer.

> Note: since Docker is only for practice, the Render API service can eventually be switched from `runtime: docker` to native Go, paired with the existing static site. Nothing depends on Docker for local development.

## 9. Files

**Added**

```
internal/rates/rates.go
internal/rates/cache.go
internal/rates/dolarapi.go
internal/rates/errors.go
internal/rates/{rates,cache,dolarapi}_test.go
handlers_test.go
frontend/src/components/{Converter,RateStrip,RateRow,ResultBar,Controls,Notice,Icons}.jsx
frontend/src/hooks/{useRates,useTheme,usePersistentState}.js
frontend/src/lib/{convert,convert.test,clipboard}.js
frontend/public/theme-init.js
.dockerignore
.editorconfig
.gitattributes
render.yaml
worklog.md
```

**Modified**

```
main.go
handlers.go
Dockerfile
README.md
.gitignore
frontend/index.html
frontend/package.json
frontend/pnpm-lock.yaml
frontend/vite.config.js
frontend/src/App.jsx
frontend/src/App.css
frontend/src/index.css
frontend/public/favicon.svg
```

**Removed**

```
frontend/README.md
frontend/public/icons.svg
frontend/src/assets/hero.png
frontend/src/assets/react.svg
frontend/src/assets/vite.svg
```

## 10. Deferred

- ~~**Binance P2P (USDT).**~~ Discarded on 2026-11-28; see §14. The original plan (provider, median/outlier filters, buy/sell rates, Virginia `451` risk) was dropped because the paralelo already covers the market reference and P2P is not a single transactable rate.
- `/tasas` page, source/methodology page, redirects and SEO/meta injection.
- History snapshots + 7/30/90 charts (`/data`, Render disk or external DB).
- Next-BCV-rate scraping, COP/BRL, share-card image, PWA/offline HTML.
- CI (Go + frontend + Docker), LICENSE, custom domain.

## 11. Known limitations

- `max-age=30` on `/api/rates` means a refresh can reuse the browser cache for up to 30 s.
- No service worker: the cached snapshot helps when the **API** fails, not when the HTML itself can't load.
- Single in-process cache; fine for one Render instance, no shared state if scaled.
- Amount input keeps raw digits while typing (no live thousands grouping).
- The API is public and unauthenticated (read-only public rates); CORS only restricts browser cross-origin use.
- No request rate limiting; upstream calls are bounded by the 5 min cache.

## 12. How to run

```bash
# Install once
cd frontend && pnpm install && cd ..

# Development (two terminals)
go run .                      # API on :8080
cd frontend && pnpm dev       # UI on :5173, proxies /api

# Production-style (single server)
cd frontend && pnpm build     # outputs ../public
cd .. && go run .             # http://localhost:8080

# Tests
go test ./... && go vet ./...
cd frontend && pnpm test && pnpm lint

# Phone on the same LAN
cd frontend && pnpm dev --host    # open http://<PC-IP>:5173
```

Environment overrides (PowerShell):

```powershell
$env:PORT = "3000"; $env:RATES_TTL = "60s"; go run .
```

Docker (optional practice):

```bash
docker build -t conversor-bcv .
docker run -p 8080:8080 conversor-bcv
```

## 13. Next steps

1. ~~Commit this rework.~~ Done — pushed to `main`.
2. Verify on a real phone (iOS keyboard/safe area, Android decimal pad, share sheet).
3. If Docker is confirmed as practice only, convert `render.yaml` to native Go + static site.
4. Deploy the spike, check `/healthz`, and verify the phone layout.
5. Add `/tasas` + disclaimer, then history in phase 3.

## 14. Addendum — 2026-11-28: USDT P2P removed

**Decision:** remove the reserved Binance P2P / USDT row and drop USDT from the roadmap. The main converter stays **BCV official vs paralelo**.

**Why**

- The paralelo already provides the market reference. A third USD quote blurs the BCV-vs-paralelo story.
- P2P is not one rate: it depends on the advertiser, payment method and limits, and it has a buy/sell spread. A median is a market indicator, not a rate a user can transact at.
- The audience is different. Someone paying in USDT already has Binance open; they do not need a BCV calculator to quote P2P.
- It carried a real cost for a “Próximamente” promise: a new provider, median/outlier filtering, a buy/sell model, extra UI states, and a likely HTTP `451` from Render Virginia.
- Removing it shortens the mobile results list and keeps the product focused.

**Changes**

- `frontend/src/App.jsx`: removed `SHOW_P2P_PLACEHOLDER`, `showP2P`, and the placeholder row.
- `frontend/src/App.css`: removed `.rate-row--pending` and `.rate-row__tag`.
- `render.yaml`: removed `VITE_P2P_PLACEHOLDER`.
- `README.md`: removed the env var and scope item; added a short out-of-scope note.
- No backend change: `brecha_pct` remains BCV USD vs paralelo.

**Revisit only if** there is demand for a dedicated USDT page or mode that explains buy/sell and advertiser selection. Do not re-add a permanent “coming soon” row to the main converter.

---

by Absolute Quantum (Chuma, Nepta)
