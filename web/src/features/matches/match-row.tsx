import { Link } from '@tanstack/react-router'
import { Check, Wand2, X } from 'lucide-react'
import { forwardRef } from 'react'

import { cn } from '@/lib/cn'
import { formatLpa, formatPosted } from '@/lib/format'
import { Button } from '@/ui/button'
import { Pill } from '@/ui/pill'
import { ScoreRing } from '@/ui/score-ring'
import { Tooltip } from '@/ui/tooltip'

import type { Match } from './queries'
import { FIT_VERDICT, STATUS_LABEL } from './status'

export const MatchRow = forwardRef<
  HTMLDivElement,
  {
    match: Match
    focused: boolean
    reviewing: boolean
    onOpen: () => void
    onApprove: () => void
    onReject: () => void
    onFocus: () => void
  }
>(({ match: m, focused, reviewing, onOpen, onApprove, onReject, onFocus }, ref) => {
  const status = STATUS_LABEL[m.status]

  return (
    <div
      ref={ref}
      className={cn(
        'group relative grid grid-cols-[44px_minmax(0,1fr)] items-center gap-x-4 gap-y-2 rounded-xl px-4 py-3.5 transition-colors sm:grid-cols-[44px_minmax(0,1fr)_auto]',
        focused ? 'bg-raised/80 shadow-[inset_0_0_0_1px_var(--line)]' : 'hover:bg-raised/40',
      )}
    >
      {focused ? <span aria-hidden className="absolute inset-y-3 left-0 w-0.5 rounded-full bg-accent" /> : null}
      <ScoreRing score={m.score} size={44} />
      <button type="button" onClick={onOpen} onFocus={onFocus} className="flex min-w-0 flex-col gap-1 text-left">
        <span className="flex min-w-0 items-center gap-2">
          <span className="truncate text-[15px] font-medium">{m.job.title}</span>
          {!reviewing ? <Pill tone={status.tone}>{status.label}</Pill> : null}
          <FitChip match={m} />
        </span>
        <span className="truncate text-[13px] text-muted">
          {m.job.company}
          {m.job.locations ? ` · ${m.job.locations}` : ''}
          {m.postedAt ? ` · posted ${formatPosted(m.postedAt).toLowerCase()}` : ''}
        </span>
        <span className="line-clamp-1 text-[13px] text-faint">{m.reason}</span>
        {m.missingSkills.length ? (
          <span className="flex flex-wrap gap-1 pt-0.5">
            {m.missingSkills.slice(0, 3).map((s) => (
              <span key={s} className="rounded-md border border-bad/30 px-1.5 py-px text-[11.5px] text-bad">
                no {s}
              </span>
            ))}
            {m.missingSkills.length > 3 ? (
              <span className="px-1 text-[11.5px] text-faint">+{m.missingSkills.length - 3} more</span>
            ) : null}
          </span>
        ) : null}
      </button>
      <div className="col-span-2 flex items-center justify-between gap-4 sm:col-span-1 sm:justify-end">
        <div className="flex flex-col items-start text-[12.5px] sm:items-end">
          {m.ctcEstimateLpa != null ? (
            <span className="font-mono tabular-nums">{formatLpa(m.ctcEstimateLpa)}</span>
          ) : (
            <span className="text-faint">Salary not listed</span>
          )}
          <span className="text-faint">{m.resume.name}</span>
        </div>
        {reviewing ? (
          <div className="flex gap-1.5">
            <Tooltip content="Tailor my resume for this job">
              <Button asChild variant="secondary" size="sm">
                <Link
                  to="/matches/$id/tailor"
                  params={{ id: m.id }}
                  search={{ start: true }}
                  aria-label={`Tailor my resume for ${m.job.title} at ${m.job.company}`}
                >
                  <Wand2 /> <span className="max-sm:sr-only">Tailor</span>
                </Link>
              </Button>
            </Tooltip>
            <Tooltip content="Reject (r)">
              <Button
                variant="ghost"
                size="icon"
                aria-label={`Reject ${m.job.title} at ${m.job.company}`}
                onClick={onReject}
              >
                <X />
              </Button>
            </Tooltip>
            <Tooltip content="Approve and queue (a)">
              <Button
                variant="good"
                size="icon"
                aria-label={`Approve ${m.job.title} at ${m.job.company}`}
                onClick={onApprove}
              >
                <Check />
              </Button>
            </Tooltip>
          </div>
        ) : null}
      </div>
    </div>
  )
})
MatchRow.displayName = 'MatchRow'

/** The AI review's verdict and score; a quiet note while a match waiting for review hasn't been read yet. */
export function FitChip({ match: m }: { match: Pick<Match, 'fit' | 'status'> }) {
  if (!m.fit) {
    return m.status === 'REVIEW' ? (
      <span className="shrink-0 text-[11.5px] whitespace-nowrap text-faint">AI review pending</span>
    ) : null
  }
  const v = FIT_VERDICT[m.fit.verdict]
  if (!v) return null
  return (
    <Pill tone={v.tone} className="shrink-0">
      {v.label} <span className="font-mono tabular-nums">{m.fit.score}</span>
    </Pill>
  )
}
