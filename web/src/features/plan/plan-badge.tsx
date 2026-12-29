import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'

import { cn } from '@/lib/cn'

import { planQuery } from './queries'
import { PLAN_LABEL } from './text'

/** Beside the logo on a paid plan: "Pro" in the text colour (navy, ivory on dark), "Pro+" in gold. Nothing on Free or an admin's open account. */
export function PlanBadge() {
  const plan = useQuery(planQuery).data
  if (!plan || plan.everything || plan.plan === 'FREE') return null
  const label = PLAN_LABEL[plan.plan]
  return (
    <Link
      to="/plans"
      aria-label={`Your plan: ${label}`}
      className={cn(
        'inline-flex h-6 shrink-0 items-center rounded-md px-2 text-xs leading-none font-bold tracking-[0.01em]',
        // the gold is light in both themes, so its text stays navy in both
        plan.plan === 'PRO_PLUS' ? 'bg-gold text-gold-ink' : 'bg-fg text-ink',
      )}
    >
      {label}
    </Link>
  )
}
