# Conversor de Divisas

Conversor de divisas en tiempo real entre bolívares (VES), dólares (USD) y euros (EUR), usando tasas oficiales y paralelas desde [DolarAPI](https://ve.dolarapi.com).

## Stack

- **Backend:** Go (stdlib `net/http`)
- **Frontend:** React 19 + Vite 8
- **Package manager:** pnpm

## Desarrollo local

```bash
# Terminal 1 — backend
go run .

# Terminal 2 — frontend (con HMR y proxy a :8080)
cd frontend && pnpm dev
```

El frontend corre en `http://localhost:5173` y proxea `/api` al backend en `:8080`.

## Producción

```bash
# Construir frontend
cd frontend && pnpm build

# Ejecutar (sirve API + estáticos en un solo binario)
go run .
```

El servidor escucha en `:8080` (o `$PORT` si está definida).

## Docker

```bash
docker build -t conversor-divisas .
docker run -p 8080:8080 conversor-divisas
```

## Deploy en Render

1. Conecta tu repo de GitHub en [Render](https://render.com)
2. Crea un **Web Service** con runtime **Docker**
3. Render detecta el `Dockerfile` automáticamente — no necesita build command ni start command
4. La app escucha en `$PORT`, que Render asigna automáticamente

---

by Absolute Quantum (Chuma, Nepta)
