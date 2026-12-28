import { Check, CircleDashed, X } from 'lucide-react'

import { cn } from '@/lib/cn'
import { Panel } from '@/ui/panel'

import type { CompareSkill, JobCompare } from './queries'

const STATUS = {
  SHOWN: { label: 'Shown in your work', icon: Check, tone: 'text-good' },
  LISTED: { label: 'Only listed', icon: CircleDashed, tone: 'text-amber' },
  MISSING: { label: 'Not found on your resume', icon: X, tone: 'text-bad' },
} as const

const NEEDS = [
  { key: 'MUST', title: 'Must have' },
  { key: 'NICE', title: 'Nice to have' },
  { key: 'MENTIONED', title: 'Skills the posting names' },
] as const

/** How many skills are shown, only listed and missing. */
export function CompareSummary({ skills }: { skills: CompareSkill[] }) {
  return (
    <ul className="grid gap-3 sm:grid-cols-3">
      {(['SHOWN', 'LISTED', 'MISSING'] as const).map((k) => {
        const s = STATUS[k]
        return (
          <li key={k}>
            <Panel className="flex items-center gap-3 px-5 py-4">
              <s.icon className={cn('size-5 shrink-0', s.tone)} aria-hidden />
              <span className="font-display text-2xl leading-none font-bold tabular-nums">
                {skills.filter((x) => x.status === k).length}
              </span>
              <span className="text-[13px] text-muted">{s.label}</span>
            </Panel>
          </li>
        )
      })}
    </ul>
  )
}

/** The skills, the posting's words on the left and the resume's on the right (one above the other on a phone). */
export function CompareSkills({ compare: c }: { compare: JobCompare }) {
  if (!c.skills.length)
    return (
      <Panel className="p-6 text-sm text-muted">
        This posting names no skills we know, so there is nothing to put side by side. Read it in full on the job’s
        page.
      </Panel>
    )
  return NEEDS.map(({ key, title }) => {
    const list = c.skills.filter((s) => s.need === key)
    return list.length ? (
      <Panel key={key} className="overflow-hidden">
        <h2 className="px-5 pt-5 pb-3 text-[15px] font-semibold">{title}</h2>
        <div
          aria-hidden
          className="hidden grid-cols-2 gap-6 border-y border-line bg-raised/60 px-5 py-2 text-[13px] font-medium text-muted md:grid"
        >
          <span>The job asks for</span>
          <span className="truncate">{c.resumeName}</span>
        </div>
        <ul className="divide-y divide-line max-md:border-t max-md:border-line">
          {list.map((s) => (
            <Row key={s.skill} skill={s} />
          ))}
        </ul>
      </Panel>
    ) : null
  })
}

function Row({ skill: s }: { skill: CompareSkill }) {
  const status = STATUS[s.status]
  return (
    <li className="grid gap-3 px-5 py-4 md:grid-cols-2 md:gap-6">
      <div className="flex min-w-0 flex-col gap-1">
        <h3 className="text-sm font-semibold">{s.skill}</h3>
        {s.jobSays ? <Quote>{s.jobSays}</Quote> : null}
      </div>
      <div className="flex min-w-0 flex-col gap-2">
        <p className={cn('flex items-center gap-1.5 text-[13px] font-medium', status.tone)}>
          <status.icon className="size-4 shrink-0" aria-hidden /> {status.label}
        </p>
        {s.evidence.map((e) => (
          <div key={e.where + e.text} className="flex flex-col gap-0.5">
            <Quote>{e.text}</Quote>
            <p className="text-[12.5px] text-muted">
              {e.where}
              {e.through ? ` · ${e.through} covers ${s.skill}` : ''}
            </p>
          </div>
        ))}
        {s.status === 'LISTED' ? (
          <p className="text-[13px] text-muted">
            No line shows where you used it. If you have, adding one makes it much easier to believe.
          </p>
        ) : s.status === 'MISSING' ? (
          <p className="text-[13px] text-muted">Add it only if you have really used it.</p>
        ) : null}
      </div>
    </li>
  )
}

const Quote = ({ children }: { children: string }) => (
  <p className="text-[13.5px] leading-relaxed break-words">“{children}”</p>
)
