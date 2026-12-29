import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { Sparkles } from 'lucide-react'

import { Button } from '@/ui/button'

import { planQuery } from './queries'
import { daysLeftText, endsSoon } from './text'

/** In the top bar: "Upgrade" on Free, "12 days left" on a paid plan (its name is beside the logo). */
export function UpgradeButton() {
  const plan = useQuery(planQuery).data
  if (!plan || plan.everything) return null
  const free = plan.plan === 'FREE'
  if (!free && !plan.endsAt) return null
  const ending = !!plan.endsAt && endsSoon(plan.endsAt)
  return (
    <Button asChild size="sm" variant={free ? 'primary' : 'secondary'} className="h-9">
      <Link to="/plans">
        {free ? (
          <>
            <Sparkles aria-hidden /> Upgrade
          </>
        ) : (
          <span className={ending ? 'text-amber' : 'text-muted'}>{plan.endsAt ? daysLeftText(plan.endsAt) : null}</span>
        )}
      </Link>
    </Button>
  )
}
