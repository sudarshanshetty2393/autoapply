import { ChevronDown, Target } from 'lucide-react'
import { useState } from 'react'

import { Areas, FindingList, Keywords, Working } from '@/features/resumes/ats-report'
import { atsVerdict } from '@/features/resumes/options'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { Textarea } from '@/ui/input'
import { Panel } from '@/ui/panel'
import { ScoreRing } from '@/ui/score-ring'
import { Skeleton } from '@/ui/skeleton'

import type { Preview } from './queries'

const MAX_TARGET = 20_000

/** The ATS score as the resume is written: what to fix, the skills asked for, and which job to score against. */
export function ScorePanel({
  report,
  updating,
  target,
  onTarget,
}: {
  report?: Preview['report']
  updating: boolean
  target: string
  onTarget: (t: string) => void
}) {
  const [open, setOpen] = useState(false)
  const [aiming, setAiming] = useState(false)
  if (!report) return <Skeleton className="h-[180px] rounded-panel" />

  const verdict = atsVerdict(report.verdict)
  const by = (level: string) => report.findings.filter((f) => f.level === level)
  const fixes = by('FIX')
  const improve = by('IMPROVE')
  const good = by('GOOD')
  const missing = report.keywords.filter((k) => !k.have).map((k) => k.skill)

  return (
    <Panel className="flex flex-col gap-4 p-4 sm:p-5">
      <div className="flex items-center gap-4">
        <ScoreRing
          score={report.score}
          size={64}
          label="ATS score"
          className={cn('transition-opacity', updating && 'opacity-60')}
        />
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <p className={cn('font-medium', verdict.tone)}>{verdict.label}</p>
          <p className="text-[13px] text-muted">
            {fixes.length
              ? `${fixes.length} to fix first`
              : improve.length
                ? `No blockers, ${improve.length} to make it stronger`
                : 'Nothing left to fix'}
          </p>
        </div>
        <Button variant="ghost" size="sm" aria-expanded={open} onClick={() => setOpen((o) => !o)}>
          {open ? 'Less' : 'Details'}
          <ChevronDown className={cn('transition-transform', open && 'rotate-180')} />
        </Button>
      </div>

      <div className="flex flex-col gap-2.5 rounded-xl border border-line bg-raised/40 p-3">
        <div className="flex items-center gap-2.5 text-[13px]">
          <Target className="size-4 shrink-0 text-muted" aria-hidden />
          <p className="min-w-0 flex-1">
            Scored for{' '}
            <span className="font-medium">{target.trim() ? 'the job you pasted' : 'the jobs you look for'}</span>
          </p>
          {target.trim() ? (
            <Button variant="ghost" size="sm" onClick={() => (onTarget(''), setAiming(false))}>
              Clear
            </Button>
          ) : null}
          <Button variant="secondary" size="sm" aria-expanded={aiming} onClick={() => setAiming((a) => !a)}>
            {aiming ? 'Done' : target.trim() ? 'Change' : 'Aim at one job'}
          </Button>
        </div>
        {aiming ? (
          <Textarea
            aria-label="Job description to score against"
            rows={5}
            maxLength={MAX_TARGET}
            placeholder="Paste the job description. The score then checks for the skills it asks for."
            value={target}
            onChange={(e) => onTarget(e.target.value)}
          />
        ) : null}
      </div>

      {report.keywords.length && !open ? (
        <p className="truncate text-[13px] text-muted">
          Shows{' '}
          <span className="font-medium text-fg">
            {report.keywords.length - missing.length} of {report.keywords.length}
          </span>{' '}
          skills asked for{missing.length ? `. Missing ${missing.join(', ')}` : ''}
        </p>
      ) : null}

      {open ? (
        <div className="flex flex-col gap-5 border-t border-line pt-4">
          {report.keywords.length ? <Keywords report={report} /> : null}
          {fixes.length ? <FindingList title="Fix first" items={fixes} tone="bad" /> : null}
          {improve.length ? <FindingList title="Make it stronger" items={improve} tone="amber" /> : null}
          <Areas report={report} />
          {good.length ? <Working items={good} /> : null}
        </div>
      ) : null}
    </Panel>
  )
}
