import { Link, useNavigate } from '@tanstack/react-router'

import { useBot } from '@/features/bot/use-bot'
import { OpenButton } from '@/features/plan/locked'
import { lockedTitle } from '@/features/plan/text'
import { formatPosted } from '@/lib/format'
import { Pill } from '@/ui/pill'
import { ScoreRing } from '@/ui/score-ring'

import { FIT, modeLabel, placeLabel, salaryLabel, yearsLabel } from './labels'
import { SaveButton, SkillChips } from './parts'
import { type JobCard, useOpenJob } from './queries'

const IN_MATCHES: Record<string, string> = {
  REVIEW: 'In your matches',
  QUEUED: 'Queued',
  APPLIED: 'Applied',
  REJECTED: 'You rejected it',
}

const inMatches = (status: string, bot: boolean) =>
  !bot && ['QUEUED', 'BLOCKED', 'NEEDS_INPUT'].includes(status) ? 'To apply by hand' : IN_MATCHES[status]

/** One job in a list: in full, or locked when the plan hasn't opened it. */
export function JobRow({ job, scored }: { job: JobCard; scored: boolean }) {
  return job.locked ? <LockedJobRow job={job} scored={scored} /> : <OpenJobRow job={job} scored={scored} />
}

function OpenJobRow({ job: j, scored }: { job: JobCard; scored: boolean }) {
  const already = inMatches(j.matchStatus, useBot())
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
          {already ? <Pill>{already}</Pill> : null}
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

/** A job the plan hasn't opened yet: the kind of work, where and how well it fits, never whose it is. */
function LockedJobRow({ job: j, scored }: { job: JobCard; scored: boolean }) {
  const navigate = useNavigate()
  const open = useOpenJob()
  const fit = FIT[j.fitLabel] ?? FIT.LOW!
  const title = lockedTitle(j.kind)
  const facts = [j.cities.slice(0, 3).join(' / '), modeLabel(j.workMode), formatPosted(j.postedAt)].filter(Boolean)
  return (
    <li className="flex items-center gap-4 rounded-xl px-3 py-4 sm:px-4">
      {scored ? <ScoreRing score={j.fit} size={46} label="Fit" /> : null}
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1">
          <span className="text-[15px] font-medium">{title}</span>
          {scored ? <Pill tone={fit.tone}>{fit.label}</Pill> : null}
        </div>
        <p className="text-[13px] text-muted">{facts.join(' · ')}</p>
      </div>
      <OpenButton
        feature="JOB_VIEWS"
        what={title}
        loading={open.isPending}
        onOpen={() => open.mutate(j.id, { onSuccess: () => void navigate({ to: '/jobs/$id', params: { id: j.id } }) })}
      />
    </li>
  )
}
