import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'

import { cn } from '@/lib/cn'

/** What to show when a list is empty: what will appear here and how to get there. */
export function EmptyState({
  icon: Icon,
  title,
  description,
  action,
  className,
}: {
  icon: LucideIcon
  title: ReactNode
  description?: ReactNode
  action?: ReactNode
  className?: string
}) {
  return (
    <div className={cn('flex flex-col items-center gap-3 px-6 py-14 text-center', className)}>
      <div className="grid size-12 place-items-center rounded-2xl border border-line bg-raised text-muted">
        <Icon className="size-5" aria-hidden />
      </div>
      <div className="flex max-w-sm flex-col gap-1">
        <p className="font-display text-lg font-semibold">{title}</p>
        {description ? <p className="text-sm text-muted">{description}</p> : null}
      </div>
      {action}
    </div>
  )
}

/** An error in place of content, with a retry. */
export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div role="alert" className="flex flex-col items-center gap-3 px-6 py-12 text-center">
      <p className="font-display text-lg font-semibold">This didn't load</p>
      <p className="max-w-md text-sm text-muted">{message}</p>
      {onRetry ? (
        <button onClick={onRetry} className="text-sm font-medium text-accent hover:underline">
          Try again
        </button>
      ) : null}
    </div>
  )
}
