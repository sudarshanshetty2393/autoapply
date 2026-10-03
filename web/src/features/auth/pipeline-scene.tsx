import { useEffect, useRef } from 'react'

// The login backdrop: job postings drift in from company boards, most fall away at the filters,
// matches light up with their score and land as applications. Canvas keeps it cheap; it pauses
// when the tab is hidden and draws one still frame when the user prefers reduced motion.

const COMPANIES = [
  'Razorpay',
  'Swiggy',
  'Zepto',
  'Atlassian',
  'Okta',
  'Meesho',
  'CRED',
  'Groww',
  'PhonePe',
  'Postman',
  'Freshworks',
  'Zomato',
  'BrowserStack',
  'Druva',
  'Rippling',
  'Databricks',
  'Affirm',
  'Monzo',
  'Mindtickle',
  'Zeta',
  'Chargebee',
  'Unacademy',
  'Slice',
  'Jupiter',
  'Sprinklr',
  'Hasura',
  'Juspay',
  'Setu',
]
const ROLES = ['Backend Engineer', 'SDE-1', 'Software Engineer', 'Platform Engineer', 'SDE-2', 'Full Stack Engineer']
const PLACES = ['Bengaluru', 'Remote · India', 'Hyderabad', 'Pune']

type Tone = {
  line: string
  fg: string
  muted: string
  faint: string
  accent: string
  good: string
  surface: string
  raised: string
}

interface Card {
  lane: number
  x: number
  y: number
  speed: number
  company: string
  role: string
  place: string
  pass: boolean
  score: number
  life: number
  matched: boolean
  applied: boolean
  glow: number
}

interface Spark {
  x: number
  y: number
  vx: number
  life: number
}

function readTone(): Tone {
  const cs = getComputedStyle(document.documentElement)
  const v = (n: string) => cs.getPropertyValue(n).trim()
  return {
    line: v('--line'),
    fg: v('--fg'),
    muted: v('--muted'),
    faint: v('--faint'),
    accent: v('--accent'),
    good: v('--good'),
    surface: v('--surface'),
    raised: v('--raised'),
  }
}

const pick = <T,>(list: T[]) => list[Math.floor(Math.random() * list.length)]!

function roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.arcTo(x + w, y, x + w, y + h, r)
  ctx.arcTo(x + w, y + h, x, y + h, r)
  ctx.arcTo(x, y + h, x, y, r)
  ctx.arcTo(x, y, x + w, y, r)
  ctx.closePath()
}

export function PipelineScene({ className, focusX = 0.38 }: { className?: string; focusX?: number }) {
  const ref = useRef<HTMLCanvasElement>(null)

  useEffect(() => {
    const canvas = ref.current
    if (!canvas) return
    const ctx = canvas.getContext('2d')
    if (!ctx) return

    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    let tone = readTone()
    const themeObserver = new MutationObserver(() => (tone = readTone()))
    themeObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] })

    let w = 0
    let h = 0
    let cards: Card[] = []
    let sparks: Spark[] = []
    const counts = { scanned: 0, matched: 0, applied: 0 }
    let pointer = { x: 0, y: 0 }
    let parallax = { x: 0, y: 0 }
    let last = performance.now()
    let spawnClock = 0
    let raf = 0

    // stage positions as fractions of the width; the left part sits under the sign-in card
    const stage = () => {
      const start = w * focusX
      const span = w - start
      return { start, gate: start + span * 0.3, apply: start + span * 0.74 }
    }

    const resize = () => {
      const rect = canvas.getBoundingClientRect()
      const dpr = Math.min(window.devicePixelRatio || 1, 2)
      w = rect.width
      h = rect.height
      canvas.width = Math.round(w * dpr)
      canvas.height = Math.round(h * dpr)
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    }

    // cards travel in lanes; every card in a lane shares its speed, so they never overlap
    const laneCount = () => Math.max(3, Math.floor((h - 150) / 58))
    const laneSpeed = (lane: number) => 30 + ((lane * 37) % 23)
    const laneY = (lane: number) => 84 + lane * ((h - 160) / laneCount())

    const spawn = (x?: number, laneHint?: number) => {
      const s = stage()
      const entry = s.start - 190
      let lane = laneHint
      if (lane === undefined) {
        // a lane whose last card has moved far enough in
        const free = Array.from({ length: laneCount() }, (_, l) => l).filter((l) =>
          cards.every((c) => c.lane !== l || c.x - entry > 230),
        )
        if (!free.length) return
        lane = pick(free)
      }
      cards.push({
        lane,
        x: x ?? entry,
        y: laneY(lane),
        speed: laneSpeed(lane),
        company: pick(COMPANIES),
        role: pick(ROLES),
        place: pick(PLACES),
        pass: Math.random() < 0.36,
        score: 62 + Math.floor(Math.random() * 34),
        life: 1,
        matched: false,
        applied: false,
        glow: 0,
      })
      counts.scanned++
    }

    const drawBackdrop = () => {
      const s = stage()
      ctx.save()
      ctx.translate(parallax.x * 0.4, parallax.y * 0.4)
      // dot grid
      ctx.fillStyle = tone.line
      for (let gx = s.start - 200; gx < w + 40; gx += 28) {
        for (let gy = 40; gy < h; gy += 28) {
          ctx.globalAlpha = 0.5
          ctx.fillRect(gx, gy, 1.2, 1.2)
        }
      }
      ctx.globalAlpha = 1
      // stage rails
      const rails: [number, string, string][] = [
        [s.gate, 'Filters', tone.faint],
        [s.apply, 'Applied · dry run', tone.good],
      ]
      for (const [x, label, color] of rails) {
        const grad = ctx.createLinearGradient(0, 60, 0, h - 60)
        grad.addColorStop(0, 'transparent')
        grad.addColorStop(0.5, color)
        grad.addColorStop(1, 'transparent')
        ctx.strokeStyle = grad
        ctx.lineWidth = 1
        ctx.setLineDash([3, 7])
        ctx.beginPath()
        ctx.moveTo(x, 60)
        ctx.lineTo(x, h - 60)
        ctx.stroke()
        ctx.setLineDash([])
        ctx.fillStyle = color
        ctx.font = '500 10.5px "Geist Mono Variable", ui-monospace, monospace'
        ctx.fillText(label.toUpperCase(), x + 8, h - 52)
      }
      ctx.restore()
    }

    const drawCard = (c: Card) => {
      const s = stage()
      const big = c.pass && c.x + 60 > s.gate
      const cw = big ? 186 : 150
      const ch = big ? 50 : 34
      const fadeIn = Math.min(1, Math.max(0, (c.x - (s.start - 170)) / 120))
      const fadeOut = c.x > w - 120 ? Math.max(0, (w - c.x) / 120) : 1
      ctx.globalAlpha = Math.max(0, Math.min(c.life, fadeIn, fadeOut))

      const x = c.x + parallax.x
      const y = c.y + parallax.y
      if (c.glow > 0) {
        ctx.shadowColor = c.applied ? tone.good : tone.accent
        ctx.shadowBlur = 24 * c.glow
      }
      roundRect(ctx, x, y, cw, ch, 9)
      ctx.fillStyle = tone.surface
      ctx.fill()
      ctx.shadowBlur = 0
      ctx.lineWidth = 1
      ctx.strokeStyle = c.applied ? tone.good : big ? tone.accent : tone.line
      ctx.stroke()

      ctx.fillStyle = tone.fg
      ctx.font = '600 12px "Geist Variable", system-ui, sans-serif'
      ctx.fillText(c.company, x + 11, y + (big ? 20 : 21))
      if (big) {
        ctx.fillStyle = tone.muted
        ctx.font = '400 10.5px "Geist Variable", system-ui, sans-serif'
        ctx.fillText(`${c.role} · ${c.place}`, x + 11, y + 37, cw - 60)
        // score ring
        const cx = x + cw - 24
        const cy = y + ch / 2
        ctx.lineWidth = 3
        ctx.strokeStyle = tone.raised
        ctx.beginPath()
        ctx.arc(cx, cy, 13, 0, Math.PI * 2)
        ctx.stroke()
        ctx.strokeStyle = c.applied ? tone.good : tone.accent
        ctx.lineCap = 'round'
        ctx.beginPath()
        ctx.arc(cx, cy, 13, -Math.PI / 2, -Math.PI / 2 + (Math.PI * 2 * c.score) / 100)
        ctx.stroke()
        ctx.lineCap = 'butt'
        ctx.fillStyle = tone.fg
        ctx.font = '700 10px "Geist Mono Variable", ui-monospace, monospace'
        ctx.textAlign = 'center'
        ctx.fillText(String(c.score), cx, cy + 3.5)
        ctx.textAlign = 'left'
      } else {
        const nameWidth = ctx.measureText(c.company).width
        ctx.fillStyle = tone.faint
        ctx.font = '400 10px "Geist Variable", system-ui, sans-serif'
        ctx.fillText('new', x + 11 + nameWidth + 10, y + 21)
      }
      ctx.globalAlpha = 1
    }

    const drawCounters = () => {
      ctx.font = '500 10.5px "Geist Mono Variable", ui-monospace, monospace'
      const s = stage()
      const items: [string, number, string][] = [
        ['SCANNED', counts.scanned, tone.muted],
        ['MATCHED', counts.matched, tone.accent],
        ['APPLIED', counts.applied, tone.good],
      ]
      let x = s.start + 4
      for (const [label, n, color] of items) {
        ctx.fillStyle = tone.muted
        ctx.fillText(label, x, 44)
        ctx.fillStyle = color
        ctx.font = '700 13px "Geist Mono Variable", ui-monospace, monospace'
        ctx.fillText(String(n), x + ctx.measureText(label).width + 26, 44)
        ctx.font = '500 10.5px "Geist Mono Variable", ui-monospace, monospace'
        x += 128
      }
    }

    const frame = (now: number) => {
      const dt = Math.min(0.05, (now - last) / 1000)
      last = now
      const s = stage()

      parallax.x += ((pointer.x - w / 2) * -0.012 - parallax.x) * 0.06
      parallax.y += ((pointer.y - h / 2) * -0.012 - parallax.y) * 0.06

      spawnClock += dt
      if (spawnClock > 0.42) {
        spawnClock = 0
        spawn()
      }

      for (const c of cards) {
        c.x += c.speed * dt
        if (!c.pass && c.x + 110 > s.gate) c.life -= dt * 1.6
        if (c.pass && !c.matched && c.x + 60 > s.gate) {
          c.matched = true
          c.glow = 1
          counts.matched++
          for (let i = 0; i < 6; i++) sparks.push({ x: s.gate, y: c.y + 25, vx: 20 + Math.random() * 60, life: 1 })
        }
        if (c.pass && !c.applied && c.x + 120 > s.apply) {
          c.applied = true
          c.glow = 1
          counts.applied++
        }
        c.glow = Math.max(0, c.glow - dt * 1.4)
      }
      cards = cards.filter((c) => c.life > 0 && c.x < w + 40)

      for (const p of sparks) {
        p.x += p.vx * dt
        p.life -= dt * 1.5
      }
      sparks = sparks.filter((p) => p.life > 0)

      ctx.clearRect(0, 0, w, h)
      drawBackdrop()
      for (const p of sparks) {
        ctx.globalAlpha = p.life
        ctx.fillStyle = tone.accent
        ctx.fillRect(p.x + parallax.x, p.y + parallax.y, 2, 2)
      }
      ctx.globalAlpha = 1
      cards.forEach(drawCard)
      drawCounters()

      raf = requestAnimationFrame(frame)
    }

    const stillFrame = () => {
      resize()
      const s = stage()
      cards = []
      const slots: [number, boolean][] = [
        [s.start + 20, false],
        [s.start + 60, false],
        [s.gate + 30, true],
        [s.gate + 90, true],
        [s.apply + 20, true],
      ]
      slots.forEach(([x, pass], i) => {
        spawn(x, i % laneCount())
        const c = cards[cards.length - 1]!
        c.pass = pass
        c.matched = pass
        c.applied = x > s.apply
      })
      counts.scanned = 1284
      counts.matched = 91
      counts.applied = 12
      ctx.clearRect(0, 0, w, h)
      drawBackdrop()
      cards.forEach(drawCard)
      drawCounters()
    }

    resize()
    pointer = { x: w / 2, y: h / 2 }

    if (reduce) {
      stillFrame()
      const onResize = () => stillFrame()
      window.addEventListener('resize', onResize)
      return () => {
        window.removeEventListener('resize', onResize)
        themeObserver.disconnect()
      }
    }

    // start mid-flow so the first frame already shows the whole pipeline
    {
      const s = stage()
      for (let lane = 0; lane < laneCount(); lane++) {
        for (let x = s.start - 150 + ((lane * 97) % 160); x < w - 80; x += 260 + Math.random() * 160) spawn(x, lane)
      }
      // cards already past the gates start out matched or applied
      for (const c of cards) {
        if (!c.pass && c.x + 110 > s.gate) c.life = 0
        c.matched = c.pass && c.x + 60 > s.gate
        c.applied = c.pass && c.x + 120 > s.apply
      }
      counts.scanned = 0
      counts.matched = cards.filter((c) => c.matched).length
      counts.applied = cards.filter((c) => c.applied).length
    }

    const onMove = (e: PointerEvent) => (pointer = { x: e.clientX, y: e.clientY })
    const onVisibility = () => {
      cancelAnimationFrame(raf)
      if (!document.hidden) {
        last = performance.now()
        raf = requestAnimationFrame(frame)
      }
    }
    window.addEventListener('resize', resize)
    window.addEventListener('pointermove', onMove)
    document.addEventListener('visibilitychange', onVisibility)
    raf = requestAnimationFrame(frame)

    return () => {
      cancelAnimationFrame(raf)
      window.removeEventListener('resize', resize)
      window.removeEventListener('pointermove', onMove)
      document.removeEventListener('visibilitychange', onVisibility)
      themeObserver.disconnect()
    }
  }, [focusX])

  return <canvas ref={ref} aria-hidden className={className} />
}
