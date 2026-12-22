# JobStride

[![CI](https://github.com/sudarshanshetty2393/autoapply/actions/workflows/ci.yml/badge.svg)](https://github.com/sudarshanshetty2393/autoapply/actions/workflows/ci.yml)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](LICENSE)

A careful job-application assistant for people looking for work in India. It finds openings on company careers
sites, explains how well each one fits your resume, and helps you fill in the application. You approve every job
before anything is sent.

**Status:** early, invite-only beta at [jobstride.in](https://jobstride.in). The repo and Go module are named
`autoapply`; some older docs still use the project's previous name, VighnaX.

## Why

Openings in India are spread over hundreds of separate careers sites, and each one asks for the same details
again. Tools that apply in bulk save typing but send applications that don't fit. JobStride does the repetitive
part and leaves the decisions to you.

## What it does

- **Finds jobs.** Reads careers boards on Greenhouse, Lever, Ashby, Workday, Keka, Eightfold, Oracle and Amazon.
  The starter list has 219 companies.
- **Explains the match.** Reads each job description, scores it against your resumes and tells you why a job was
  skipped.
- **Fills forms.** Fills Greenhouse and Lever applications in headless Chrome, with a screenshot to check.
- **Helps with the rest.** A Chrome and Edge extension fills Workday and other application pages in your own
  browser. You click Submit yourself.
- **Improves your resume.** Checks how readable it is to applicant tracking systems and suggests edits you review.
- **Keeps track.** Application history, status timeline and Telegram alerts.

## Safety rules

- **Dry run is the default.** Real submission needs the server switch, a supported form, and the user's own
  go-ahead.
- **It never guesses.** A required question it can't answer goes to you.
- **It doesn't get around CAPTCHAs or logins.** Those jobs move to an "apply by hand" list.
- **It crawls politely.** It follows robots.txt, limits its request rate and doesn't pretend to be a browser.
- **Contact details are removed** before a resume is sent to an AI provider for reading.

## How it is built

| Part | Folder | Main tools |
|---|---|---|
| API and background worker | [`backend/`](backend/README.md) | Go, Gin, GORM, River, go-rod |
| Web app | [`web/`](web/README.md) | React, TypeScript, Vite, Tailwind CSS |
| Browser extension | [`extension/`](extension/README.md) | TypeScript, Manifest V3 |
| Deployment | [`deploy/`](deploy), [`docs/deploy.md`](docs/deploy.md) | Docker Compose, Caddy |

Data is stored in PostgreSQL with pgvector. Resumes and screenshots go to S3-compatible storage.

## Run it locally

You need:

- Go (version in [`go.mod`](go.mod)) and Node.js 24
- PostgreSQL 16 or later with the [pgvector](https://github.com/pgvector/pgvector) extension
- `pdftotext` (from poppler) and Chrome or Chromium
- A Google OAuth client, for signing in
- An S3-compatible bucket, for resumes and screenshots
- Optional: a key for an AI provider. Without one, a simpler keyword reader is used.

**1. Configure the backend**

```sh
cd backend
make tools
cp .env.example .env
go run cmd/main.go crypto genkey
```

In `.env`, set the `DB_*`, `GOOGLE_*` and `STORAGE_*` values, `AUTH_ADMINEMAILS` (your Gmail address) and
`CRYPTO_KEYS=1:<the key you just generated>`. Leave `APPLY_SUBMITENABLED=false`.

**2. Start the API** (creates the database if needed, then runs the migrations)

```sh
make dev
```

**3. Load the company list and start the worker**, in a second terminal

```sh
cd backend
make seed-companies
make worker
```

**4. Start the web app**, in a third terminal

```sh
cd web
npm ci
npm run dev
```

Open http://localhost:5173 and sign in with the Gmail address you put in `AUTH_ADMINEMAILS`.

## Tests

```sh
cd backend && make test
cd web && npm test
cd extension && npm ci && npm test
```

CI also runs database, end-to-end and accessibility tests. No test submits an application to a real company.

## Contributing

Bug reports, new companies and support for more job boards are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[GNU Affero General Public License v3.0](LICENSE). You can use, change and share the code. If you run a modified
version as a network service, you must offer its users your source code.
