import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { Lock } from 'lucide-react'
import type { ReactNode } from 'react'

import { cn } from '@/lib/cn'
import { formatDate } from '@/lib/format'
import { Button } from '@/ui/button'

import { type FeatureName, isLimited, isLocked, isUsedUp, planQuery, useFeature } from './queries'
import { nextPlanText } from './text'

/** Says what the next plan gives, with the way to the Plans page (which says that nothing is on sale yet). */
export function NextPlan({ feature }: { feature: FeatureName }) {
  const f = useFeature(feature)
  const text = f ? nextPlanText(f) : ''
  return text ? (
    <>
      {text}{' '}
      <Link to="/plans" search={{ for: feature }} className="font-medium text-accent underline underline-offset-4">
        See plans
      </Link>
    </>
  ) : null
}

/** A feature the plan doesn't have: what it does, and which plan has it. */
export function LockedNote({
  feature,
  children,
  className,
}: {
  feature: FeatureName
  children: ReactNode
  className?: string
}) {
  return (
    <div className={cn('flex items-start gap-3 rounded-xl border border-line bg-raised/50 px-4 py-3.5', className)}>
      <Lock className="mt-0.5 size-4 shrink-0 text-muted" aria-hidden />
      <div className="flex min-w-0 flex-col gap-0.5 text-[13px]">
        <p className="font-medium text-fg">{children}</p>
        <p className="text-muted">
          <NextPlan feature={feature} />
        </p>
      </div>
    </div>
  )
}

/** "38 of 50 jobs left to open. They refill on 1 Jan." Nothing on a plan without this limit. */
export function LeftToOpen({ feature, noun }: { feature: 'JOB_VIEWS' | 'MATCH_VIEWS'; noun: string }) {
  const plan = useQuery(planQuery)
  const f = useFeature(feature)
  if (!f || !plan.data || !isLimited(f)) return null
  return (
    <p className="text-[13px] text-muted">
      <span className="font-medium text-fg tabular-nums">
        {f.left} of {f.limit}
      </span>{' '}
      {noun} left to open. They refill on {formatDate(plan.data.refillsAt)}.{f.left === 0 ? ' ' : ''}
      {f.left === 0 ? <NextPlan feature={feature} /> : null}
    </p>
  )
}

/** Opens a locked job or match, saying what it costs. */
export function OpenButton({
  feature,
  what,
  onOpen,
  loading,
  size = 'sm',
}: {
  feature: 'JOB_VIEWS' | 'MATCH_VIEWS'
  /** for screen readers: which one */
  what: string
  onOpen: () => void
  loading: boolean
  size?: 'sm' | 'md'
}) {
  const f = useFeature(feature)
  const none = isUsedUp(f) || isLocked(f)
  return (
    <Button
      size={size}
      variant={size === 'md' ? 'primary' : 'secondary'}
      loading={loading}
      disabled={none}
      aria-label={none ? `${what}: none left to open` : `Open ${what}, uses 1 of ${f?.left ?? 'your'} left`}
      onClick={onOpen}
    >
      {loading ? null : <Lock />} {none ? 'None left' : size === 'md' ? 'Open it (uses 1)' : 'Open'}
    </Button>
  )
}
