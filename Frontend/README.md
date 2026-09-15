# KRU Frontend

React app for discovering teammates, matching, chat, and team workspaces.

## Stack

- Vite + React 19 + TypeScript
- Tailwind CSS 4 (tokens from `meta/DESIGN.md`)
- TanStack Query + React Router
- Talks to the Go API in `../Backend` (`/api/v1`)

## Run locally

1. Start the API (MySQL + Redis + `make run` in `../Backend`).
2. From this folder:

```bash
npm install
npm run dev
```

Open [http://localhost:5173](http://localhost:5173). Vite proxies `/api` and `/uploads` to `http://localhost:8080`.

## Environment

Copy `.env.example` to `.env` if you want the browser to call the API directly instead of the proxy:

```
VITE_API_URL=http://localhost:8080
```

Leave it empty (default) to use the proxy.

OAuth: set `OAUTH_SUCCESS_REDIRECT=http://localhost:5173/auth/callback` in the Backend `.env`.
