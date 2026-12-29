// After `vite build`: writes the public pages out as HTML with their own title, description and text, for search
// engines and link previews that don't run the app. app.html is the empty shell for everything behind the sign-in.
import { readFileSync, rmSync, writeFileSync } from 'node:fs'
import { fileURLToPath, pathToFileURL } from 'node:url'

import { build } from 'vite'

const dist = fileURLToPath(new URL('../dist/', import.meta.url))
const out = fileURLToPath(new URL('../node_modules/.prerender/', import.meta.url))
await build({
  logLevel: 'warn',
  build: { ssr: 'src/seo/prerender.ts', outDir: out, emptyOutDir: true, sourcemap: false, copyPublicDir: false },
})
const { render, PUBLIC_PAGES, SITE, organization } = await import(pathToFileURL(`${out}prerender.js`).href)

const shell = readFileSync(`${dist}index.html`, 'utf8')
const TITLE = '<title>JobStride</title>'
const ROOT = '<div id="root"></div>'
if (!shell.includes(TITLE) || !shell.includes(ROOT)) throw new Error('index.html is not the plain shell: run vite build first')

const esc = (s) => s.replaceAll('&', '&amp;').replaceAll('"', '&quot;').replaceAll('<', '&lt;')
for (const p of PUBLIC_PAGES) {
  const text = await render(p.path)
  if (!text.includes('<h1') || text.length < 500) throw new Error(`${p.path} came out empty`)
  const url = SITE + (p.canonical ?? p.path)
  const head = [
    `<title>${esc(p.title)}</title>`,
    `<meta name="description" content="${esc(p.description)}" />`,
    `<link rel="canonical" href="${url}" />`,
    `<meta property="og:type" content="website" />`,
    `<meta property="og:site_name" content="JobStride" />`,
    `<meta property="og:title" content="${esc(p.title)}" />`,
    `<meta property="og:description" content="${esc(p.description)}" />`,
    `<meta property="og:url" content="${url}" />`,
    `<meta property="og:image" content="${SITE}/og.png" />`,
    `<meta name="twitter:card" content="summary_large_image" />`,
    // the app draws the page itself: its plain text shows only where scripts don't run
    `<script>document.documentElement.classList.add('js')</script>`,
    `<style>.js #plain{display:none}#plain{max-width:720px;margin:0 auto;padding:32px 20px}</style>`,
    ...(url === `${SITE}/` ? [`<script type="application/ld+json">${JSON.stringify(organization)}</script>`] : []),
  ].join('\n    ')
  // replacements as functions: the text may hold "$&"
  const html = shell.replace(TITLE, () => head).replace(ROOT, () => `<div id="root"><div id="plain">${text}</div></div>`)
  writeFileSync(`${dist}${p.path === '/' ? 'index' : p.path.slice(1)}.html`, html)
}
writeFileSync(`${dist}app.html`, shell.replace(TITLE, `${TITLE}\n    <meta name="robots" content="noindex" />`))
rmSync(out, { recursive: true, force: true })
console.log(`✓ ${PUBLIC_PAGES.length} public pages written as HTML`)
