import { CheckCircle2, MessageCircleQuestion, Radar, Sparkles } from 'lucide-react'
import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { useEffect, useState } from 'react'

import { cn } from '@/lib/cn'

/** Behind the sign-in side: three slow glows and a dot grid that drifts upward. Decorative only. */
export function LoginAmbient({ className }: { className?: string }) {
  return (
    <div aria-hidden className={cn('pointer-events-none overflow-hidden', className)}>
      <div className="absolute -top-[20%] -left-[15%] size-[60vmax] animate-drift-a rounded-full bg-[radial-gradient(closest-side,color-mix(in_srgb,var(--accent)_16%,transparent),transparent)] blur-2xl" />
      <div className="absolute top-[35%] left-[10%] size-[45vmax] animate-drift-b rounded-full bg-[radial-gradient(closest-side,color-mix(in_srgb,var(--good)_10%,transparent),transparent)] blur-2xl" />
      <div className="absolute -bottom-[25%] -left-[5%] size-[50vmax] animate-drift-c rounded-full bg-[radial-gradient(closest-side,color-mix(in_srgb,var(--accent-strong)_9%,transparent),transparent)] blur-3xl" />
      <div className="absolute inset-0 animate-grid-pan bg-[radial-gradient(color-mix(in_srgb,var(--fg)_9%,transparent)_1px,transparent_1.5px)] [mask-image:radial-gradient(ellipse_70%_60%_at_30%_45%,black,transparent)] [background-size:24px_24px]" />
    </div>
  )
}

type Event = { kind: 'matched' | 'filled' | 'question' | 'review'; text: string; meta: string }

// made-up activity, the same kind of thing the pipeline on the right shows
const EVENTS: Event[] = [
  { kind: 'matched', text: 'Backend Engineer · Razorpay', meta: 'matched 87' },
  { kind: 'filled', text: 'SDE-2 · Zepto', meta: '14 fields filled · dry run' },
  { kind: 'question', text: '“Notice period in days?”', meta: 'answered once, reused' },
  { kind: 'matched', text: 'Platform Engineer · Setu', meta: 'matched 79' },
  { kind: 'review', text: 'Software Engineer · Cred', meta: 'waiting for your OK' },
  { kind: 'filled', text: 'Backend Engineer · Groww', meta: '11 fields filled · dry run' },
]

const ICON = {
  matched: { Icon: Radar, tone: 'text-accent bg-accent-soft' },
  filled: { Icon: CheckCircle2, tone: 'text-good bg-good-soft' },
  question: { Icon: MessageCircleQuestion, tone: 'text-amber bg-amber-soft' },
  review: { Icon: Sparkles, tone: 'text-accent bg-accent-soft' },
}

/** A one-line feed of what the bot is doing, changing every few seconds. */
export function ActivityTicker({ className }: { className?: string }) {
  const reduce = useReducedMotion()
  const [i, setI] = useState(0)

  useEffect(() => {
    if (reduce) return
    const t = setInterval(() => setI((n) => (n + 1) % EVENTS.length), 2800)
    return () => clearInterval(t)
  }, [reduce])

  const e = EVENTS[i]!
  const { Icon, tone } = ICON[e.kind]

  return (
    <div
      aria-hidden
      className={cn(
        'relative flex h-12 items-center gap-3 overflow-hidden rounded-xl border border-line bg-surface/60 px-3 backdrop-blur-sm',
        className,
      )}
    >
      <span className="flex items-center gap-1.5 pr-1 font-mono text-[10.5px] tracking-[0.14em] text-muted uppercase">
        <span className="size-1.5 animate-pulse-dot rounded-full bg-good text-good" />
        Live
      </span>
      <span className="h-5 w-px bg-line" />
      <div className="relative h-full min-w-0 flex-1">
        <AnimatePresence initial={false} mode="popLayout">
          <motion.div
            key={i}
            initial={{ y: 22, opacity: 0 }}
            animate={{ y: 0, opacity: 1 }}
            exit={{ y: -22, opacity: 0 }}
            transition={{ type: 'spring', stiffness: 260, damping: 26 }}
            className="absolute inset-0 flex items-center gap-2.5"
          >
            <span className={cn('grid size-6 shrink-0 place-items-center rounded-md', tone)}>
              <Icon className="size-3.5" />
            </span>
            <span className="truncate text-[13px] text-fg">{e.text}</span>
            <span className="ml-auto shrink-0 text-xs text-muted">{e.meta}</span>
          </motion.div>
        </AnimatePresence>
      </div>
    </div>
  )
}
