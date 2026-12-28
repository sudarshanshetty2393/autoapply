import { formatInr, PLANS } from '@/features/auth/plans'
import { categoryLabel } from '@/features/search/options'

import { NO_LIMIT, type PlanFeature } from './queries'

export const PLAN_LABEL: Record<string, string> = { FREE: 'Free', PRO: 'Pro', PRO_PLUS: 'Pro+' }

/** "12 left", or nothing to say when there is no limit. */
export const leftText = (n: number) => (n === NO_LIMIT ? '' : `${n} left`)

/** "Reword (12 left)", "Reword", or "No rewordings left". */
export const withLeft = (label: string, n: number, none: string) =>
  n === 0 ? none : n === NO_LIMIT ? label : `${label} (${n} left)`

/** "12 days left", "Last day" */
export function daysLeftText(endsAt: string, now = Date.now()): string {
  const days = Math.ceil((new Date(endsAt).getTime() - now) / 86_400_000)
  return days <= 1 ? 'Last day' : `${days} days left`
}

/** What the next plan gives: "Pro (₹499 for 30 days) includes it." Empty when no plan has more. */
export function nextPlanText(f: PlanFeature): string {
  if (!f.nextPlan) return ''
  const name = PLAN_LABEL[f.nextPlan] ?? f.nextPlan
  const price = PLANS.find((p) => p.name === name)?.priceInr
  const plan = price ? `${name} (${formatInr(price)} for 30 days)` : name
  const counted = ['JOB_VIEWS', 'MATCH_VIEWS', 'TAILORING', 'MESSAGES', 'AI_REVIEWS', 'JOB_CHECKS', 'REWORDING']
  const held = ['RESUMES', 'WRITTEN_RESUMES', 'SEARCHES', 'FOLLOWS']
  if (f.nextLimit === NO_LIMIT) return `${plan} has no limit.`
  if (counted.includes(f.feature)) return `${plan} gives ${f.nextLimit} a month.`
  if (held.includes(f.feature)) return `${plan} has room for ${f.nextLimit}.`
  return `${plan} includes it.`
}

/** What a locked job is called: the kind of work in place of its title. */
export const lockedTitle = (kind: string) =>
  kind === 'SOFTWARE' ? 'Software job' : kind ? `${categoryLabel(kind)} job` : 'Job'
