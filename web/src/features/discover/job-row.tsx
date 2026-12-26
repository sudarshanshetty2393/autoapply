import { Link } from '@tanstack/react-router'

import { formatPosted } from '@/lib/format'
import { Pill } from '@/ui/pill'
import { ScoreRing } from '@/ui/score-ring'

import { FIT, modeLabel, placeLabel, salaryLabel, yearsLabel } from './labels'
import { SaveButton, SkillChips } from './parts'
import type { JobCard } from './queries'

const IN_MATCHES: Record<string, string> = {
  REVIEW: 'In your matches',
  QUEUED: 'Queued',
  APPLIED: 'Applied',
  REJECTED: 'You rejected it',
}

export function JobRow({ job: j, scored }: { job: JobCard; scored: boolean }) {
  const fit = FIT[j.fitLabel] ?? FIT.LOW!
  const salary = salaryLabel(j)
  const facts = [placeLabel(j.locations), modeLabel(j.workMode), yearsLabel(j.expMin, j.expMax), salary].filter(Boolean)
  return (
    <li className="group relative flex items-start gap-4 rounded-xl px-3 py-4 transition-colors hover:bg-raised/40 sm:px-4">
      {scored ? <ScoreRing score={j.fit} size={46} label="Fit" /> : null}
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1">
          <Link
            to="/jobs/$id"
            params={{ id: j.id }}
            className="text-[15px] font-medium group-hover:text-accent after:absolute after:inset-0 after:rounded-xl"
          >
            {j.title}
          </Link>
          {scored ? <Pill tone={fit.tone}>{fit.label}</Pill> : null}
          {IN_MATCHES[j.matchStatus] ? <Pill>{IN_MATCHES[j.matchStatus]}</Pill> : null}
        </div>
        <p className="text-[13px] text-muted">
          <span className="text-fg">{j.company}</span>
          {facts.map((f) => ` · ${f}`)}
          <span className="text-faint"> · {formatPosted(j.postedAt)}</span>
        </p>
        {scored ? <SkillChips have={j.have} missing={j.missing} limit={6} /> : null}
      </div>
      <div className="relative z-10">
        <SaveButton job={j} />
      </div>
    </li>
  )
}
