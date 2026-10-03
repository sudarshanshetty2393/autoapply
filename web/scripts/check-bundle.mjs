// Performance budget: what the first page load downloads (entry script, its preloads and the CSS),
// and the biggest chunk loaded later. Run after `vite build`. Limits in KB of gzip, overridable by env.
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { gzipSync } from 'node:zlib'

const BUDGET = {
  initialJs: Number(process.env.BUDGET_INITIAL_JS_KB || 160),
  css: Number(process.env.BUDGET_CSS_KB || 25),
  lazyChunk: Number(process.env.BUDGET_LAZY_CHUNK_KB || 110),
}

const dist = new URL('../dist/', import.meta.url).pathname
const html = readFileSync(join(dist, 'index.html'), 'utf8')
const gz = (file) => gzipSync(readFileSync(join(dist, file))).length / 1024
const refs = (re) => [...html.matchAll(re)].map((m) => m[1].replace(/^\//, ''))

const initial = [...new Set([...refs(/<script[^>]+src="([^"]+\.js)"/g), ...refs(/<link[^>]+rel="modulepreload"[^>]+href="([^"]+)"/g)])]
const css = refs(/<link[^>]+rel="stylesheet"[^>]+href="([^"]+\.css)"/g)
const lazy = readdirSync(join(dist, 'assets'))
  .filter((f) => f.endsWith('.js') && !initial.includes(`assets/${f}`))
  .map((f) => ({ f, kb: gz(`assets/${f}`) }))
  .sort((a, b) => b.kb - a.kb)

const initialKb = initial.reduce((s, f) => s + gz(f), 0)
const cssKb = css.reduce((s, f) => s + gz(f), 0)
const biggest = lazy[0] ?? { f: '-', kb: 0 }

const rows = [
  ['first load JS', initialKb, BUDGET.initialJs, `${initial.length} files`],
  ['CSS', cssKb, BUDGET.css, `${css.length} files`],
  ['biggest lazy chunk', biggest.kb, BUDGET.lazyChunk, biggest.f],
]
let over = false
for (const [name, kb, limit, note] of rows) {
  const ok = kb <= limit
  over ||= !ok
  console.log(`${ok ? '✓' : '✗'} ${name.padEnd(20)} ${kb.toFixed(1).padStart(6)} KB gz  (budget ${limit} KB)  ${note}`)
}
if (over) {
  console.error('\nOver the performance budget. Split the code or raise the budget on purpose.')
  process.exit(1)
}
