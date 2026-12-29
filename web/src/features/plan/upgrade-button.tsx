import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { Sparkles } from 'lucide-react'

import { Button } from '@/ui/button'

import { planQuery } from './queries'
import { daysLeftText, endsSoon, PLAN_LABEL } from './text'

/** In the top bar: "Upgrade" on Free, "Pro · 12 days left" on a paid plan. An admin's open account needs neither. */
export function UpgradeButton() {
  const plan = useQuery(planQuery).data
  if (!plan || plan.everything) return null
  const free = plan.plan === 'FREE'
  const ending = !!plan.endsAt && endsSoon(plan.endsAt)
  return (
    <Button asChild size="sm" variant={free ? 'primary' : 'secondary'} className="h-9">
      <Link to="/plans">
        {free ? (
          <>
            <Sparkles aria-hidden /> Upgrade
          </>
        ) : (
          <span>
            {PLAN_LABEL[plan.plan]}
            {plan.endsAt ? (
              <span className={ending ? 'text-amber' : 'text-muted max-sm:sr-only'}>
                {' '}
                · {daysLeftText(plan.endsAt)}
              </span>
            ) : null}
          </span>
        )}
      </Link>
    </Button>
  )
}
