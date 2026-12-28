import { Link } from '@tanstack/react-router'
import { Check, Lock, Wand2, X } from 'lucide-react'
import { forwardRef } from 'react'

import { approveLabel, useBot } from '@/features/bot/use-bot'
import { OpenButton } from '@/features/plan/locked'
import { lockedTitle } from '@/features/plan/text'
import { cn } from '@/lib/cn'
import { formatLpa, formatPostedInline } from '@/lib/format'
import { Button } from '@/ui/button'
import { Pill } from '@/ui/pill'
import { Monogram } from '@/ui/monogram'
import { Tooltip } from '@/ui/tooltip'

import { modeLabel } from '@/features/discover/labels'

import { type Match, useOpenMatch } from './queries'
import { matchStatus } from './status'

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
  const bot = useBot()
  const status = matchStatus(m.status, bot)
  const unlock = useOpenMatch()
  const title = m.locked ? lockedTitle(m.kind) : m.job.title

  return (
    <div
      ref={ref}
      className={cn(
        'group relative grid grid-cols-[44px_minmax(0,1fr)] items-center gap-x-4 gap-y-2 rounded-xl px-4 py-3.5 transition-colors sm:grid-cols-[44px_minmax(0,1fr)_auto]',
        focused ? 'bg-raised/80 shadow-[inset_0_0_0_1px_var(--line)]' : 'hover:bg-raised/40',
      )}
    >
      {focused ? <span aria-hidden className="absolute inset-y-3 left-0 w-0.5 rounded-full bg-accent" /> : null}
      {m.locked ? (
        <span className="grid size-11 place-items-center rounded-xl bg-raised text-muted">
          <Lock className="size-4" aria-hidden />
        </span>
      ) : (
        <Monogram name={m.job.company} className="size-11 rounded-xl text-[15px]" />
      )}
      <button type="button" onClick={onOpen} onFocus={onFocus} className="flex min-w-0 flex-col gap-1 text-left">
        <span className="flex min-w-0 items-center gap-2">
          <span className="truncate text-[15px] font-medium">{title}</span>
          {!reviewing ? <Pill tone={status.tone}>{status.label}</Pill> : null}
        </span>
        <span className="truncate text-[13px] text-muted">
          {m.locked
            ? [m.cities.slice(0, 3).join(' / '), modeLabel(m.job.workMode)].filter(Boolean).join(' · ')
            : m.job.company}
          {m.job.locations ? ` · ${m.job.locations}` : ''}
          {m.postedAt ? ` · posted ${formatPostedInline(m.postedAt)}` : ''}
        </span>
        <span className="line-clamp-1 text-[13px] text-faint">
          {m.locked ? 'Passes your filters. Open it to see the company and why it fits.' : m.reason}
        </span>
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
        {m.locked ? (
          <OpenButton
            feature="MATCH_VIEWS"
            what={title}
            loading={unlock.isPending}
            onOpen={() => unlock.mutate(m.id, { onSuccess: onOpen })}
          />
        ) : null}
        <div className={cn('flex flex-col items-start text-[12.5px] sm:items-end', m.locked && 'hidden')}>
          {m.ctcEstimateLpa != null ? (
            <span className="font-mono tabular-nums">{formatLpa(m.ctcEstimateLpa)}</span>
          ) : (
            <span className="text-faint">Salary not listed</span>
          )}
          <span className="text-faint">{m.resume.name}</span>
        </div>
        {reviewing ? (
          <div className="flex gap-1.5">
            {m.locked ? null : (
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
            )}
            <Tooltip content="Reject (r)">
              <Button
                variant="ghost"
                size="icon"
                aria-label={m.locked ? `Reject ${title}` : `Reject ${title} at ${m.job.company}`}
                onClick={onReject}
              >
                <X />
              </Button>
            </Tooltip>
            {m.locked ? null : (
              <Tooltip content={`${approveLabel(bot)} (a)`}>
                <Button
                  variant="good"
                  size="icon"
                  aria-label={`Approve ${m.job.title} at ${m.job.company}`}
                  onClick={onApprove}
                >
                  <Check />
                </Button>
              </Tooltip>
            )}
          </div>
        ) : null}
      </div>
    </div>
  )
})
MatchRow.displayName = 'MatchRow'
