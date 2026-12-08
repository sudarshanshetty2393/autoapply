// Builds the extension into dist/ and, with --zip <file>, packs it into a zip the web app offers for download.
// Icons are drawn here and the zip is written here too, so the build needs nothing but esbuild.

import { build } from 'esbuild'
import { cpSync, mkdirSync, readFileSync, readdirSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { dirname, join, relative } from 'node:path'
import { deflateSync } from 'node:zlib'

const out = 'dist'
const pkg = JSON.parse(readFileSync('package.json', 'utf8'))

rmSync(out, { recursive: true, force: true })
mkdirSync(join(out, 'icons'), { recursive: true })

await build({
  entryPoints: { background: 'src/background.ts', content: 'src/content.ts', options: 'src/options.ts' },
  outdir: out,
  bundle: true,
  format: 'iife',
  target: 'chrome116',
  minify: false, // readable code makes the Chrome Web Store review and debugging on real sites easier
  legalComments: 'none',
  logLevel: 'warning',
})

const manifest = JSON.parse(readFileSync('static/manifest.json', 'utf8'))
manifest.version = pkg.version
writeFileSync(join(out, 'manifest.json'), JSON.stringify(manifest, null, 2) + '\n')
cpSync('static/options.html', join(out, 'options.html'))

for (const size of [16, 48, 128]) writeFileSync(join(out, 'icons', `icon${size}.png`), icon(size))

const zipAt = process.argv.indexOf('--zip')
if (zipAt > 0) {
  const target = process.argv[zipAt + 1]
  if (!target) throw new Error('--zip needs a file name')
  mkdirSync(dirname(target), { recursive: true })
  writeFileSync(target, zip(out))
  console.log(`packed ${target}`)
}
console.log(`built ${out}/ (version ${pkg.version})`)

// icon draws a teal rounded square with a white "V".
function icon(size) {
  const px = Buffer.alloc(size * size * 4)
  const r = size * 0.22
  const strokes = [
    [0.27, 0.28, 0.5, 0.74],
    [0.73, 0.28, 0.5, 0.74],
  ]
  const half = size * 0.075
  for (let y = 0; y < size; y++) {
    for (let x = 0; x < size; x++) {
      const i = (y * size + x) * 4
      const cx = Math.min(Math.max(x + 0.5, r), size - r)
      const cy = Math.min(Math.max(y + 0.5, r), size - r)
      const inside = Math.hypot(x + 0.5 - cx, y + 0.5 - cy) <= r
      if (!inside) continue
      const onV = strokes.some(
        ([x1, y1, x2, y2]) => distToSegment(x + 0.5, y + 0.5, x1 * size, y1 * size, x2 * size, y2 * size) <= half,
      )
      const [cr, cg, cb] = onV ? [255, 255, 255] : [11, 110, 138]
      px[i] = cr
      px[i + 1] = cg
      px[i + 2] = cb
      px[i + 3] = 255
    }
  }
  return png(size, px)
}

function distToSegment(px, py, x1, y1, x2, y2) {
  const dx = x2 - x1
  const dy = y2 - y1
  const t = Math.max(0, Math.min(1, ((px - x1) * dx + (py - y1) * dy) / (dx * dx + dy * dy)))
  return Math.hypot(px - (x1 + t * dx), py - (y1 + t * dy))
}

function png(size, rgba) {
  const raw = Buffer.alloc((size * 4 + 1) * size)
  for (let y = 0; y < size; y++) rgba.copy(raw, y * (size * 4 + 1) + 1, y * size * 4, (y + 1) * size * 4)
  const ihdr = Buffer.alloc(13)
  ihdr.writeUInt32BE(size, 0)
  ihdr.writeUInt32BE(size, 4)
  ihdr.set([8, 6, 0, 0, 0], 8)
  return Buffer.concat([
    Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
    chunk('IHDR', ihdr),
    chunk('IDAT', deflateSync(raw)),
    chunk('IEND', Buffer.alloc(0)),
  ])
}

function chunk(type, data) {
  const len = Buffer.alloc(4)
  len.writeUInt32BE(data.length)
  const body = Buffer.concat([Buffer.from(type, 'ascii'), data])
  const crc = Buffer.alloc(4)
  crc.writeUInt32BE(crc32(body))
  return Buffer.concat([len, body, crc])
}

// zip packs a folder (deflated entries, fixed timestamp so the same input gives the same file).
function zip(dir) {
  const files = walk(dir).sort()
  const parts = []
  const central = []
  let offset = 0
  for (const path of files) {
    const name = Buffer.from(relative(dir, path).split('\\').join('/'))
    const data = readFileSync(path)
    const packed = deflateSync(data, { level: 9 }).subarray(2, -4) // raw deflate: strip the zlib header and checksum
    const crc = crc32(data)
    const local = Buffer.alloc(30)
    local.writeUInt32LE(0x04034b50, 0)
    local.writeUInt16LE(20, 4)
    local.writeUInt16LE(0, 6)
    local.writeUInt16LE(8, 8)
    local.writeUInt16LE(0, 10)
    local.writeUInt16LE(0x5921, 12) // 2024-09-01
    local.writeUInt32LE(crc, 14)
    local.writeUInt32LE(packed.length, 18)
    local.writeUInt32LE(data.length, 22)
    local.writeUInt16LE(name.length, 26)
    parts.push(local, name, packed)

    const entry = Buffer.alloc(46)
    entry.writeUInt32LE(0x02014b50, 0)
    entry.writeUInt16LE(20, 4)
    entry.writeUInt16LE(20, 6)
    entry.writeUInt16LE(8, 10)
    entry.writeUInt16LE(0x5921, 14)
    entry.writeUInt32LE(crc, 16)
    entry.writeUInt32LE(packed.length, 20)
    entry.writeUInt32LE(data.length, 24)
    entry.writeUInt16LE(name.length, 28)
    entry.writeUInt32LE(offset, 42)
    central.push(entry, name)
    offset += local.length + name.length + packed.length
  }
  const centralBuf = Buffer.concat(central)
  const end = Buffer.alloc(22)
  end.writeUInt32LE(0x06054b50, 0)
  end.writeUInt16LE(files.length, 8)
  end.writeUInt16LE(files.length, 10)
  end.writeUInt32LE(centralBuf.length, 12)
  end.writeUInt32LE(offset, 16)
  return Buffer.concat([...parts, centralBuf, end])
}

function walk(dir) {
  return readdirSync(dir).flatMap((name) => {
    const p = join(dir, name)
    return statSync(p).isDirectory() ? walk(p) : [p]
  })
}

function crc32(buf) {
  const table = (crc32.table ??= Array.from({ length: 256 }, (_, n) => {
    let c = n
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1
    return c >>> 0
  }))
  let c = 0xffffffff
  for (const b of buf) c = table[(c ^ b) & 0xff] ^ (c >>> 8)
  return (c ^ 0xffffffff) >>> 0
}
