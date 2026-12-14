# JobStride extension

Fills job applications from your JobStride profile, in your own browser: Workday's multi-step flow, and every other
job board or career page (Greenhouse, Lever, Ashby, Keka and others). You check every step and click Submit
yourself. The extension never submits, never ticks terms or consent boxes, and never touches sign-in pages or
passwords.

- **Workday** (`*.myworkdayjobs.com`, `*.myworkdaysite.com`): the panel appears by itself on application pages.
- **Any other site**: click the JobStride icon in Chrome's toolbar. Chrome lets the extension into that tab only, for
  that page (`activeTab`); it never reads other sites in the background.

## How it works

1. **Manual apply** in JobStride lists Workday jobs with an "Extension" pill. Open the application from there.
2. On `*.myworkdayjobs.com` / `*.myworkdaysite.com` application pages (`.../apply/...`) a panel appears at the bottom
   right. It finds the job with `GET /api/v1/extension/lookup?url=…`.
3. **Fill this step** scans the step's fields (`src/workday/scan.ts`), sends labels, kinds, options and current
   values to `POST /api/v1/extension/queue/:id/resolve`, and fills the answers (`src/workday/fill.ts`). Fields are
   outlined: amber = check, red = needs you, dashed blue = yours to tick. It scans once more for questions an answer
   revealed.
4. When you click Next, answers you typed into "needs you" questions are kept (not for work history, education,
   dates or files). After your own Submit and Workday's confirmation, `POST …/complete` records the application
   (history origin EXTENSION) and saves those answers to the answer bank.

The key (`aaext_…`, from Settings → Extension) is stored in `chrome.storage.local` and only the background worker
uses it; content scripts never see it.

## Layout

```
static/manifest.json   Manifest V3 (version comes from package.json at build time)
static/options.html    settings page: JobStride address + key, "Save and test"
src/background.ts      the only part that calls JobStride; remembers each tab's application (storage.session)
src/content.ts         starts the controller on application pages (Workday changes pages without reloading)
src/controller.ts      sign-in → start → steps → review → submitted; Next/Submit click tracking
src/panel.ts           the panel (shadow DOM, textContent only)
src/site.ts, sites.ts  a Site is how a page is read and filled; siteFor(url) picks Workday or the general filler
src/workday/           selectors.ts (every Workday selector), scan.ts, fill.ts, step.ts, steps.ts, match.ts, dom.ts
src/generic/           the general filler: scan.ts (label boxes, Yes/No buttons, searchable and select2 dropdowns,
                       phone-code and currency boxes), fill.ts, site.ts (sign-in / form / submitted, Submit button)
test/                  Vitest + jsdom against fake-workday.ts and fake-boards.ts, stand-ins built from the boards' real
                       public forms (Lever, Greenhouse, Ashby, Keka)
```

## Commands

```
npm ci
npm test              unit tests
npm run typecheck
npm run format:check
npm run build         → dist/ (load it with "Load unpacked")
node build.mjs --zip out/jobstride-extension.zip
```

The web image (`deploy/web.Dockerfile`) builds the zip and serves it at `/downloads/jobstride-extension.zip`.

## Install (Chrome or Edge)

Download the zip from Settings → Extension, unzip it into a folder you keep, open `chrome://extensions`
(`edge://extensions`), turn on Developer mode, **Load unpacked**, choose the folder, and paste your key into the
options page that opens. After an update, download again, replace the folder and click the reload icon.

## Real-site trials

The fake page in `test/` follows Workday's markup, but each company's Workday differs a little. When a field isn't
filled on a real site, the fix is almost always in `src/workday/selectors.ts` or `scan.ts`. Note the step, the
question and what the panel said, and save the field's HTML (right-click → Inspect → Copy outerHTML, with personal
data removed) as a new test case.
