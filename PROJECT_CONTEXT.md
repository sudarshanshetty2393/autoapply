# VighnaX (repo: autoapply): full project context

> Give this file to Claude at the start of a new session. It explains what the product is, how it is built,
> the rules the owner wants followed, what is finished, and exactly where work stopped.
> Last updated: 2026-11-03. Branch `auto-ongoing` (merged to `main` for deploys). See section 11 for where work stopped.

---

## 1. What the product is

An **automated job-application assistant**, mainly for job seekers in India. A user signs in with Google,
uploads one or more resumes, fills in a profile and an answer bank, and creates search profiles (job
categories, target titles, locations, experience, salary, skip words). The system then:

1. **Crawls** company careers boards (Greenhouse, Lever, Ashby, Workday, Keka, Amazon, Eightfold, Oracle),
   politely, respecting robots.txt.
2. **Reads every job description** with an LLM (Gemini → Groq → Claude, with a keyword fallback) into a
   structured analysis: job category, must-have and nice-to-have skills, experience, salary.
3. **Matches** jobs to each user: cheap filters first, then category, skills and a weighted score.
   It picks the best resume for each job.
4. **Fills application forms** in headless Chrome (go-rod): Greenhouse and Lever for now. It maps fields from
   the profile, answer bank and skill years, uploads the resume and takes screenshots. Questions it can't
   answer go to an inbox. **It never submits for real today**: dry run only (see section 6).
5. Lists jobs the bot can't fill (no form handler, MANUAL companies, CAPTCHA or login walls, unanswered
   questions) on an **Apply by hand** list, with everything needed to apply in a minute.
6. Tracks **history** (applications, status timeline, stats, CSV export), sends **Telegram alerts** and a daily
   summary, and offers **browser-extension** endpoints.

Access is **invite-only**. Admins invite users; emails in `AUTH_ADMINEMAILS` are always admin.

### Brand

- **New name, chosen on 2026-10-13: VighnaX.** *Vighna* means obstacle in Sanskrit, and the X crosses it out:
  "removes the obstacles to your job".
- The UI, Telegram texts, crawler name (VighnaXBot) and docs say **VighnaX**. The repo, Go module, binary, DB and
  bucket names stay `autoapply` on purpose.
- **Domain in use (2026-10-30): `vighnax.duckdns.org`**, a free DuckDNS subdomain. Its IP is set in the DuckDNS
  dashboard. There is no `www`. vighnax.com and similar names were free on 2026-10-13 if the owner buys one later.

---

## 2. The owner's standing rules (always follow these)

**Process**
- **Plan first, then build.** For any new phase or feature, check the current state, report it, publish a
  detailed plan (flows, tables, APIs, what is stored) as an Artifact page, wait for approval, then build.
  Small fixes can go straight ahead.
- **Branch:** all work goes on `auto-ongoing`, one commit per step. `main` has not had it merged yet.
- **Scan the staged diff for secrets before every commit.** Never commit `.env`.
- **Check CI after every push** (`gh run list --branch auto-ongoing`). Never leave CI red. It once stayed red
  for 7 commits because nobody looked.
- Commit or push only when the owner asks, or as part of an approved plan.

**Code**
- **Mirror the owner's "cognito" Go service style** exactly: controller → service → repository, every layer
  returns `httperror.AppError`, `logger.GetLogger()` with `Infof/ErrorCtx`, repositories take an optional
  `db *gorm.DB` transaction as their last argument, entities embed `BaseModel` (nanoid IDs), enums live in
  `internal/enum/<x>enum`, gormigrate Go migrations are listed in `getMigrations()`, routes use `wrapHandler`.
- **Writes are POST** (no PUT or PATCH); reads are GET; deletes are DELETE. The web app follows the same rule.
- **Every tunable lives in env**: every limit, threshold, interval, default or weight is a `config.go` field
  with a `default:` tag. **Add it to `backend/.env.example` in the same change**, or
  `TestEnvExampleMatchesConfig` fails. Per-user database settings take their defaults from env.
- **No data encryption at rest** (the owner decided this). `CRYPTO_KEYS` only seals the short-lived OAuth
  login cookie.
- Write code that reads like the code around it: same comment density, naming and idioms.

**Safety**
- **Dry run is the default. NEVER submit a real application.** Three locks must all be open to submit, and
  today they are all closed (section 6).
- **Respect robots.txt. Never fake a browser User-Agent.** If a site blocks bots, don't crawl it.
  Many Indian own-sites do this: Zoho, PhonePe, Zomato, Infosys, TCS, Flipkart and others. SmartRecruiters
  was dropped because its robots.txt disallows everything.

**Local checks**
- The owner runs the API on **:8080** and Vite on **:5173** themselves. For your own live checks use API
  **:8090** and Vite **:5174**, and kill only processes you started.
- Test database: Neon **`autoapply_test`** (from `DB_DBNAME` in `backend/.env`).
- **B2 bulk deletes (`aws s3 rm`) are blocked by the permission classifier.** Leave B2 deletions to the
  owner; don't work around it.
- zsh: don't use `path` as a loop variable (it is tied to PATH). Use arrays for word lists.
  `echo =====` fails, because `=` expands in zsh.

**Communication style the owner likes**
- Check first, report, then build. Give a recommendation, not an exhaustive survey.
- End with a clear "what's left / what you need to do" list.
- Give click-by-click setup checklists for anything they must do in a console (Google, Neon, Azure, DuckDNS, B2).

---

## 3. Tech stack

| Area | Choice |
|---|---|
| Backend | Go 1.26, Gin 1.12, GORM 1.31 + gormigrate, River 0.48 (Postgres job queue), go-rod 0.116 (headless Chrome) |
| Database | PostgreSQL on **Neon** (serverless). Test DB `autoapply_test`; prod DB to be created (`vighnax_prod` planned) |
| Files | **Backblaze B2** through its S3 API (bucket `autoapply-files`, region `us-east-005`): resumes and screenshots. Moved from Cloudflare R2 on 2026-10-03 |
| LLM | Tried in order (`LLM_ANALYZEPROVIDERS`): **DeepSeek** (`deepseek-chat`, OpenAI-compatible; key added 2026-11-08), Gemini (`gemini-3.8-flash`, embeddings `gemini-embedding-001`; free quota runs out), Groq `openai/gpt-oss-120b` (200K tokens/day), then Groq fallbacks `llama-3.3-70b-versatile` (100K) and `llama-3.1-8b-instant` (500K, rougher) on the same key, Anthropic (`claude-haiku-5-5`; key added 2026-12-08, first in prod order). A rate-limited provider is skipped for the wait it names (max `LLM_MAXCOOLDOWNMINUTES`); one that times out (Gemini did on 2026-12-06) is skipped for `LLM_TIMEOUTCOOLDOWNMINUTES`. Keyword analyzer when no key works |
| PDF | `pdftotext` (poppler) for resume text |
| Alerts | Telegram bot (polling, not webhooks) |
| Errors | Sentry (Go-Gin project, free plan) |
| Web | React 19, Vite 8, TypeScript 6, Tailwind CSS v4, Radix (shadcn-style), TanStack Router + Query, Vitest 5, Playwright 1.63 |
| CI | GitHub Actions `.github/workflows/ci.yml`: `backend`, `web`, `extension`, `e2e` and `docker` jobs |
| Browser extension | `extension/`: Chrome/Edge Manifest V3, TypeScript, esbuild, Vitest + jsdom; served as `/downloads/vighnax-extension.zip` |
| Deploy target | **Microsoft Azure VM** (Ubuntu 24.04, x86, at least 2 vCPU / 4 GB; switched from Oracle on 2026-11-03) with Docker, Caddy and `vighnax.duckdns.org`. **Not set up yet** |

Repo: `github.com/sudarshanshetty2393/autoapply` (Go module path is the same plus `/backend`).

---

## 4. Repository layout

```
/Dockerfile                 one image for appserver and worker (Chromium, poppler); ENV=prod by default
/.github/workflows/ci.yml   backend (lint, swagger check, build, migrate up/down/up, tests, testcontainers),
                            web (api types, typecheck, lint, unit, build, perf budget),
                            e2e (Postgres + moto S3 + API + worker + mock Google + Playwright)
/extension                  Chrome/Edge extension that fills Workday applications (README.md: build, install, trials)
/docs/requirements.md       original requirements (actually a PDF saved with an .md name)
/backend
  CLAUDE.md                 backend conventions: read it, it is accurate
  README.md                 run, commands, tests, Docker
  Makefile                  run, worker, dev, test, lint, fmt, swagger, migrate, rollback, generate-migration
  cmd/main.go               commands: appserver | worker | migrate | rollback [id] | seed companies|salary-bands | crypto genkey
  internal/
    application/<module>/   controller.go, service.go, dto.go, constants.go (+ tests)
      admin answer apply auth company control dashboard extension health history job maintenance
      matching notification onboarding profile resume searchprofile skill skillyear
    entity/                 GORM entities (BaseModel with nanoid ids)
    enum/<x>enum/           string enums + maps
    config/                 config.go (every setting, default tags), load.go, env_example_test.go
    infrastructure/
      appserver/            gin server, routes.go, auth, rate-limit and request-id middleware
      worker/               River server, routes.go (workers), periodic.go
      queue/                jobargs.go (job kinds, queues, priorities)
      repository/           one file per table
      source/               job-board readers (greenhouse lever ashby workday keka amazon eightfold oracle)
      applier/              form handlers (greenhouse, lever) + scan.js/page.js
      browser/              go-rod Chrome pool
      client/               google (OIDC), llm (router + providers + keyword), storage (S3/B2), telegram
      errorreport/          Sentry; httperror/ logger/ storage/ (DB connection)
    common/                 context helpers, Parallel (concurrent queries)
    testutil/               db (rolled-back tx), container (testcontainers), pdf
  migrations/               24 gormigrate migrations, latest 20261107100003_resume_focus
  pkg/                      crypto customvalidator handlers loggerlib pdftext skills (skills.json, 416 skills)
  seed/companies.csv        205 companies; salary_bands.csv: 80 bands
  docs/                     swagger (generated; swag v1.16.6 pinned)
/web
  CLAUDE.md, README.md
  src/routes/               login.tsx, welcome.tsx, _app.tsx (auth guard) and _app/*: index (dashboard),
                            matches, queue, manual, questions, history.index, history.$id, resumes, profile,
                            search, companies, settings, admin
  src/features/<area>/      admin alerts answers auth command companies controls dashboard history manual
                            matches onboarding profile questions resumes search settings
  src/ui/                   design system (token classes only; dark default, light checked)
  src/api/                  schema.d.ts (generated: npm run gen:api), client.ts (typed api, unwrap, ApiError)
  e2e/                      Playwright specs (journey, a11y, login, shell), mock-google.mjs (port 9100), helpers.ts
```

---

## 5. How it works end to end

### Auth (Google only)
- OAuth code flow with PKCE and a nonce. The session cookie `aa_session` holds a random token, and the DB
  stores only its SHA-256 hash.
- `AuthMiddleware` puts `userId`, `role` and `sessionId` in the context. Services read
  `common.ExtractUserIdFromCtx(ctx)` and never trust a user id sent by the client.
- **The dev login was removed** (commit 630c462). Emails in **`AUTH_ADMINEMAILS`** (comma-separated) always
  sign in as active ADMIN; an invite is created or restored for them. Everyone else needs an invite.
- `GOOGLE_ISSUERURL` can point at a stand-in Google **only when `ENV=local`** (`config.GoogleIssuerURL()`).
  e2e tests and local UI checks use `web/e2e/mock-google.mjs` on :9100, which can sign in as any email.
- Admins manage invites and users only; they can't read other users' data. Every user-data table has
  `user_id`, and every query filters by it.

### Crawling
- The periodic `crawl_due_companies` job queues `crawl_company` for each company whose last crawl is older
  than `CRAWL_INTERVALHOURS`.
- Readers live in `infrastructure/source`. Each has a per-host rate limit and checks robots.txt.
  Workday, Eightfold and Oracle are *incremental*: their lists have no descriptions, so only new jobs' pages
  are read, up to `CRAWL_MAXDETAILSPERCRAWL` per crawl, and they stop reading pages
  `CRAWL_DETAILRESERVESECONDS` before the crawl's timeout so what was read is saved.
- Own careers sites (Amazon, Eightfold, Oracle) list jobs worldwide, so only `CRAWL_OWNSITECOUNTRY=India` jobs
  are read. Keka: one request per company under `/careers`.
- Sites answering 429 or 503 are retried after Retry-After and slowed down: each busy answer halves the host's
  rate, never below `CRAWL_BUSYMINRATEPERSECOND`, and the host is back to normal after
  `CRAWL_BUSYRECOVERMINUTES` without one. (Before 2026-11-07 the slowdown had no floor and never recovered, which
  stalled Qualcomm after a few days of uptime.)
- A JSON reply that is a web page (a Keka tenant that left redirects to "TenantNotFound.html", with a BOM) is
  "board not found"; a leading UTF-8 BOM is stripped before decoding. Dhan left Keka and was dropped from the seed.
- `application/company` sorts each crawl into new, changed, unchanged and closed jobs, and triggers matching.
- Seed: **205 companies**: Greenhouse 73, Keka 58, Workday 30, Ashby 29, Lever 10, Eightfold 3, Amazon 1,
  Oracle HCM 1. Re-running `seed companies` only adds boards not listed yet. Companies can also be added by careers URL; `detect_company` finds the job board.

### Matching
- Pipeline: dedup → freshness → title (target titles and skip words) → location → experience → company →
  CTC → **LLM analysis** (cached per `jd_hash`, `analyze_jd` on the `llm` queue) → **job category** →
  skills → score.
- Skip stages: `DEDUP FRESHNESS TITLE LOCATION EXPERIENCE COMPANY CTC CATEGORY SKILLS SCORE`. Skips are kept
  in `skipped_jobs` and shown to the user with the reason.
- **Job categories** (`jobcategoryenum`):
  - **43 categories in 7 groups** (2026-11-07; the owner approved the list):
    - Software & IT: BACKEND FRONTEND FULL_STACK MOBILE DEVOPS QA SECURITY EMBEDDED GAME_DEV IT_SUPPORT
      NETWORKING ERP_CRM.
    - Data & AI: DATA ML ANALYTICS.
    - Core engineering: HARDWARE ELECTRICAL MECHANICAL CIVIL CHEMICAL MANUFACTURING FIELD_SERVICE.
    - Business: PRODUCT SALES SOLUTIONS MARKETING SUPPORT OPERATIONS FINANCE BANKING HR LEGAL CONSULTING ADMIN.
    - Creative & media: DESIGN CONTENT MEDIA. Healthcare & science: HEALTHCARE PHARMA SCIENCE.
      Education & services: EDUCATION HOSPITALITY RETAIL.
  - OTHER is only ever a reading result, and it passes the filter.
  - Each search must pick categories from `Selectable`; the UI offers a fixed list, by the owner's choice.
    `web/src/features/search/options.ts` (`JOB_CATEGORIES`, 351 suggested titles) must list the same values in
    the same order: `jobcategoryenum` has a test that reads it.
  - `jobcategoryenum.Related` pairs pass the filter both ways and score 0.6 for the role part: FULL_STACK with
    BACKEND and FRONTEND, EMBEDDED–HARDWARE, NETWORKING–IT_SUPPORT, SOLUTIONS–SALES, CONTENT–MARKETING,
    MEDIA–DESIGN, PHARMA–SCIENCE, MECHANICAL–MANUFACTURING.
  - The keyword reader's `titleRoles` go specific to broad; a software title not placed by an engineering pattern
    is judged by its skills, so "Software Engineer, Insurance" isn't a banking job.
  - The search page has a **Browse titles** dialog and warns when a target title contains one of the search's
    skip words (it could never match).
- **Skip words** (Senior, Manager, Intern…) are user-editable per search, and stay as they are by the owner's
  choice: no automatic exemption.
- **Score** = role (30) + must-have skills (40) + nice-to-have skills (15) + embedding similarity (15). The
  weights are per search, with defaults from env.
  - `ResumeCategories` falls back to the search's categories when the resume's tags name none.
  - **Picking the resume** (2026-11-07): each resume is ranked by its score plus up to `MATCH_FOCUSPOINTS` for
    its *focus fit* (the job title's skills and first must-haves against the resume's AI-read main stack). A tie
    within `MATCH_TIEMARGINPOINTS` goes to the default resume. Resumes within `MATCH_RESUMEPICKMARGIN` are a close
    call: the AI picks among the best `MATCH_RESUMEPICKMAX` from their focus (not the resumes), with a reason.
    The pick is decided before the matching transaction; an earlier AI pick is kept while still a close-call
    option, and a resume the user chose (`resume_pick=USER`) stays. Matches show "Why <resume>".
  - **Resume focus**: after text extraction the AI reads each resume once (contact details and the user's name
    removed by `llm.RedactContacts`) into `resume_versions.focus_*` (role, main stack, domains, summary). The
    periodic `describe_resumes` job (`RESUME_DESCRIBEMINUTES`, on start too) catches up. Users can correct role
    and stack (`POST /resumes/:id/focus`); a correction is never overwritten.
  - **Resume skills** (2026-12-06): the same AI call that reads the focus extracts every skill the resume shows
    (up to `RESUME_MAXSKILLS`), and they replace the dictionary's suggestions (the dictionary is only the fallback
    until the AI has read it). The job and resume readers share `skillNamingRules` (one skill per item, canonical
    names, domains and soft skills left out), so matching compares like with like. A user-corrected role/stack is
    kept on re-read; only skills refresh. Confirmed skills still override suggestions.
  - A resume is usable with confirmed skills **or** with suggested skills from its current file until confirmed
    (before 2026-11-07 unconfirmed resumes were ignored, so one resume won every job).
- Match statuses: `REVIEW QUEUED APPLYING APPLIED DRY_RUN NEEDS_INPUT BLOCKED FAILED EXPIRED REJECTED CANCELLED`.
  Locked statuses are never changed by re-matching.
- The search's apply mode decides what happens to a match: FULL_AUTO, REVIEW_FIRST (the default) or
  AUTO_ABOVE_SCORE.

### Applying
- **Master controls** (`user_controls`):
  - State: RUNNING, PAUSED or STOPPED.
  - Pace: daily limit, max per hour, per-company monthly limit, active hours with timezone.
  - Dry run, and auto-stop rules.
  - `CanRun` checks state → setup (resume and profile basics) → active hours → limits.
  - **Setup never starts applying on its own**, and Start only works inside active hours.
- `apply_next` (periodic, plus a reschedule after each attempt) picks the user's next QUEUED match, waiting
  1–3 minutes between applications.
- `apply_job` opens the form in the Chrome pool and scans the fields (`scan.js`). It maps each one: ATS field
  names → label rules → skill years → answer bank → LLM (it sees labels only). Then it fills, uploads, checks
  and takes a screenshot. It **never guesses**: an unanswered required field becomes a question in the
  inbox, and the job goes to the Apply by hand list.
- Form handlers exist for **Greenhouse and Lever** only. Companies on other boards have
  `apply_mode=MANUAL` (reason NO_HANDLER), and `recheck_apply_modes` flips them back when a handler ships.
  Users can override the mode per company.
- **Apply by hand list** (`manual_apply_items`):
  - Reasons: MANUAL_COMPANY, NO_HANDLER, CAPTCHA, LOGIN_REQUIRED, NEEDS_INPUT, INTERRUPTED.
  - One item per user and job; actions are snooze, skip and mark applied (which goes to history). Items
    expire and are archived automatically.
  - It fills on every pass, even with the switch off.
  - After the user answers questions, the item is REQUEUED; the bot's retry ends it as BOT_DONE or PENDING.
- `apply_attempts` has partial unique indexes, so a job is never filled twice at once.

### History, alerts, extension
- `applications` row: JD snapshot, the exact resume version, answers, screenshot, `is_dry_run`, and origin
  (AUTO, TEST, MANUAL or EXTENSION). `application_events` is the status timeline: APPLIED VIEWED ASSESSMENT
  INTERVIEW OFFER REJECTED NO_RESPONSE. An OFFER can auto-stop applying.
- `notifications` rows are sent by `notify` jobs. The worker polls Telegram for `/start <code>` and `/stop`.
  `daily_summary` is periodic. **Only one poller per bot token**: don't run a local worker against the prod
  bot.
- Extension tokens (`aaext_…`, hash stored) work on `/api/v1/extension/*` only.
- **Workday assisted filling** (the extension, `extension/README.md`): the user signs in to each company's Workday
  site; on each step the panel scans the fields, `POST extension/queue/:id/resolve` answers them (the bot's field
  mapper plus multi-step rules: source of application, phone type, former employee, country phone code with the
  local number, first work/education entry, resume skills, self-identify date), the extension fills them and marks
  each filled / check / needs you / yours. It never submits, never ticks terms or consent boxes, never touches
  sign-in. After the user's own Submit and Workday's confirmation it calls `complete` (history origin EXTENSION,
  typed answers to the answer bank, company name generalized). `GET extension/lookup?url=` finds the item for an
  application page (`.../job/X_R1/apply/...` matches `.../en-US/job/X_R1`).

### Hardening
- `X-Request-ID` on every request, included in all `*Ctx` logs.
- Rate limits per IP and per user, answering 429 with Retry-After.
- Sentry gets 5xx errors, panics and final job failures.
- The `cleanup` periodic job removes ended sessions, old alerts and ended tokens, and (2026-12-06) **closed jobs
  `CLEANUP_CLOSEDJOBKEEPDAYS` after closing** that no match, application, Apply-by-hand item or attempt points to
  (batches of `CLEANUP_JOBDELETEBATCH`; skip records cascade), plus job readings no job uses. Neon's free plan caps
  storage at **1 GB per project**; jobs were ~400 MB of it, half of that closed jobs.

### River queues (worker)
| Queue | Size (env) | Work |
|---|---|---|
| `default` | `WORKER_MAXWORKERS=10` | crawls, detect, matching after crawls, notify, periodic jobs |
| `llm` | `LLM_WORKERS=2` | `analyze_jd`. A user's own re-match uses `PriorityUser=1`; the crawl backlog uses `PriorityBackground=2` |
| `apply` | browser pool `BROWSER_MAXPAGES=2` | `apply_job`, `apply_now` (dry-run button) |
| `user` | `WORKER_USERWORKERS=3` | `extract_resume_text`, `rematch_user`, a user's `match_jobs`: work a person is waiting for (added 30e8280 so resumes don't wait behind crawls) |

Periodic jobs: `crawl_due_companies`, `recheck_apply_modes`, `apply_next`, `daily_summary`, `cleanup`.
All run on start too.

### API (all under `/api/v1`, except `/health` and `/swagger`)
- `auth/login|callback|config|me|logout`
- `admin/invites`, `admin/users/:id/role|status`, `admin/companies/:id` (+ `/crawl`)
- `profile`, `answers`, `skill-years`, `skills`
- `resumes` (upload, update, delete, file, confirm, skills, view, versions)
- `search-profiles`
- `controls` (+ `start|pause|stop`)
- `companies` (+ `:id/apply-mode`), `jobs/:id`, `jobs/matched` (+ `approve|reject`), `jobs/skipped`,
  `salary-bands`
- `apply/queue`, `apply/dry-run/:matchId`, `manual-apply` (+ `details|screenshot|resume|applied|skip|snooze`),
  `questions` (+ `answer`)
- `applications` (+ `export.csv`, `stats`, `:id`, `screenshots/:which`, `status`)
- `notifications/settings|telegram/link|telegram/test`
- `extension/tokens`, `extension/queue…` (+ `resolve`, `complete`, `resume`), `extension/lookup`
- `dashboard`, `onboarding`

### Web app
- **Pages:** sign-in page with an animated pipeline scene; welcome; onboarding wizard (profile → resume →
  search with category picker → ready, with a "What happens next" panel); dashboard with the master switch;
  Matches (drawer, j/k/a/r keys); Queue; Apply by hand; Questions; History (list, stats, CSV, detail);
  Resumes; Profile; Search editor; Companies (monograms, drawer, add by URL); Settings (pace, hours, dry run,
  alerts, extension keys, salary bands); Admin.
- **Navigation:** ⌘K command palette and g-key shortcuts.
- **Quality bar:** WCAG AA tokens; axe sweep in e2e on desktop and phone, in both themes; performance budget.
  Every list has loading, empty and error states. Optimistic updates with rollback. Filters live in the URL.
- **Setup guidance:** pages show a `SetupGapState` when the resume or profile is missing.

---

## 6. The submit locks (the most important safety rule)

A form is submitted only if **all** of these allow it:
1. **`APPLY_SUBMITENABLED`** in the server env: the main switch for the whole server. **`false` by default**;
   the owner switches it on in `deploy/.env` when they decide to (then `docker compose up -d`).
2. **The form handler's `SupportsSubmit()`**: **true for Greenhouse and Lever** since 2026-11-07 (they have a
   Submit button selector). Every other board has no handler, so its jobs stay on Apply by hand.
3. **Either** the user's **Dry run off** (Settings → Applying; default on), which lets the queue submit, **or**
   the user's **"Submit for real"** on one job in History (`POST /apply/submit/:matchId`), allowed only after a dry
   run of that job that filled the whole form (latest attempt DONE and a dry run). Dry run stays on for the rest.

How a submit works (`applier/form.go`, `submit.js`):
- Only a complete form is submitted: no missing answer, no visible CAPTCHA; required fields are re-checked just
  before the click.
- After the click the page is watched for `APPLY_SUBMITWAITSECONDS`: a confirmation (text or URL) → **Applied**;
  an email-code step → Apply by hand (`EMAIL_CODE`); a CAPTCHA challenge → Apply by hand (`CAPTCHA`); field errors
  that stay → **not sent**, Apply by hand (`SUBMIT_REFUSED`); nothing clear → **Unsure**, recorded as applied and
  **never retried** (a DONE live attempt blocks any new attempt for that job).
- After the click the engine never returns an error, so River never retries a possibly-sent application.
- `APPLY_LIVEFAILURESTOP` refused or unsure submissions in a row pause live applying (`PauseWithReason`) and send a
  Telegram alert.
- Practice-form browser tests (`TEST_BROWSER=1`, `applier/submit_browser_test.go`) cover every outcome; nothing
  in the tests reaches a real company.

## 7. Configuration

- Every setting is in `backend/internal/config/config.go`. Env names are the field path in upper case:
  `Config.DB.DBName` → `DB_DBNAME`. `backend/.env.example` lists every key with a comment. Read it rather than
  this file for exact defaults.
- **Groups:** server, DB, LOG, GOOGLE, AUTH, CRYPTO, TIMEZONE, STORAGE, RESUME, WORKER, SEARCH_DEFAULT*,
  CONTROLS, CRAWL, LLM, MATCH, BROWSER, APPLY, TELEGRAM, NOTIFY, HISTORY, EXTENSION, RATELIMIT, SENTRY,
  CLEANUP, DASHBOARD.
- **`ENV` values:** `local | dev | prod`. **Use `prod`, not "production".** The Dockerfile sets `ENV=prod`.
- The owner's `backend/.env` already has real credentials: Neon, Google OAuth client, B2, Gemini, Groq,
  Anthropic (no credit), Telegram, Sentry, `CRYPTO_KEYS`, and `AUTH_ADMINEMAILS` (the owner's Gmail).
  **Never print or commit them.**

---

## 8. Running locally

```sh
cd backend && make run          # owner's API on :8080 (migrations run on start)
cd backend && make worker       # background worker (crawling etc.); the owner stops it when idle
cd web && npm run dev           # :5173, /api goes to :8080
```

**Your own audit stack** (sign in as any `@example.test` email, no real Google):
```sh
node web/e2e/mock-google.mjs &                    # :9100
ENV=local SERVERPORT=8090 GOOGLE_ISSUERURL=http://localhost:9100 GOOGLE_CLIENTID=e2e-client \
GOOGLE_CLIENTSECRET=e2e-secret GOOGLE_REDIRECTURL=http://localhost:5174/api/v1/auth/callback \
AUTH_WEBBASEURL=http://localhost:5174 AUTH_ADMINEMAILS=audit@example.test AUTH_COOKIESECURE=false \
APPLY_SUBMITENABLED=false  <built binary> appserver      # and the same env with `worker`
cd web && VITE_API_PROXY=http://localhost:8090 npx vite --port 5174
```
Afterwards, delete the `%@example.test` users and invites from the DB and stop everything you started.

**Tests**
- `make test` runs the unit tests.
- `TEST_INTEGRATION=1 go test ./...` adds the DB tests, each in a rolled-back transaction on `autoapply_test`.
- `TEST_DB=container` runs the DB tests on testcontainers instead.
- `TEST_BROWSER=1 … TestLiveDryRun` fills real forms without submitting.
- Web: `npm test`, `npm run e2e`, `npm run budget`.
- After changing API annotations, run `make swagger`, then `npm run gen:api`. CI checks both are current.

---

## 9. Verified results so far

- Full live flow on real services: upload → extract → match → worker dry run on a real Greenhouse form
  (Okta, then Rubrik) → screenshot in B2. Forms with unknown questions correctly ended NEEDS_INPUT; nothing
  was submitted.
- The AI reader sorted 8 real non-engineering job descriptions into the right categories.
- Resume reading: was stuck behind 68 crawls for over 2 minutes; now takes seconds (the `user` queue), with
  first matches in about 30 seconds.
- Dashboard median went from about 1190 ms to about 750 ms (parallel queries; a Neon round trip is ~50 ms).
- Telegram test alert delivered; Sentry test error delivered.
- CI is green on every commit up to `30e8280`.

---

## 10. History (commits on `auto-ongoing`, oldest first)

- **Backend phase B1–B9:**
  - B1: foundation.
  - B2: auth, users, invites.
  - B3: profile, answers, resumes, River.
  - B4: search profiles, controls.
  - B5: companies and crawling.
  - B6: LLM matching.
  - B7: applier, dry run.
  - B8: history, Telegram, extension.
  - B9: hardening and Docker.
  - Then a switch from R2 to B2 and fixes from the first live run.
- **Web phase F1–F9:**
  - F1: foundation.
  - F2: login.
  - F3: onboarding.
  - F4: dashboard.
  - F5: matches.
  - F6: queue and questions.
  - F7: history.
  - F8: resumes, profile, search, companies, settings, admin.
  - F9: ⌘K palette, accessibility, e2e and performance budget.
  - CI fixes: moto S3, swag pinned at v1.16.6.
- `236c3f7`: setup no longer starts applying; Start works only inside active hours.
- `543f520`: Apply by hand list; company apply modes AUTO/MANUAL.
- `8219895`: Workday plus 68 verified companies. `b317222`: Amazon, Eightfold, Oracle. `afd2f3d`: Keka plus
  52 companies (186 total).
- `9055e67`: wider `external_id`. `9cf4bfe`: the by-hand list fills with the switch off; BOT_DONE; dropped the
  job-board setting.
- `2e4b3ab`: **job categories** for all kinds of work, business skills and a reader prompt for any job.
- `630c462`: **Google-only sign-in**; dev login removed; `AUTH_ADMINEMAILS`.
- `3fa1a1f`: **VighnaX** rename, public privacy/terms/bot pages, production deploy setup.
- `7eacc91`: University in the profile; long school dropdowns are searched by typing (college, university,
  saved answer, "Other"); fixed-list institution fields fall back to "Other".
- `e15fcab`: **resume picker** (resume focus, focus fit, AI close-call pick with reason, unconfirmed skills).
- `65038f6`: **real submission** for Greenhouse and Lever (submit step, "Submit for real" on one job, Unsure =
  never retried, auto-pause after refusals), behind `APPLY_SUBMITENABLED`.
- `2a2f9bc`: every Groq model takes its turn. `ab382b7`: daily cleanup of old closed jobs + indexes.
- AI resume-skill extraction with naming rules shared with the job reader; resumes re-read once. Gemini timeouts
  cool down (`LLM_TIMEOUTCOOLDOWNMINUTES`); Claude schema fix and Haiku 5.5 first; target titles beat excluded words.
- **Workday crawl fix** (2026-12-09): 21 of 30 Workday companies were failing with 429. All Workday sites now share one
  pace (1 request/s), crawls run every 12h starting 4 min apart, read 25 job pages each, and a busy or missing job
  page no longer throws the crawl away (the list, which tells closed jobs, is kept).
- **Workday assisted filling**: the browser extension (`extension/`), `resolve` and `lookup` endpoints, install steps
  in Settings → Extension, an "Extension" pill on Workday items. Tested end to end in real Chromium against a local
  server (options → lookup → fill → review → submit → applied). Next: trials on real Workday sites (Barclays, Citi,
  Mastercard) with the owner, then fix what they show.
- **Database diet** (2026-12-11, after Neon's free compute quota stopped prod on 12-09): the worker works in 30-minute
  bursts and closes its connections between them (0 open while asleep, checked locally); the appserver wakes it on
  people's own actions; finished queue jobs kept 6h. Job texts stored without filler (a real posting 7,718 → 3,497
  chars), lz4-compressed; title skips counted per reason/day instead of a row per user per job; skips pruned after
  7 days; closed jobs deleted after 3. Embeddings left as they are (only a few hundred job readings).
- **Extension 1.1.0, every manual job**: on any site the VighnaX icon adds the panel (`activeTab` + `scripting`); a
  general filler (`extension/src/generic/`, built on the bot's scan.js) reads label boxes, Ashby Yes/No buttons,
  react-select and select2 dropdowns, phone-code and currency boxes. Filled the live Greenhouse (Twilio), Lever
  (Hevo) and Ashby (Snowflake) forms in real Chromium against a local server (never submitted). Server: resume goes
  only into the resume upload, step answers in parallel within `EXTENSION_ANSWERSECONDS`, currency → INR, "Mobile
  Phone" is a phone. Lookup matches Ashby `/application` and Keka id paths, and offers every open job when nothing
  is on the site (Amazon). 14 fresher-friendly companies seeded (2026-12-09).
- `e84a247`: DeepSeek + Groq fallback models, provider cooldowns, "Already applied" on Submit for real.
- `b79c1f0` (2026-11-07): crawler busy-slowdown floor and recovery, deadline-aware page reading, BOM and Keka
  "tenant not found"; **43 job categories** with a title browser and skip-word warning; 20 verified companies.
- `30e8280`: **polish pass**:
  - Setup guidance, the `user` queue, a faster dashboard.
  - Company monograms, date-only posting dates, readable resume names.
  - Dropdowns for voluntary questions (gender and similar); tab fades; Pause shown only while running.

---

## 11. Current state (2026-11-07)

- **Production is live** at https://vighnax.duckdns.org (since 2026-11-03): Let's Encrypt certificate, Neon
  `vighnax_prod`, Google OAuth **published**, the owner signed in as admin, Telegram linked, companies and salary
  bands seeded. Dry run on, `APPLY_SUBMITENABLED=false`. The owner's search: REVIEW_FIRST, experience 0–1,
  min 16 LPA, active hours 00:00–10:00 IST (their choice so far).
- Older notes from the deploy day follow.

- **Rename and deploy setup are built** (this commit): VighnaX branding, `/privacy` `/terms` `/bot` public pages,
  `SERVERTRUSTEDPROXIES`, `compose.yaml` + `deploy/` (Caddyfile, web.Dockerfile, deploy.sh, env.prod.example),
  `docs/deploy.md` (the runbook: read it for every deploy question), CI builds and tests the web image.
- **Server:** an Azure VM (Ubuntu 24.04 x64, 2 vCPU/4 GB, Docker + swap) with a static public IP. Access details
  are kept outside this repo.
- **DuckDNS** `vighnax.duckdns.org` points at the VM.
- **Google OAuth**: consent screen stays in **Testing** (publishing needs home page + privacy URL, which exist
  only after launch). The owner's Gmail is a test user; the prod origin and redirect URI were to be added on
  the Clients page. After launch: fill Branding (home, /privacy, /terms, authorized domain) and Publish.
- **Neon**: `vighnax_prod` to be created by the owner (Neon is AWS Singapore, ap-southeast-1).
- Local DB `autoapply_test`: only the owner (ADMIN), no resume. Worker and local servers stopped.
- Some old B2 test files are still to be cleaned up by the owner in the Backblaze console.
- The VM clones the repo with a read-only GitHub deploy key (docs/deploy.md step 4).

## 12. Production setup

Everything is in **`docs/deploy.md`**. In short: `compose.yaml` runs `caddy` (ports 80/443, HTTPS for
`SITE_DOMAIN`, default `vighnax.duckdns.org`; serves `web/dist`; proxies `/api` and `/health`; Swagger not routed;
no source maps), `appserver` and `worker` (`shm_size: 1gb` for Chrome) on network `172.28.0.0/24`, which is what
`SERVERTRUSTEDPROXIES` trusts. Settings: `deploy/.env` on the VM (git- and docker-ignored), from
`deploy/env.prod.example`: `ENV=prod`, `DB_DBNAME=vighnax_prod`, `DB_DBSSLMODE=require`, prod Google redirect,
`AUTH_WEBBASEURL=https://vighnax.duckdns.org`, `AUTH_COOKIESECURE=true`, a **new** `CRYPTO_KEYS`,
`SENTRY_ENVIRONMENT=prod`, **`APPLY_SUBMITENABLED=false`**. Deploys come from `main` via `deploy/deploy.sh`
(pull, build, up, prune); migrations run when the appserver starts; seed once with
`docker compose run --rm appserver seed companies` / `seed salary-bands`. Docker isn't installed on the owner's
Mac, so images are only built in CI and on the VM.

## 13. What's next (in order, unless the owner says otherwise)

1. After each change: CI green on `auto-ongoing`, fast-forward `main`, then the owner runs `./deploy/deploy.sh`
   on the VM (and `seed companies` when the seed grew).
2. Keep the VM's network rules locked down.
3. More Indian companies that hire freshers: most use their own sites, Darwinbox, SmartRecruiters or Workday,
   so few are on Greenhouse/Lever/Ashby/Keka. Each candidate is probed on the board APIs and checked for India
   jobs before it is added.
4. **Later ideas, not requested yet:**
   - A form handler for Keka (Keka companies are MANUAL for now); Ashby or Workday form handlers.
   - Pre-filling NDA-style "full name" questions.
   - Adzuna or Jooble as an optional job source. The owner does **not** want LinkedIn or Naukri alerts.
   - A self-service "delete my account" (the privacy page says the admin deletes on request within 30 days).
   - **Real submission**: only when the owner decides. It needs `SupportsSubmit()` work per handler, plus the
     env switch.
   - A UI hint when a user picks Live mode but the server's main switch is off (`submitEnabled` is in the
     controls response).
