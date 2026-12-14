import { cn } from '@/lib/cn'

/**
 * The JobStride mark: a navy J with a gold J and arrow stepping up behind it (the same geometry draws the extension
 * icon in extension/build.mjs). The J follows the text colour, so it turns ivory on the dark theme.
 */
export function LogoMark({ className }: { className?: string }) {
  return (
    <svg viewBox="15 9 76 76" className={cn('size-8 shrink-0', className)} aria-hidden>
      <path d="M48 17H85L78.5 29H48z" fill="var(--gold)" />
      <path d="M72.5 28V49A16.5 16.5 0 0 1 39.5 49" fill="none" stroke="var(--gold)" strokeWidth="12" />
      <path d="M34 30H71L64.5 42H34z" fill="var(--fg)" />
      <path d="M58.5 41V62A16.5 16.5 0 0 1 25.5 62" fill="none" stroke="var(--fg)" strokeWidth="12" />
    </svg>
  )
}

export function Logo({ className, withName = true }: { className?: string; withName?: boolean }) {
  return (
    <span className={cn('inline-flex items-center gap-2.5', className)}>
      <LogoMark />
      {withName ? <span className="font-sans text-[19px] font-bold tracking-[-0.025em] text-fg">JobStride</span> : null}
    </span>
  )
}
