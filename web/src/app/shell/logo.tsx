import { cn } from '@/lib/cn'

/** The JobStride mark: a ring closing on a point (the match landing). */
export function Logo({ className, withName = true }: { className?: string; withName?: boolean }) {
  return (
    <span className={cn('inline-flex items-center gap-2.5', className)}>
      <svg viewBox="0 0 32 32" className="size-7 shrink-0" aria-hidden>
        <rect width="32" height="32" rx="9" fill="var(--raised)" />
        <circle cx="16" cy="16" r="8.5" fill="none" stroke="var(--line-strong)" strokeWidth="3" />
        <path
          d="M16 7.5a8.5 8.5 0 0 1 8.1 11"
          fill="none"
          stroke="var(--accent)"
          strokeWidth="3"
          strokeLinecap="round"
        />
        <circle cx="16" cy="16" r="2.4" fill="var(--accent)" />
      </svg>
      {withName ? (
        <span className="font-display text-[17px] font-bold tracking-tight">
          Job<span className="text-accent">Stride</span>
        </span>
      ) : null}
    </span>
  )
}
