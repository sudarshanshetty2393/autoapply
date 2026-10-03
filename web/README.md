# AutoApply web

The browser app for AutoApply: React 19, Vite, TypeScript, Tailwind CSS v4, Radix (shadcn-style components),
TanStack Router and Query. Conventions are in [CLAUDE.md](CLAUDE.md).

## Run locally

```sh
cd backend && make run          # API on :8080 (ENV=local, AUTH_DEVLOGIN=true for dev login)
cd web && npm install && npm run dev   # app on http://localhost:5173, /api is forwarded to :8080
```

Point the app at another backend with `VITE_API_PROXY=http://localhost:8090 npm run dev`.

## Commands

| Command | What it does |
|---|---|
| `npm run dev` | Dev server with hot reload |
| `npm run build` | Typecheck and production build into `dist/` |
| `npm run typecheck` / `npm run lint` / `npm run format` | Checks and formatting |
| `npm test` | Unit and component tests (Vitest) |
| `npm run e2e` | End-to-end journeys in Chrome (Playwright); needs the backend running |
| `npm run gen:api` | Regenerate API types from `backend/docs/swagger.json` (run after `make swagger`) |

`E2E_EMAIL` must be an invited user (or the backend's `AUTH_BOOTSTRAPADMINEMAIL`); `E2E_BASE_URL` targets a
running app instead of starting `npm run dev`.
