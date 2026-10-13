# AutoApply web

The browser app for AutoApply: React 19, Vite, TypeScript, Tailwind CSS v4, Radix (shadcn-style components),
TanStack Router and Query. Conventions are in [CLAUDE.md](CLAUDE.md).

## Run locally

```sh
cd backend && make run          # API on :8080; sign in with Google (your email in AUTH_ADMINEMAILS)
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
| `npm run e2e` | End-to-end tests in Chrome (Playwright); needs the API and the worker running |
| `npm run budget` | After a build: fails if the first load or a lazy chunk is over the performance budget |
| `npm run gen:api` | Regenerate API types from `backend/docs/swagger.json` (run after `make swagger`) |

## End-to-end tests

- `journey.spec.ts`: a brand-new user from first sign-in through the setup wizard (the worker reads the
  uploaded PDF) to the dashboard, then the command menu and g-keys.
- `a11y.spec.ts`: every page in dark and light, on desktop and phone, checked with axe (WCAG 2.1 AA).
- `login.spec.ts`, `shell.spec.ts`: sign-in errors and redirects, the app shell.

Tests sign in through the real Google flow, with the backend pointed at a stand-in Google
(`e2e/mock-google.mjs`, `GOOGLE_ISSUERURL=http://localhost:9100`, only honoured with `ENV=local`): it asks
which email to sign in as and needs no account. `E2E_ADMIN_EMAIL` must be in the backend's `AUTH_ADMINEMAILS`;
it invites the other test users. `E2E_BASE_URL` targets a running app instead of starting `npm run dev`. CI runs all of this against a
throwaway Postgres and a local S3 (moto) with no seeded companies, so nothing is crawled or applied to.

Locally, the journey creates an `e2e-journey-<time>@example.test` user and uploads one small PDF each run.

## Keyboard

`⌘K` / `Ctrl+K` opens the command menu anywhere. `g` then a letter jumps to a page (`g d` dashboard,
`g m` matches, `g h` history, `g s` settings…); the full list is under “Keyboard shortcuts” in the menu.
On Matches, `j`/`k` move, `a` approves, `r` rejects, `Enter` opens.
