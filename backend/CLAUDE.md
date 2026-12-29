# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Commands

### Application Commands
- `make run` - Run migrations, then start the API server (`go run cmd/main.go appserver`)
- `make worker` - Start the background job worker (River): resume extraction, crawling, matching, applying
- `make dev` - Create the database if missing, then run the appserver with hot reload (Air)
- `make app-build` - Build the application into `bin/autoapply`
- `make test` - Run all unit tests with the race detector
- `TEST_INTEGRATION=1 make test` - Also run database tests (each test in a rolled-back transaction on the DB from `.env`)
- `make lint` - Run golangci-lint for static code analysis
- `make fmt` - Format code (gofumpt + goimports)
- `make swagger` - Generate swagger documentation from code annotations
- `go run cmd/main.go crypto genkey` - Print a new AES-256 key for `CRYPTO_KEYS`

### Database Management
- `make migrate` - Run database migrations (`go run cmd/main.go migrate`)
- `make rollback` - Roll back the last migration; `make rollback version=<migration id>` rolls back to a specific migration
- `make generate-migration name=<name>` - Generate a new gormigrate migration file using a timestamp
  (then add it to `getMigrations()` in `migrations/migration.go`)
- `make db-create` - Create the database named by `DB_DBNAME` if it does not exist

The database is chosen only by `DB_*` values in `backend/.env` (currently `autoapply_test`).

## Architecture Overview

Go service following Clean Architecture, laid out like the cognito service.

### Core Architecture Layers
1. **Application Layer** (`internal/application/<module>/`): one folder per feature with
   `controller.go`, `service.go`, `dto.go`, `constants.go`.
2. **Infrastructure Layer** (`internal/infrastructure/`):
   - `appserver/` - HTTP server setup and routing (`routes.go` has one `registerXRoutes` per module)
   - `repository/` - Database access layer (GORM-based), one file per table
   - `storage/` - PostgreSQL connection via GORM (singleton)
   - `httperror/` - `AppError` returned by controllers, services and repositories
   - `logger/` - process-wide logger (`logger.GetLogger()`)
   - `client/` - External service clients (added per phase step)
3. **Domain Layer** (`internal/entity/`): core entities and `BaseModel` (nanoid IDs).

### Key Components
- **Service Registration**: all services are built in `internal/service.go`; outside clients in `internal/infra_service.go`
- **Configuration**: singleton in `internal/config/`; defaults in struct tags, overridden by env vars
  (field path upper-cased, e.g. `Config.DB.DBName` -> `DB_DBNAME`)
- **Database**: PostgreSQL with GORM and gormigrate; migrations are Go files in `migrations/` with timestamp IDs
- **Validation**: `pkg/customvalidator` (go-playground/validator, `validate` tags) set as gin's binding validator
- **Logging**: `pkg/loggerlib` (slog-backed): `Infof`, `Errorf`, `InfoCtx`, `ErrorCtx`, ...

### Development Patterns
- Controller -> Service -> Repository; every layer returns `httperror.AppError`
- `wrapHandler` in routes renders errors as `{"code", "message", "errorCode"}`
- DTOs separate request/response from entities
- Enums live in `internal/enum/<name>enum/` (string type + constants + map)
- Repository methods take an optional `db *gorm.DB` as the last argument (a transaction; nil = default DB)
- Migrations define their own snapshot structs (not entities) and use `tx.AutoMigrate` / `tx.Exec`
- External clients are abstracted behind interfaces
- Dry-run is the default for applying; never submit a real application unless dry-run is explicitly off

### Auth & Access (B2)
- Google sign-in (OAuth code flow + PKCE + nonce, `internal/infrastructure/client/google`); invite-only access
- Session cookie `aa_session` holds a random token; the `sessions` table stores only its SHA-256 hash
- `AuthMiddleware` (appserver/auth_middleware.go) puts `userId`, `role`, `sessionId` in the context;
  services read them with `common.ExtractUserIdFromCtx(ctx)` and never trust a user id from the client
- Every table with user data has `user_id`, and every repository query for it filters by `user_id`
- Roles: `ADMIN` / `USER` (`roleenum`). Admin routes live under `/api/v1/admin` behind `RequireRole(ADMIN)`;
  admins manage invites and users only, they cannot read other users' data
- Sign-in is Google only (there is no dev login). Emails in `AUTH_ADMINEMAILS` always sign in as active ADMINs,
  invited or not; everyone else needs an invite
- `GOOGLE_ISSUERURL` may point at a stand-in Google only when `ENV=local` (`web/e2e/mock-google.mjs` in CI)
- Google login ends in the web app: success redirects to `AUTH_WEBBASEURL` + the `next` path given to
  `/auth/login?next=`, a refused login to `/login?error=<reason>` (not_invited, disabled, cancelled, expired…)
- No data encryption at rest; `CRYPTO_KEYS` only seals the short-lived OAuth state cookie
- Multi-step writes use `repository.Transactor.WithTransaction`; pass its `tx` to each repository call

### Configuration
- Every limit, threshold, interval and default lives in `internal/config/config.go` with a `default:` tag and is
  overridable from env (`RESUME_LOCKHOURS`, `WORKER_FETCHPOLLSECONDS`, ...). `TestEnvExampleMatchesConfig` fails
  if a setting is missing from `.env.example`, so add new settings there in the same change.

### Background jobs (B3+)
- River job queue in Postgres. Job args live in `internal/infrastructure/queue/jobargs.go`; workers are registered
  in `internal/infrastructure/worker/routes.go` (like appserver routes) and call application services.
- Enqueue with `queue.JobQueue.Enqueue(ctx, args, opts, tx)` inside the same transaction as the data change.
- The worker works in **bursts** (`worker/burst.go`, `WORKER_BURSTMINUTES`, 0 = always on) so a database billed by
  awake time (Neon) can sleep: each burst starts River, queues the scheduled jobs that are due (`periodic_runs`, not
  River's periodic jobs), works until nothing is due for `WORKER_IDLESECONDS` (a job due within
  `WORKER_STAYAWAKEMINUTES` keeps it going), then stops River and closes every connection. The appserver's queue
  (`queue.WithWakeUps`) POSTs `WORKER_WAKEURL` after queueing, so people's own actions start a burst at once.
- Job texts are stored without filler (`source.StripFiller`) while `jd_hash` stays on the published text; title
  skips are daily counts (`skip_counts`) plus `MATCH_TITLESKIPSAMPLES` example rows; cleanup prunes skips
  (`CLEANUP_SKIPKEEPDAYS`), trims old texts (`CLEANUP_TRIMBATCH`) and deletes closed jobs after 3 days.
- Files (resumes, screenshots) go to Backblaze B2 (S3 API) via `client/storage.FileStorage`; `storagetest.MemoryStorage` in tests.

### Crawling & matching (B5-B6)
- `infrastructure/source` fetches Greenhouse/Lever/Ashby/Workday boards politely (per-host rate limit, robots.txt);
  Workday lists have no descriptions, so it is an `IncrementalSource`: only new jobs' pages are read
  (CRAWL_MAXDETAILSPERCRAWL per crawl) and known jobs return `KeepStoredDetails`. Workday gives the total only on page 1.
  SmartRecruiters is not crawled: its API's robots.txt disallows all bots.
- `KEKA` (token = tenant, `{tenant}.keka.com/careers`): one public request per company under `/careers`, the only path
  its robots.txt opens. Salary amounts are read by size (lakhs / monthly / yearly) because Keka's period code is unreliable.
- Own careers sites: `AMAZON` (amazon.jobs), `EIGHTFOLD` (token `host/domain`; tries the `pcsx` API, then `apply/v2`)
  and `ORACLE_HCM` (Oracle Recruiting Cloud, token `host/siteNumber`). They list jobs worldwide, so only
  CRAWL_OWNSITECOUNTRY's are read; Eightfold and Oracle are incremental like Workday. None has a form handler,
  so their companies are MANUAL. A site answering 429/503 is retried after Retry-After (CRAWL_BUSY*) and slowed down.
  Workday turns our crawler away at many companies (429), so those that publish the same jobs on a careers site that allows
  crawlers are read there: `PHENOM` (token `host/country/language`; its own search at `/widgets`), `CAREERS_SITE` (token
  `host/sitemap path`; links that name India or a city, then each page's JobPosting data) and `JOB_FEED` (an XML feed, token = its
  address). They can't be recognised from a link: add them in the seed file. For a new company check its own robots.txt first.
  All Workday sites share one pace (`CRAWL_SHAREDPACEDOMAINS`, `CRAWL_SHAREDRATEPERSECOND`): Workday limits per visitor
  across companies. Workday crawls run every `CRAWL_WORKDAYINTERVALHOURS`, start `CRAWL_WORKDAYSPACINGMINUTES` apart and read
  `CRAWL_WORKDAYMAXDETAILS` job pages; a busy or missing job page skips the rest, but a failed list still fails the crawl.
  `application/company` diffs each crawl into new/changed/unchanged/closed jobs and notifies matching.
- `application/matching` runs cheap filters first (dedup, freshness, title, location, experience, company, CTC),
  then LLM analysis (cached per `jd_hash`, `analyze_jd` on the `llm` queue), then job category, skills and score.
- Job categories (`jobcategoryenum`, 43 kinds of work in 7 groups) are the analysis's `roleCategory`; each search
  picks some from `jobcategoryenum.Selectable`, which the web picker (`web/src/features/search/options.ts`) must
  mirror (a test checks). OTHER passes only when the title names a wanted kind or target role; `jobcategoryenum.Related` pairs (full stack with backend/frontend, …) pass
  both ways at a lower role score. A new category also needs: the reader prompt, a `titleRoles` pattern, resume
  tag words, a skip-reason label, and its titles in the web options.
  A resume with no category-naming role tags scores the role part against the search's categories.
  `pkg/skills/skills.json` covers business skills too (check new aliases against JD boilerplate before adding).
- `client/llm.Router` tries providers in `LLM_ANALYZEPROVIDERS` order and falls back to the keyword analyzer when
  no key is set; keyword results are re-analyzed once an LLM key exists.
- Queues: `default` (crawls, matching after crawls), `llm` (AI reads, LLM_WORKERS), `apply` (browser), and `user`
  (WORKER_USERWORKERS) for work a person waits on: resume reading and re-matching after their own changes. AI reads
  for a user's re-match go in at `queue.PriorityUser`, ahead of the crawl backlog (`PriorityBackground`).
- The score never drops a job: everything that passes the filters is a match, sorted by score. `MinMatchScore` only keeps
  FULL_AUTO from applying to loose fits, and decides which matches are worth AI calls (review, resume pick, re-reading) and count for the ATS keywords.
- `user_job_matches.approved_by_user` says who queued a match: a re-match keeps the user's own approval, and sends one the
  apply mode queued back to review when the search no longer allows it. Approve only through `ApproveMatch` / `Approve`.
- Expired matches nobody acted on are deleted after CLEANUP_EXPIREDMATCHKEEPDAYS, so their closed jobs can go too.
- Matches in `matchstatusenum.Locked` statuses are never changed by re-matching. Skips are kept in `skipped_jobs`.

### Find jobs (`application/discover`)
- Every open job, scored in memory against the resume in use (kind of work 35, skills 45, experience 20), without AI; an
  AI fit review is blended in with `MATCH_FITWEIGHT`. Filters run in SQL on the **job facts** (`entity.JobFacts` on
  `jobs`: kinds, level, cities, in_india, exp_min/max, skills), read from each posting by `company.ReadFacts` when it is
  crawled. After changing how facts are read, set `facts_read = false`: the `read_job_facts` job fills them again.
- `Pick` puts any job into the user's matches (`user_job_matches.picked`): re-matching never changes a picked match except
  to move it to the resume's current version (`refreshPicked`). A second posting of the same job returns the first match.
- `Compare` (`compare.go`, PLAN_JOBCOMPARE: Pro+) quotes the posting and the resume side by side, skill by skill, without AI. Only
  jobs, projects, certificates and achievements show a skill in use; the summary and skills list just name it (LISTED).
- `AskReferral` (`referral.go`, PLAN_REFERRALS, `referral_asks`): 2-4 people at the company to ask plus a message and a short
  note (no greeting: the web app adds the first name). People are public LinkedIn profiles from Claude's web search
  (`llm/people.go`); LinkedIn itself is never read, and names, links and employer must be in a search result. A company's search is
  shared by all users for REFERRAL_KEEPDAYS (`people_searches`). The credit is given back when fewer than REFERRAL_MINPEOPLE
  are found or the AI fails. The user sends everything themselves. REFERRAL_HIDDENPROFILES: people who asked not to be shown.
- `Draft` writes cover letters and answers (`llm/draft.go`), metered per job (PLAN_MESSAGES);
  `resumedoc.CheckText` drops each sentence claiming a skill, number, name or employer the resume lacks. Nothing is sent.
- Followed companies (`company_follows`): the `follow_alerts` job (NOTIFY_FOLLOWEDMINUTES) sends each user one Telegram message
  about jobs that came in since the last look and fit at least NOTIFY_FOLLOWEDMINFIT.
- A crawl the site is too busy for (429/503, also on its robots.txt) or that runs out of time isn't retried at once: what was
  read is kept (`ErrPartialList`) and each failed check doubles the wait to the next, up to `CRAWL_FAILEDMAXHOURS`.
- A crawl refused with a human check (`source.ErrChallenged`) marks the company BLOCKED and is tried again only after
  `CRAWL_BLOCKEDRECHECKDAYS`; never work around one. A list read in part (`ErrPartialList`) doesn't close unseen jobs at once.

### Plans and limits (`application/plan`)
- Free / Pro / Pro+ (`planenum`); every limit is one `PLAN_*` setting, "Free,Pro,Pro+" (-1 no limit, 0 not in the plan). A paid
  plan is a pass for some days (`user_plans`), never renewed automatically; users buy it (Payments below) or an admin gives it.
  An admin without a plan row has everything (`Access.Everything`), but Pro+'s AI reviews and sizes; give yourself FREE to preview.
- Services ask `plan.Gate`, never the plan's name: `Need` (in the plan?), `Room` (how many at once), `Take`/`GiveBack` (credits,
  `plan_uses`: one per job, with tries), `Show` (is this job opened?), `Opened` (which of these). Refusals are 402 with the text.
- On a plan that limits jobs or matches, one that isn't opened is sent locked (kind of work, cities, mode, age, fit): anything new
  that returns a job must go through `Opened`/`Show`, and a search must not tell its company (`JobFilter.OpenedBy`).
- After matching, `ReviewBest` queues AI reviews best first: each user's first MATCH_FIRSTREVIEWS go ahead of everyone's others.
- Tests: `plantest.New(tx)` (launch numbers), `plantest.Give` puts a user on a plan; a test user is on Free otherwise.

### Payments (`application/payment`) and accounts (`application/account`)
- Cashfree (`client/cashfree`), on its own page. `payments` rows are made before the order and share its id. Something is given only in
  `settle`, after Cashfree's own API says the order is PAID: the browser coming back, the signed webhook and the `settle_payments` job
  only say when to ask. The row is locked, so it is given once. `plan.Buyer` (`plan/purchase.go`) does the giving: NEW, RENEW (days added to
  the end), UPGRADE (Pro+ for the days left, at the difference in price), CREDITS (`plan_extras`, spent after the plan's own, end with it).
- `PAYMENT_ENABLED` is off by default. With sandbox keys on a server that isn't local only admins can buy, or a test card would give Pro.
- Purchases are final. Admins refund (Admin → Payments) only double charges and payments with a `problem` (paid, but it gave nothing).
  Cashfree takes refunds only from servers in its IP whitelist. An attempt says NOT_ATTEMPTED while the bank is still deciding.
- Public job pages (`application/site`, `/job-openings`, `/sitemap.xml`): plain HTML for search engines and people without an account,
  outside `/api`. One snapshot of the open India jobs is kept in memory and made again every `SITE_REFRESHMINUTES`; pages with too few jobs
  (`SITE_MIN*`) say `noindex` and stay out of the sitemap. They show titles and companies, never a posting's text or link.
  `SITE_SIGNUPOPEN` only changes what they say about joining.
- Coupons (`coupon.go`, Admin → Coupons): a percent off for a number of payments, test and real ones alike, any number per person.
  Uses are counted from `payments`: paid ones, and open ones hold a use until they end. A user's own open try is closed when they start again.
- Prices are in `PAYMENT_PRICE*` and in the web's `features/auth/plans.ts`, `routes/about.tsx`: change them together.
- `CASHFREE_SANDBOX_TEST=1` with test keys in the environment runs `TestSandbox` against Cashfree's test server.
- `account`: a zip of the user's data and deletion. A new table with a `user_id` must be added to `repository.OwnedTables` or `NotCopied`
  (a test fails otherwise) and cascade from `users`; new stored files go into `AccountRepository.Files`. Payments stay without the user.

### Resume writer (`application/writer`)
- Resumes written as LaTeX-style source, on their own (`written_resumes`) until `Use` uploads the printed PDF as a resume.
  `pkg/resumetex` reads the source into a `resumedoc.Doc` (also common Overleaf templates) and writes it back; it never runs
  TeX. What it can't read is a `Problem` with its line. `Standalone` is the file for Overleaf (`preamble.tex`: check it with a
  real TeX after changing it). `Write` then `Parse` must give back the same text (`faithful_test.go`); a section of the
  user's own whose title sounds like a usual one is written as `\ownsection`.
- Saves carry the open editor's id and save number, so a save whose answer got lost can be sent again without a conflict.
- `Preview` is stateless and uses no AI: page HTML, ATS report and problems. Rewording goes through
  `resume.RewriteDoc` (metered, fact-checked, contact details never sent). PDFs print in the worker (`print_written`).

### Applying (B7)
- **The bot is off** (`APPLY_BOTENABLED=false`, the default; "Coming soon" to users). While off, nothing fills a form for anyone:
  every approved match goes to the Manual apply list at once (`ListApproved`; reason APPROVED), `Tick` only tidies and lists,
  dry run and submit are refused, automatic apply modes wait for the user, and answered questions don't requeue. The web app
  hides everything of the bot's (`botEnabled` on `/auth/me`). The rest of this section describes the bot when it is on.
- `infrastructure/browser` is a lazy go-rod Chrome pool (`BROWSER_MAXPAGES`); `infrastructure/applier` has one handler per
  ATS form (Greenhouse, Lever) on a shared engine: scan fields (`scan.js`), upload resume, fill, verify, screenshot.
- `application/apply` maps fields (ATS field names → label rules → skill years → answer bank → LLM with labels only) and
  never guesses: an unanswered required field goes to the Unanswered inbox and the Manual apply list.
- Manual apply list (`manual_apply_items`, `/api/v1/manual-apply`): jobs the bot can't submit — MANUAL companies
  (never opened), boards with no form handler, and CAPTCHA / login / unanswered-question stops. One item per user+job,
  sorted by tier, score, freshness; snooze, skip, mark applied (→ history), auto-expire and auto-archive.
  Queued matches the bot won't fill are listed on every apply pass (`ListByHand`) whatever the user's switch says;
  only bot-fillable matches wait for the switch. After answered questions the item is REQUEUED: the bot's retry ends
  it as BOT_DONE (form finished) or PENDING again (failed for good).
- Companies have `apply_mode` AUTO/MANUAL (+ reason); users override it per company (`user_company_prefs`). New
  companies are detected by a `detect_company` job (job board, sign-in wall); `recheck_apply_modes` flips NO_HANDLER
  companies back to AUTO when a handler ships; APPLY_BLOCKSBEFOREMANUAL blocks in a row switch a company to MANUAL.
  `CompanyRepository.Save` never writes the apply-mode columns: use `SetApplyMode`, `AddBlock`, `ResetBlocks`.
- Submit needs three locks open: user `dryRun=false`, `APPLY_SUBMITENABLED=true`, a handler with `SupportsSubmit()`.
  Phase 1 handlers return false, so nothing is ever submitted.
- `apply_next` (periodic) and the end of each attempt schedule the user's next application after a 1-3 min gap;
  `apply_attempts` has partial unique indexes so a job is never filled twice at once or submitted twice.
- `TEST_BROWSER=1 go test ./internal/application/apply -run TestLiveDryRun -v` fills real forms without submitting.

### History, alerts and the extension (B8)
- `application/history` writes an `applications` row (JD snapshot, exact resume version, answers, screenshot,
  `is_dry_run`, `origin` AUTO/TEST/MANUAL/EXTENSION) inside the apply transaction; `application_events` is the status
  timeline. An OFFER stops applying when `autoStopOnOffer` is on. `history.UsageCounter` (origin AUTO) feeds the limits.
- `application/notification` stores each alert in `notifications` and sends it from a `notify` job; the worker polls
  Telegram (`PollTelegram`) for `/start <code>` and `/stop`. Empty `TELEGRAM_BOTTOKEN` turns Telegram off.
- Extension tokens (`aaext_...`, SHA-256 hash stored) work only on `/api/v1/extension/*` via `ExtensionAuthMiddleware`.
- The extension (`/extension`, Workday assisted filling) asks `POST /extension/queue/:id/resolve` for each step's fields
  (`apply/extension_fields.go`: the bot's mapper via `buildMapper`, plus multi-step rules) and `GET /extension/lookup`
  for the item of an application page. Terms/consent checkboxes always come back YOURS; it never submits.
  It works on any site (the toolbar icon adds the panel); only the resume upload gets the resume, and a step's answers
  are computed in parallel within EXTENSION_ANSWERSECONDS.

### Hardening (B9)
- Every request gets an `X-Request-ID` (kept from the caller when safe) that appears in all `*Ctx` log lines.
- `RateLimitByIP` (all routes except /health) and `RateLimitByUser` (logged-in routes) answer 429 with Retry-After.
- `errorreport` sends 5xx responses, panics and a River job's final failure to Sentry when `SENTRY_DSN` is set.
- The `cleanup` periodic job (`application/maintenance`) deletes ended sessions, old alert logs and ended tokens.
- `TEST_INTEGRATION=1 TEST_DB=container go test ./...` runs the database tests on a throwaway Postgres
  (testcontainers-go, needs Docker) instead of the database in `.env`.
- `docker build .` at the repo root builds one image with Chromium and poppler; run it with `appserver` or `worker`
  as the command and the settings as environment variables.

### Production (JobStride)
- The product is called JobStride (repo, Go module, DB and bucket names stay `autoapply`). Live at
  https://jobstride.in on an AWS Lightsail server: `compose.yaml` runs `db` (Postgres 17 + pgvector, `pgdata` volume),
  `caddy` (`deploy/web.Dockerfile` + `deploy/Caddyfile`: HTTPS, www → plain domain, web app, `/api` and `/health`
  proxied, Swagger not routed), `appserver` and `worker`; settings in
  `deploy/.env` (template `deploy/env.prod.example`). Runbook: `docs/deploy.md`; deploy with `deploy/deploy.sh` from `main`.
- `SERVERTRUSTEDPROXIES` (Caddy's compose subnet) makes gin read the client IP from X-Forwarded-For.

### API Documentation
- Swagger UI at `/swagger/index.html`; run `make swagger` after changing annotations
- API endpoints follow RESTful patterns under `/api/v1/`; health is at `/health`
