import { cn } from '@/lib/cn'

/** The match score as a ring: accent above 70, amber 50–70, muted below. */
export function ScoreRing({
  score,
  size = 44,
  label = 'Match score',
  className,
}: {
  score: number
  size?: number
  label?: string
  className?: string
}) {
  const stroke = Math.max(3, Math.round(size / 11))
  const r = (size - stroke) / 2
  const c = 2 * Math.PI * r
  const v = Math.max(0, Math.min(100, score))
  const tone = v >= 70 ? 'var(--accent)' : v >= 50 ? 'var(--amber)' : 'var(--faint)'

  return (
    <div
      className={cn('relative inline-grid shrink-0 place-items-center', className)}
      style={{ width: size, height: size }}
    >
      <span className="sr-only">
        {label} {Math.round(v)} out of 100
      </span>
      <svg width={size} height={size} className="-rotate-90" aria-hidden>
        <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke="var(--raised)" strokeWidth={stroke} />
        <circle
          cx={size / 2}
          cy={size / 2}
          r={r}
          fill="none"
          stroke={tone}
          strokeWidth={stroke}
          strokeLinecap="round"
          strokeDasharray={c}
          strokeDashoffset={c * (1 - v / 100)}
          style={{ transition: 'stroke-dashoffset 600ms cubic-bezier(.2,.8,.2,1)' }}
        />
      </svg>
      <span aria-hidden className="absolute font-display font-bold tabular-nums" style={{ fontSize: size * 0.32 }}>
        {Math.round(v)}
      </span>
    </div>
  )
}
