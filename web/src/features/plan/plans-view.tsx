import { Check, Minus } from 'lucide-react'
import { Fragment } from 'react'

import { BOT_LIVE, formatInr, PLANS, pricePeriod } from '@/features/auth/plans'
import { BuyButton } from '@/features/payment/buy-button'
import { cn } from '@/lib/cn'
import { formatDate } from '@/lib/format'
import { Panel, PanelHeader } from '@/ui/panel'
import { Pill } from '@/ui/pill'

import { type FeatureName, type MyPlan, NO_LIMIT, type PlanFeature } from './queries'
import { daysLeftText, nextPlanText, PLAN_LABEL } from './text'

type Kind = 'month' | 'held' | 'switch'
interface Row {
  feature: FeatureName
  label: string
  kind: Kind
}

/** What the plans differ in. The numbers come from the server (`limits`), so the table can't promise another one. */
const GROUPS: { title: string; rows: Row[] }[] = [
  {
    title: 'Jobs',
    rows: [
      { feature: 'JOB_VIEWS', label: 'Jobs you can open in Find jobs', kind: 'month' },
      { feature: 'MATCH_VIEWS', label: 'Matches you can open', kind: 'month' },
      { feature: 'AI_REVIEWS', label: 'AI reviews of a job against your resume', kind: 'month' },
      { feature: 'JOB_REVIEW', label: 'Ask the AI to read any job', kind: 'switch' },
      { feature: 'JOB_CHECKS', label: 'Check a job you found yourself', kind: 'month' },
      { feature: 'FOLLOWS', label: 'Companies you can follow', kind: 'held' },
      { feature: 'ADD_COMPANY', label: 'Add a company to the list', kind: 'switch' },
      { feature: 'SKIPPED_JOBS', label: 'See skipped jobs and why', kind: 'switch' },
      { feature: 'ALERT_DETAILS', label: 'Alerts that name the job', kind: 'switch' },
      { feature: 'SEARCHES', label: 'Search profiles', kind: 'held' },
    ],
  },
  {
    title: 'Applying',
    rows: [
      { feature: 'TAILORING', label: 'Resumes tailored to a job', kind: 'month' },
      { feature: 'REFERRALS', label: 'Referrals: people to ask, with a message', kind: 'month' },
      { feature: 'MESSAGES', label: 'Cover letters and answers', kind: 'month' },
      { feature: 'EXTENSION', label: 'Browser extension that fills forms (on a computer)', kind: 'switch' },
    ],
  },
  {
    title: 'Resumes',
    rows: [
      { feature: 'RESUMES', label: 'Resumes you can upload', kind: 'held' },
      { feature: 'WRITTEN_RESUMES', label: 'Resumes you can write here', kind: 'held' },
      { feature: 'REWORDING', label: 'AI rewording', kind: 'month' },
      { feature: 'JOB_COMPARE', label: 'Compare your resume with a job, side by side', kind: 'switch' },
      { feature: 'TEX_FILE', label: 'Overleaf (.tex) file', kind: 'switch' },
    ],
  },
]
const ROWS = GROUPS.flatMap((g) => g.rows)

const ORDER = ['FREE', 'PRO', 'PRO_PLUS'] as const

/** The plan the user is on and what they have used of it. */
export function MyPlanPanel({ plan }: { plan: MyPlan }) {
  const counted = ROWS.filter((r) => r.kind === 'month').flatMap((r) => {
    const f = plan.features.find((x) => x.feature === r.feature)
    return f && f.limit !== 0 ? [{ ...r, f }] : []
  })
  return (
    <Panel className="pb-5">
      <PanelHeader
        title={plan.everything ? 'Your admin account' : `You are on ${PLAN_LABEL[plan.plan]}`}
        description={
          <>
            {plan.everything ? 'Everything is open. ' : ''}
            {plan.endsAt ? `Your plan ends on ${formatDate(plan.endsAt)} (${daysLeftText(plan.endsAt)}). ` : ''}
            {/* a plan that ends before its next refill never gets it */}
            {!plan.endsAt || plan.refillsAt < plan.endsAt
              ? `Your monthly counts start again on ${formatDate(plan.refillsAt)}.`
              : ''}
          </>
        }
      />
      <ul className="grid gap-x-8 gap-y-4 px-5 pt-5 sm:grid-cols-2">
        {counted.map(({ feature, label, f }) => (
          <li key={feature} className="flex flex-col gap-1.5 text-[13px]">
            <span className="flex items-baseline justify-between gap-3">
              <span className="text-muted">{label}</span>
              <span className="shrink-0 font-medium tabular-nums">
                {f.limit === NO_LIMIT
                  ? 'No limit'
                  : `${f.used} of ${f.limit} used${f.extra ? `, ${f.extra} extra left` : ''}`}
              </span>
            </span>
            {f.limit === NO_LIMIT ? null : (
              <span aria-hidden className="h-1.5 overflow-hidden rounded-full bg-line">
                <span
                  className={cn('block h-full rounded-full', f.left === 0 ? 'bg-amber' : 'bg-accent')}
                  style={{ width: `${Math.min(100, (f.used / f.limit) * 100)}%` }}
                />
              </span>
            )}
          </li>
        ))}
      </ul>
    </Panel>
  )
}

/** The three plans with their prices, and what buying each would do for this user. */
export function PlanCards({ plan }: { plan: MyPlan }) {
  return (
    <ul className="grid gap-4 lg:grid-cols-3">
      {PLANS.map((p) => {
        const mine = !plan.everything && PLAN_LABEL[plan.plan] === p.name
        return (
          <li key={p.name}>
            <Panel className={cn('flex h-full flex-col gap-4 p-5', mine && 'border-accent')}>
              <div className="flex items-center justify-between gap-2">
                <h3 className="text-[17px] font-semibold">{p.name}</h3>
                {mine ? <Pill tone="accent">Your plan</Pill> : p.popular ? <Pill>Most popular</Pill> : null}
              </div>
              <p className="flex flex-wrap items-baseline gap-1.5">
                <b className="font-display text-[32px] leading-none font-bold tabular-nums">{formatInr(p.priceInr)}</b>
                <span className="text-[13px] text-muted">{pricePeriod(p)}</span>
              </p>
              <ul className="flex flex-1 flex-col gap-2 border-t border-line pt-4 text-sm">
                {p.features.map((f) => (
                  <li key={f.text} className="flex gap-2">
                    <Check className="mt-0.5 size-4 shrink-0 text-good" aria-hidden />
                    <span>
                      {f.text}
                      {f.soon ? <span className="text-amber"> (coming soon)</span> : null}
                    </span>
                  </li>
                ))}
              </ul>
              {p.priceInr > 0 ? <BuyButton product={p.name === 'Pro' ? 'PRO' : 'PRO_PLUS'} /> : null}
            </Panel>
          </li>
        )
      })}
    </ul>
  )
}

export function CreditPack() {
  return (
    <Panel className="flex flex-wrap items-center justify-between gap-4 p-5">
      <div className="flex min-w-0 flex-col gap-1">
        <h3 className="text-[15px] font-semibold">Need a few more? Credit pack, ₹99</h3>
        <p className="text-[13px] text-muted">10 tailored resumes and 5 referral requests, added to Pro or Pro+.</p>
      </div>
      <BuyButton product="PACK" />
    </Panel>
  )
}

function Cell({ kind, limit }: { kind: Kind; limit: number }) {
  if (limit === 0)
    return (
      <>
        <Minus className="mx-auto size-4 text-faint" aria-hidden />
        <span className="sr-only">Not included</span>
      </>
    )
  if (kind === 'switch') return <Yes />
  if (limit === NO_LIMIT) return <>No limit</>
  return kind === 'month' ? <>{limit} a month</> : <>{limit}</>
}

function Yes() {
  return (
    <>
      <Check className="mx-auto size-4 text-good" aria-hidden />
      <span className="sr-only">Included</span>
    </>
  )
}

/** Every difference between the plans; `wanted` is the feature the user came from, marked. */
export function CompareTable({ plan, wanted }: { plan: MyPlan; wanted?: FeatureName }) {
  const mine = plan.everything ? -1 : ORDER.indexOf(plan.plan as (typeof ORDER)[number])
  const cell = (i: number) => cn('px-1.5 py-2.5 text-center tabular-nums sm:px-3', i === mine && 'bg-accent-soft')

  return (
    <Panel className="overflow-hidden">
      <table className="w-full table-fixed text-[12.5px] sm:text-[13.5px]">
        <caption className="sr-only">What each plan includes</caption>
        <thead>
          <tr className="border-b border-line">
            <th scope="col" className="w-[40%] px-3 py-3 text-left font-medium text-muted sm:px-5">
              Feature
            </th>
            {ORDER.map((p, i) => (
              <th key={p} scope="col" className={cn(cell(i), 'font-semibold')}>
                {PLAN_LABEL[p]}
                {i === mine ? <span className="sr-only"> (your plan)</span> : null}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {GROUPS.map((g) => (
            <Fragment key={g.title}>
              <tr className="border-b border-line bg-raised/60">
                <th scope="colgroup" colSpan={4} className="px-3 py-2 text-left font-semibold sm:px-5">
                  {g.title}
                </th>
              </tr>
              {g.rows.map((r) => {
                const f = plan.features.find((x) => x.feature === r.feature)
                const on = r.feature === wanted
                return f ? (
                  <tr
                    key={r.feature}
                    className={cn(
                      'border-b border-line last:border-0',
                      on && 'outline-2 -outline-offset-2 outline-accent',
                    )}
                  >
                    <th scope="row" className="px-3 py-2.5 text-left font-normal sm:px-5">
                      {r.label}
                    </th>
                    {ORDER.map((p, i) => (
                      <td key={p} className={cell(i)}>
                        <Cell kind={r.kind} limit={f.limits[i] ?? 0} />
                      </td>
                    ))}
                  </tr>
                ) : null
              })}
            </Fragment>
          ))}
        </tbody>
      </table>
    </Panel>
  )
}

/** Why the user is here: the locked feature they came from, and the plan that has it. */
export function CameFor({ feature: f }: { feature: PlanFeature }) {
  const text = nextPlanText(f)
  const label = ROWS.find((r) => r.feature === f.feature)?.label
  if (!text || !label) return null
  return (
    <p className="rounded-xl border border-accent/35 bg-accent-soft px-4 py-3 text-sm">
      <b className="font-semibold">{label}:</b> {text}
    </p>
  )
}

export function GoodToKnow({ plan }: { plan: MyPlan }) {
  const lines = [
    'A paid plan lasts 30 days and never renews automatically. On paid plans, “a month” means those 30 days.',
    'Renewing early adds the days to the end. Moving from Pro to Pro+ costs only the difference for the days left.',
    'Purchases are final, no refunds. Unused credits from a pack end with your plan.',
    'When a plan ends, nothing you made is deleted. Jobs you haven’t opened are locked again, and you can’t add more than Free allows.',
    `One tailored resume covers one job and ${plan.tailorTries} tries. One letter covers one job and ${plan.messageTries} tries.`,
    'One referral request covers one job: 2 to 4 people and what to send them. If we find fewer than 2, it’s free.',
    'Every plan has the ATS check and PDF downloads without a watermark.',
    ...(BOT_LIVE ? [] : ['The auto-apply bot isn’t part of any plan yet.']),
  ]
  return (
    <ul className="flex list-disc flex-col gap-1.5 pl-5 text-[13px] text-muted">
      {lines.map((l) => (
        <li key={l}>{l}</li>
      ))}
    </ul>
  )
}
