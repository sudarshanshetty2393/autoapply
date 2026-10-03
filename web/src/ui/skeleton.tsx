import type { HTMLAttributes } from 'react'

import { cn } from '@/lib/cn'

/** A loading placeholder shaped like the content that will replace it. */
export function Skeleton({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      aria-hidden
      className={cn(
        'animate-shimmer rounded-md bg-[linear-gradient(90deg,var(--raised)_0%,var(--overlay)_50%,var(--raised)_100%)] bg-[length:200%_100%]',
        className,
      )}
      {...props}
    />
  )
}
