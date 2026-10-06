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

Photo and resume uploads stay off until you set `VITE_PROFILE_MEDIA_ENABLED=true` (and the matching Vercel env). The API then issues a direct upload to R2, or to local disk in development when R2 is not configured. Unset or `false` shows initials instead of photos and hides resume upload/links.

OAuth: set `OAUTH_SUCCESS_REDIRECT=http://localhost:5173/auth/callback` in the Backend `.env`.

## Vercel

This is a client-side SPA. `vercel.json` rewrites unknown paths to `index.html` so a refresh on `/discover` (or any React route) loads the app instead of a 404. Session tokens stay in `localStorage`, so you remain signed in after reload.

Set the Vercel project **Root Directory** to `Frontend`.
