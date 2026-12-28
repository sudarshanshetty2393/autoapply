import { useEffect, useRef } from 'react'

import { BOT_LIVE } from './plans'

// The login backdrop: job postings drift in from company boards, most fall away at the fit check,
// matches light up bronze with their score and land as applications (as ready to apply while the bot is off). Canvas keeps it cheap; it pauses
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
  'Chargebee',
  'Slice',
  'Jupiter',
  'Sprinklr',
  'Hasura',
  'Juspay',
  'Setu',
  'Zeta',
]
const ROLES = ['Backend Engineer', 'SDE-1', 'Software Engineer', 'Platform Engineer', 'SDE-2', 'Full Stack Engineer']
const PLACES = ['Bengaluru', 'Remote · India', 'Hyderabad', 'Pune']

type Tone = {
  line: string
  strong: string
  fg: string
  muted: string
  faint: string
  /** bronze-bright: the matching moment (ring, stripe, glow, sparks) */
  gold: string
  /** bronze text: labels on light pills */
  amber: string
  good: string
  surface: string
  raised: string
  dark: boolean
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
  vy: number
  life: number
}

function readTone(): Tone {
  const root = document.documentElement
  const cs = getComputedStyle(root)
  const v = (n: string) => cs.getPropertyValue(n).trim()
  return {
    line: v('--line'),
    strong: v('--line-strong'),
    fg: v('--fg'),
    muted: v('--muted'),
    faint: v('--faint'),
    gold: v('--gold'),
    amber: v('--amber'),
    good: v('--good'),
    surface: v('--surface'),
    raised: v('--raised'),
    dark: root.dataset.theme === 'dark',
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

const MONO = '"Geist Mono Variable", ui-monospace, monospace'
const SANS = '"Geist Variable", system-ui, sans-serif'

export function PipelineScene({ className, focusX = 0.38 }: { className?: string; focusX?: number }) {
  const ref = useRef<HTMLCanvasElement>(null)

  useEffect(() => {
    const canvas = ref.current
    if (!canvas) return
    const ctx = canvas.getContext('2d')
    if (!ctx) return

    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    let tone = readTone()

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

    // stage positions as fractions of the width; the left part sits under the sign-in column
    const stage = () => {
      const start = w * focusX
      const span = w - start
      return { start, gate: start + span * 0.3, apply: start + span * 0.74 }
    }

    // the scene never draws below the first screen, so the stage labels stay in view on tall pages
    const resize = () => {
      const rect = canvas.getBoundingClientRect()
      const dpr = Math.min(window.devicePixelRatio || 1, 2)
      w = rect.width
      h = Math.min(rect.height, window.innerHeight)
      canvas.width = Math.round(rect.width * dpr)
      canvas.height = Math.round(rect.height * dpr)
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    }

    // cards travel in lanes below the top bar and counters; every card in a lane shares its speed, so they never overlap
    // (the short band on phones fits two lanes)
    const laneCount = () => Math.max(h < 480 ? 2 : 3, Math.floor((h - 230) / 72))
    const laneSpeed = (lane: number) => 30 + ((lane * 37) % 23)
    const laneY = (lane: number) => 140 + lane * Math.max(60, (h - 230) / laneCount())

    const spawn = (x?: number, laneHint?: number) => {
      const s = stage()
      const entry = s.start - 190
      let lane = laneHint
      if (lane === undefined) {
        // a lane whose last card has moved far enough in
        const free = Array.from({ length: laneCount() }, (_, l) => l).filter((l) =>
          cards.every((c) => c.lane !== l || c.x - entry > 240),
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
      ctx.fillStyle = tone.strong
      ctx.globalAlpha = 0.42
      for (let gx = s.start - 200; gx < w + 40; gx += 28) {
        for (let gy = 40; gy < h; gy += 28) {
          ctx.beginPath()
          ctx.arc(gx, gy, 0.9, 0, Math.PI * 2)
          ctx.fill()
        }
      }
      ctx.globalAlpha = 1
      // the fit check and applied rails
      for (const [x, color] of [
        [s.gate, tone.amber],
        [s.apply, tone.good],
      ] as const) {
        const grad = ctx.createLinearGradient(0, 70, 0, h - 64)
        grad.addColorStop(0, 'transparent')
        grad.addColorStop(0.5, color)
        grad.addColorStop(1, 'transparent')
        ctx.strokeStyle = grad
        ctx.lineWidth = 1
        ctx.setLineDash([3, 7])
        ctx.beginPath()
        ctx.moveTo(x, 126)
        ctx.lineTo(x, h - 58)
        ctx.stroke()
        ctx.setLineDash([])
      }
      ctx.restore()
    }

    // the stage names as small pills along the bottom, drawn over the cards
    const drawRailLabels = () => {
      const s = stage()
      const rails: [number, string, string][] = [
        [s.start + 4, 'New openings', tone.faint],
        [s.gate, 'Fit check', tone.amber],
        [s.apply, BOT_LIVE ? 'Applied' : 'Ready to apply', tone.good],
      ]
      ctx.font = `500 10.5px ${MONO}`
      for (const [x, label, color] of rails) {
        const text = label.toUpperCase()
        const tw = ctx.measureText(text).width
        // kept inside the right edge on narrow screens
        const px = Math.min(x + 4 + parallax.x * 0.4, w - tw - 26)
        roundRect(ctx, px, h - 52, tw + 18, 24, 12)
        ctx.fillStyle = tone.surface
        ctx.fill()
        ctx.strokeStyle = tone.line
        ctx.lineWidth = 1
        ctx.stroke()
        ctx.fillStyle = color
        ctx.fillText(text, px + 9, h - 36)
      }
    }

    const drawCard = (c: Card) => {
      const s = stage()
      const big = c.pass && c.x + 60 > s.gate
      const cw = big ? 196 : 152
      const ch = big ? 52 : 34
      const fadeIn = Math.min(1, Math.max(0, (c.x - (s.start - 170)) / 120))
      const fadeOut = c.x > w - 120 ? Math.max(0, (w - c.x) / 120) : 1
      ctx.globalAlpha = Math.max(0, Math.min(c.life, fadeIn, fadeOut))

      const x = c.x + parallax.x
      const y = c.y + parallax.y
      const ring = c.applied ? tone.good : tone.gold
      // a soft paper shadow (canvas can't read the --shadow token), lit up in the stage colour as a card passes a gate
      if (c.glow > 0) {
        ctx.shadowColor = ring
        ctx.shadowBlur = 26 * c.glow
        ctx.shadowOffsetY = 0
      } else {
        ctx.shadowColor = tone.dark ? 'rgba(0, 0, 0, 0.45)' : 'rgba(20, 27, 45, 0.1)'
        ctx.shadowBlur = 14
        ctx.shadowOffsetY = 6
      }
      roundRect(ctx, x, y, cw, ch, 10)
      ctx.fillStyle = tone.surface
      ctx.fill()
      ctx.shadowBlur = 0
      ctx.shadowOffsetY = 0
      ctx.lineWidth = 1
      ctx.strokeStyle = big ? ring : tone.line
      ctx.stroke()
      if (big) {
        // the stage stripe on the left edge
        ctx.fillStyle = ring
        roundRect(ctx, x, y + 10, 3, ch - 20, 1.5)
        ctx.fill()
      }

      ctx.fillStyle = tone.fg
      ctx.font = `600 12.5px ${SANS}`
      ctx.fillText(c.company, x + 13, y + 21)
      if (big) {
        ctx.fillStyle = tone.muted
        ctx.font = `400 10.5px ${SANS}`
        ctx.fillText(`${c.role} · ${c.place}`, x + 13, y + 38, cw - 66)
        // score ring
        const cx = x + cw - 25
        const cy = y + ch / 2
        ctx.lineWidth = 3
        ctx.strokeStyle = tone.raised
        ctx.beginPath()
        ctx.arc(cx, cy, 13.5, 0, Math.PI * 2)
        ctx.stroke()
        ctx.strokeStyle = ring
        ctx.lineCap = 'round'
        ctx.beginPath()
        ctx.arc(cx, cy, 13.5, -Math.PI / 2, -Math.PI / 2 + (Math.PI * 2 * c.score) / 100)
        ctx.stroke()
        ctx.lineCap = 'butt'
        ctx.fillStyle = tone.fg
        ctx.font = `700 10px ${MONO}`
        ctx.textAlign = 'center'
        ctx.fillText(String(c.score), cx, cy + 3.5)
        ctx.textAlign = 'left'
      } else {
        const nameWidth = ctx.measureText(c.company).width
        ctx.fillStyle = tone.faint
        ctx.font = `400 10px ${SANS}`
        ctx.fillText('new', x + 13 + nameWidth + 10, y + 21)
      }
      ctx.globalAlpha = 1
    }

    // scanned · matched · applied, in a rounded pill just below the top bar; each item measured with its own font
    const drawCounters = () => {
      const s = stage()
      const LABEL = `500 10.5px ${MONO}`
      const NUM = `700 12.5px ${MONO}`
      const parts = (
        [
          ['SCANNED', counts.scanned, tone.muted],
          ['MATCHED', counts.matched, tone.amber],
          [BOT_LIVE ? 'APPLIED' : 'READY', counts.applied, tone.good],
        ] as const
      ).map(([label, n, color]) => {
        ctx.font = LABEL
        const lw = ctx.measureText(label).width
        ctx.font = NUM
        const nw = ctx.measureText(String(n)).width
        return { label, n, color, lw, nw }
      })
      const GAP = 8
      const SEP = 22
      const PAD = 14
      const total = parts.reduce((t, p) => t + p.lw + GAP + p.nw, 0) + SEP * (parts.length - 1) + PAD * 2
      const x0 = s.start + 4
      roundRect(ctx, x0, 84, total, 30, 15)
      ctx.fillStyle = tone.surface
      ctx.globalAlpha = 0.9
      ctx.fill()
      ctx.globalAlpha = 1
      ctx.strokeStyle = tone.line
      ctx.lineWidth = 1
      ctx.stroke()
      let x = x0 + PAD
      parts.forEach((p, i) => {
        ctx.fillStyle = tone.muted
        ctx.font = LABEL
        ctx.fillText(p.label, x, 103)
        ctx.fillStyle = p.color
        ctx.font = NUM
        ctx.fillText(String(p.n), x + p.lw + GAP, 103.5)
        x += p.lw + GAP + p.nw + SEP
        if (i < parts.length - 1) {
          ctx.fillStyle = tone.line
          ctx.fillRect(x - SEP / 2, 92, 1, 14)
        }
      })
    }

    const draw = () => {
      ctx.clearRect(0, 0, w, canvas.height)
      drawBackdrop()
      for (const p of sparks) {
        ctx.globalAlpha = p.life
        ctx.fillStyle = tone.gold
        ctx.beginPath()
        ctx.arc(p.x + parallax.x, p.y + parallax.y, 1.4, 0, Math.PI * 2)
        ctx.fill()
      }
      ctx.globalAlpha = 1
      cards.forEach(drawCard)
      drawRailLabels()
      drawCounters()
    }

    const frame = (now: number) => {
      const dt = Math.min(0.05, (now - last) / 1000)
      last = now
      raf = requestAnimationFrame(frame)
      if (w === 0) return // hidden at this screen size (the other scene is showing)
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
          for (let i = 0; i < 7; i++) {
            sparks.push({
              x: s.gate,
              y: c.y + 26,
              vx: 20 + Math.random() * 60,
              vy: (Math.random() - 0.5) * 20,
              life: 1,
            })
          }
        }
        if (c.pass && !c.applied && c.x + 120 > s.apply) {
          c.applied = true
          c.glow = 1
          counts.applied++
        }
        c.glow = Math.max(0, c.glow - dt * 1.3)
      }
      cards = cards.filter((c) => c.life > 0 && c.x < w + 40)

      for (const p of sparks) {
        p.x += p.vx * dt
        p.y += p.vy * dt
        p.life -= dt * 1.5
      }
      sparks = sparks.filter((p) => p.life > 0)

      draw()
    }

    // start mid-flow so the first frame already shows the whole pipeline
    const seed = () => {
      const s = stage()
      cards = []
      sparks = []
      for (let lane = 0; lane < laneCount(); lane++) {
        for (let x = s.start - 150 + ((lane * 97) % 160); x < w - 80; x += 270 + Math.random() * 160) spawn(x, lane)
      }
      // cards already past the gates start out matched or applied
      for (const c of cards) {
        if (!c.pass && c.x + 110 > s.gate) c.life = 0
        c.matched = c.pass && c.x + 60 > s.gate
        c.applied = c.pass && c.x + 120 > s.apply
      }
      counts.scanned = 1284
      counts.matched = 91 + cards.filter((c) => c.matched).length
      counts.applied = 12 + cards.filter((c) => c.applied).length
    }

    // phones resize as the address bar slides; only a new width starts the flow again
    const restart = () => {
      const before = w
      resize()
      if (w !== before || !cards.length) seed()
      if (reduce) draw()
    }

    const themeObserver = new MutationObserver(() => {
      tone = readTone()
      if (reduce) draw()
    })
    themeObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] })

    restart()
    pointer = { x: w / 2, y: h / 2 }
    window.addEventListener('resize', restart)

    if (reduce) {
      // one still frame
      return () => {
        window.removeEventListener('resize', restart)
        themeObserver.disconnect()
      }
    }

    const onMove = (e: PointerEvent) => (pointer = { x: e.clientX, y: e.clientY })
    const onVisibility = () => {
      cancelAnimationFrame(raf)
      if (!document.hidden) {
        last = performance.now()
        raf = requestAnimationFrame(frame)
      }
    }
    window.addEventListener('pointermove', onMove)
    document.addEventListener('visibilitychange', onVisibility)
    raf = requestAnimationFrame(frame)

    return () => {
      cancelAnimationFrame(raf)
      window.removeEventListener('resize', restart)
      window.removeEventListener('pointermove', onMove)
      document.removeEventListener('visibilitychange', onVisibility)
      themeObserver.disconnect()
    }
  }, [focusX])

  return <canvas ref={ref} aria-hidden className={className} />
}
