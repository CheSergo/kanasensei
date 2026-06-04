# Kana Sensei — Frontend

Vue 3 SPA for [Kana Sensei](../README.md). Talks to the Go API via `VITE_API_URL`.

## Setup

```bash
cp .env.example .env.development
npm install
npm run dev
```

Default API: `http://localhost:4000` (see [`../api/README.md`](../api/README.md)).

## Scripts

| Command | Description |
|---------|-------------|
| `npm run dev` | Vite dev server (port 5173) |
| `npm run build` | Production build |
| `npm run test:unit` | Vitest |
| `npm run lint` | ESLint |

## Deploy

Docker / nginx / Compose: [`deploy/README.md`](deploy/README.md).
