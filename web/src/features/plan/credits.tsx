import { useQuery } from '@tanstack/react-query'

import { cn } from '@/lib/cn'
import { formatDate } from '@/lib/format'

import { NextPlan } from './locked'
import { type FeatureName, isLimited, planQuery, useFeature } from './queries'

const FEW = 2

/**
 * "8 of 11 left · refills on 28 Jan 2027", beside every button that spends a credit. Nothing on a plan without this
 * limit, or while the plan is loading.
 */
export function CreditsLeft({
  feature,
  label,
  className,
}: {
  feature: FeatureName
  /** what they are, where the button beside it doesn't say: "Tailoring" */
  label?: string
  className?: string
}) {
  const plan = useQuery(planQuery).data
  const f = useFeature(feature)
  if (!f || !plan || !isLimited(f)) return null
  // a plan that ends before its next refill never gets it
  const when =
    plan.endsAt && plan.endsAt <= plan.refillsAt
      ? `your plan ends on ${formatDate(plan.endsAt)}`
      : `refills on ${formatDate(plan.refillsAt)}`
  return (
    <p className={cn('text-[12.5px] text-muted', className)}>
      {label ? `${label}: ` : ''}
      <span className={cn('font-medium tabular-nums', f.left <= FEW ? 'text-amber' : 'text-fg')}>
        {f.extra ? `${f.left} left, ${f.extra} from your pack` : `${f.left} of ${f.limit} left`}
      </span>{' '}
      · {when}
      {f.left === 0 ? (
        <>
          . <NextPlan feature={feature} />
        </>
      ) : null}
    </p>
  )
}
