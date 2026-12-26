import type { CSSProperties } from 'react'

import { cn } from '@/lib/cn'
import { hueOf, initials } from '@/lib/monogram'

/** A company's badge: its initials on a tint of its own hue. */
export function Monogram({ name, className }: { name: string; className?: string }) {
  return (
    <span
      aria-hidden
      style={{ '--m': `var(--mono-${hueOf(name)})` } as CSSProperties}
      className={cn(
        'grid size-9 shrink-0 place-items-center rounded-lg bg-[color-mix(in_srgb,var(--m)_14%,var(--surface))] font-display text-[13px] font-bold tracking-tight text-(--m)',
        className,
      )}
    >
      {initials(name)}
    </span>
  )
}
