# Currency Converter

Real-time currency converter between Venezuelan bolívars (VES), US dollars (USD), and euros (EUR), using official and parallel exchange rates from [DolarAPI](https://ve.dolarapi.com).

## Quick Start (TL;DR)

```bash
# 1. Backend (Terminal 1)
go run .

# 2. Frontend (Terminal 2)
cd frontend && pnpm dev
```

Then open `http://localhost:5173` in your browser.

## Stack

- **Backend:** Go (stdlib `net/http`)
- **Frontend:** React 19 + Vite 8
- **Package manager:** pnpm

## Local Development

```bash
# Terminal 1 — backend
go run .

# Terminal 2 — frontend (with HMR and API proxy to :8080)
cd frontend && pnpm dev
```

Frontend runs at `http://localhost:5173` and proxies `/api` to the backend on `:8080`.

## Production

```bash
# Build frontend
cd frontend && pnpm build

# Run (serves API + static files in a single binary)
go run .
```

The server listens on `:8080` (or `$PORT` if set).

## Docker

```bash
docker build -t currency-converter .
docker run -p 8080:8080 currency-converter
```

## Deploy to Render

1. Connect your GitHub repo on [Render](https://render.com)
2. Create a **Web Service** with **Docker** runtime
3. Render auto-detects the `Dockerfile` — no build or start command needed
4. The app listens on `$PORT`, which Render assigns automatically

---

by Absolute Quantum (Chuma, Nepta)
