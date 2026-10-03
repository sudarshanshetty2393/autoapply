import { cva, type VariantProps } from 'class-variance-authority'
import type { HTMLAttributes } from 'react'

import { cn } from '@/lib/cn'

const pill = cva(
  'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium whitespace-nowrap',
  {
    variants: {
      tone: {
        neutral: 'border-line bg-raised text-muted',
        accent: 'border-accent/35 bg-accent-soft text-accent',
        amber: 'border-amber/35 bg-amber-soft text-amber',
        good: 'border-good/35 bg-good-soft text-good',
        bad: 'border-bad/35 bg-bad-soft text-bad',
      },
    },
    defaultVariants: { tone: 'neutral' },
  },
)

export interface PillProps extends HTMLAttributes<HTMLSpanElement>, VariantProps<typeof pill> {
  dot?: boolean
  live?: boolean
}

/** A status pill. `dot` adds a coloured dot; `live` makes it pulse (something is running). */
export function Pill({ className, tone, dot, live, children, ...props }: PillProps) {
  return (
    <span className={cn(pill({ tone }), className)} {...props}>
      {dot || live ? (
        <span aria-hidden className={cn('size-1.5 rounded-full bg-current', live && 'animate-pulse-dot')} />
      ) : null}
      {children}
    </span>
  )
}
