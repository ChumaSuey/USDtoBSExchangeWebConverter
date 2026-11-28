# Conversor BCV

Conversor de bolívares **mobile-first**: abres la página, escribes un monto y ves la conversión con la tasa BCV vigente, la referencia del mercado paralelo y la brecha entre ambas. Sin cuentas, sin anuncios, sin app.

- **Backend:** Go (`net/http`, sin dependencias)
- **Frontend:** React 19 + Vite 8 + Vitest
- **Paquete:** pnpm 11

> **Estado:** fase 1 (rework mobile-first) completa y verificada localmente. Aún no desplegada.
> Historial detallado de cambios: [`worklog.md`](./worklog.md).

## Requisitos

- Go **1.25+**
- Node **22+** y pnpm (`corepack enable`)

## Desarrollo

```bash
# Terminal 1 — API en :8080
go run .

# Terminal 2 — UI en :5173 (proxy /api -> :8080)
cd frontend
pnpm install
pnpm dev
```

Abre `http://localhost:5173`.

Para probar en un teléfono dentro de la misma red:

```bash
cd frontend && pnpm dev --host
# luego abre http://<IP-de-tu-PC>:5173
```

## Producción (un solo binario)

```bash
cd frontend && pnpm build   # genera ../public
cd ..
go run .                    # sirve API + UI en :8080
```

## Tests

```bash
go test ./... && go vet ./...
cd frontend && pnpm test && pnpm lint
```

## API

### `GET /api/rates`

```json
{
  "fetched_at": "2026-10-26T21:35:23Z",
  "stale": false,
  "brecha_pct": 13.25,
  "rates": [
    {
      "id": "usd_bcv",
      "currency": "USD",
      "source": "BCV",
      "kind": "official",
      "value": 886.2271,
      "effective_date": "2026-10-23",
      "updated_at": "2026-10-23T00:00:00-04:00"
    },
    {
      "id": "eur_bcv",
      "currency": "EUR",
      "source": "BCV",
      "kind": "official",
      "value": 993.08836371,
      "effective_date": "2026-10-23",
      "updated_at": "2026-10-23T00:00:00-04:00"
    },
    {
      "id": "usd_paralelo",
      "currency": "USD",
      "source": "Paralelo",
      "kind": "market",
      "value": 1003.61365,
      "updated_at": "2026-10-26T21:01:05Z"
    }
  ]
}
```

- `value` is always **VES per unit**.
- `effective_date` is the BCV date the official rate applies to (weekends keep Friday's date).
- `updated_at` is the timestamp published by the source.
- `brecha_pct` is `(paralelo - BCV) / BCV`, or `null` if either is missing.

The snapshot is cached for 5 minutes and served stale while it revalidates. The conversion math runs in the browser from this snapshot, so typing never hits the network.

### `GET /healthz`

Always returns `200` when the process is alive; provider failures are reported in the body instead of failing the check.

```json
{
  "status": "ok",
  "version": "dev",
  "providers": { "dolarapi": { "cached": true, "age_seconds": 0.3 } }
}
```

## Configuración

| Variable | Default | Descripción |
|---|---|---|
| `PORT` | `8080` | Puerto HTTP (Render asigna el suyo) |
| `STATIC_DIR` | `public` | Directorio del build del frontend |
| `DOLARAPI_BASE_URL` | `https://ve.dolarapi.com/v1` | Fuente de tasas BCV/paralelo |
| `RATES_TTL` | `5m` | Vida del caché del snapshot |
| `ALLOWED_ORIGIN` | vacío | Origen permitido para CORS (solo si sirves la UI aparte) |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `VITE_API_BASE_URL` | vacío | URL del API cuando la UI se publica en otro dominio |

## Docker

El Dockerfile es **opcional** (práctica). El servidor Go puede ejecutarse directamente y Render puede usar su runtime nativo.

```bash
docker build -t conversor-bcv .
docker run -p 8080:8080 conversor-bcv
```

La imagen corre como usuario sin privilegios y expone `/healthz` para el health check.

## Render

El repo incluye `render.yaml` con dos servicios:

1. **`conversor-bcv`** — sitio estático (CDN gratuito, no se duerme).
2. **`conversor-bcv-api`** — API, plan **Starter**, región **Virginia**. Por defecto se construye con Docker (`Dockerfile`).

Crea un **Blueprint** en Render apuntando al repo. Si cambias los nombres de los servicios, actualiza `VITE_API_BASE_URL` y `ALLOWED_ORIGIN` entre ambos.

> **Por qué Starter:** los servicios Free de Render se duermen a los 15 minutos y tardan ~1 minuto en despertar, lo que arruina un conversor que debe abrir al instante. La región Virginia es la más cercana a Venezuela. Fase 3 (gráficas históricas) requerirá un disco persistente.

### Opción sin Docker (runtime nativo de Go)

Si Docker es solo para práctica, cambia el servicio de la API en `render.yaml`:

```yaml
runtime: go
buildCommand: go build -trimpath -ldflags="-s -w" -o app .
startCommand: ./app
envVars:
  - key: GO_VERSION
    value: 1.26.0
```

El sitio estático sigue sirviendo la UI. La raíz del API responderá `503` (“interfaz no compilada”), lo cual es esperado: ese servicio solo expone `/api/rates` y `/healthz`.

## CI / GitHub Actions

Todavía no hay workflow configurado. Un CI mínimo ejecutaría `go vet`, `go test -race`, `pnpm lint`, `pnpm test`, `pnpm build` y, opcionalmente, `docker build`. El deploy puede quedarse en el auto-deploy de Render o usar un deploy hook si quieres que los tests bloqueen el deploy.

GitHub Actions **no puede alojar la API** (los runners son efímeros y no reciben tráfico entrante). GitHub Pages solo serviría el frontend estático: DolarAPI permite CORS, pero se perdería el snapshot cacheado y el health check.

## Alcance actual

- [x] Tasas BCV USD/EUR + paralelo, con fecha de vigencia
- [x] Brecha BCV vs paralelo
- [x] Conversión VES↔USD, VES↔EUR y USD↔EUR (vía VES)
- [x] Cache local (últimas tasas visibles sin conexión)
- [x] Copiar/compartir, tema claro/oscuro, vista móvil en escritorio
- [ ] Página `/tasas`, gráficas 7/30/90 días, tasa BCV próxima

> USDT P2P quedó fuera de alcance: es un mercado de anunciantes con compra/venta, no una tasa única, y el paralelo ya cubre la referencia de mercado. La decisión está documentada en `worklog.md` §14.

## Fuentes y aviso

Tasas oficiales vía [DolarAPI](https://ve.dolarapi.com), que publica los valores del [BCV](https://www.bcv.org.ve/). La referencia paralelo es un promedio de mercado. Este proyecto no está afiliado al BCV ni a ninguna entidad financiera, y no constituye asesoría financiera.

---

by Absolute Quantum (Chuma, Nepta)
