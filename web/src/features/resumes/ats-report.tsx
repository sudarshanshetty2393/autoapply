import { Link } from '@tanstack/react-router'
import { AlertTriangle, Check, ChevronDown, RefreshCw, Sparkles, Wand2, X } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { ScoreRing } from '@/ui/score-ring'
import { toast } from '@/ui/toaster'

import { atsScoreNote, atsVerdict } from './options'
import { type AtsReport, type ResumeDetail, useRecheckAts, type Version } from './queries'

type Finding = AtsReport['findings'][number]

const UNCHECKED: Record<string, string> = {
  KEYWORDS: 'Checked once you have matches or a saved search',
  CONTENT: 'Checked once the AI has read the resume',
}

/** How an applicant tracking system will read the resume in use, with what to fix first. */
export function AtsSection({ r }: { r: ResumeDetail }) {
  const v: Version | null | undefined = r.currentVersion
  if (!v || v.extractionStatus !== 'DONE') return null

  return (
    <section className="flex flex-col gap-4" aria-labelledby="ats-title">
      <div className="flex flex-col gap-1">
        <h3 id="ats-title" className="text-sm font-semibold">
          ATS check
        </h3>
        <p className="text-[13px] text-muted">
          How hiring software reads v{v.versionNo}, and what would help it land with recruiters.
        </p>
      </div>
      {v.ats ? (
        <>
          <Report report={v.ats} resumeId={r.id} versionId={v.id} />
          <Button asChild variant={v.ats.score < 85 ? 'primary' : 'secondary'} className="self-start">
            <Link to="/resumes/$id/build" params={{ id: r.id }}>
              <Wand2 /> Make an ATS-friendly version
            </Link>
          </Button>
        </>
      ) : (
        <p className="rounded-xl border border-dashed border-line px-4 py-5 text-[13px] text-muted">
          This resume hasn't been checked yet. Resumes added before the check existed are checked within the hour.
        </p>
      )}
    </section>
  )
}

function Report({ report, resumeId, versionId }: { report: AtsReport; resumeId: string; versionId: string }) {
  const recheck = useRecheckAts()
  const verdict = atsVerdict(report.verdict)
  const fixes = report.findings.filter((f) => f.level === 'FIX')
  const improve = report.findings.filter((f) => f.level === 'IMPROVE')
  const good = report.findings.filter((f) => f.level === 'GOOD')

  return (
    <div className="flex flex-col gap-5">
      <div className="flex items-center gap-4 rounded-xl border border-line bg-raised/40 p-4">
        <ScoreRing score={report.score} size={64} label="ATS score" />
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <p className={cn('font-medium', verdict.tone)}>{verdict.label}</p>
          <p className="text-[13px] text-muted">
            {fixes.length
              ? `${fixes.length} thing${fixes.length === 1 ? '' : 's'} to fix first`
              : improve.length
                ? `No blockers. ${improve.length} way${improve.length === 1 ? '' : 's'} to make it stronger`
                : 'Nothing to fix'}
          </p>
        </div>
        <Button
          variant="ghost"
          size="sm"
          loading={recheck.isPending}
          onClick={() =>
            recheck.mutate(
              { id: resumeId, versionId },
              {
                onSuccess: (v) => toast.success(`Checked again: ${v.ats?.score ?? report.score}/100`),
                onError: (e) => toast.error(errorMessage(e)),
              },
            )
          }
        >
          <RefreshCw /> <span className="max-sm:sr-only">Check again</span>
        </Button>
      </div>

      <Areas report={report} />

      {fixes.length ? <FindingList title="Fix first" items={fixes} tone="bad" /> : null}
      {improve.length ? <FindingList title="Make it stronger" items={improve} tone="amber" /> : null}
      {report.keywords.length ? <Keywords report={report} /> : null}
      {good.length ? <Working items={good} /> : null}
    </div>
  )
}

export function Areas({ report }: { report: AtsReport }) {
  return (
    <div className="flex flex-col gap-2.5">
      <ul className="flex flex-col gap-2.5">
        {report.areas.map((a) => {
          const share = a.max ? a.score / a.max : 0
          const state = !a.checked ? null : share >= 0.85 ? 'Good' : share >= 0.6 ? 'Room to improve' : 'Fix this'
          return (
            <li key={a.key} className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 text-[13px]">
              <span className={cn(!a.checked && 'text-faint')}>{a.label}</span>
              <span
                className={cn(
                  'text-xs',
                  !a.checked ? 'text-faint' : share >= 0.85 ? 'text-good' : share >= 0.6 ? 'text-amber' : 'text-bad',
                )}
              >
                {state ?? 'Not yet'}
              </span>
              <div className="col-span-2 h-1.5 overflow-hidden rounded-full bg-raised" aria-hidden>
                {a.checked ? (
                  <div
                    className={cn(
                      'h-full rounded-full transition-[width] duration-700',
                      share >= 0.85 ? 'bg-good' : share >= 0.6 ? 'bg-amber' : 'bg-bad',
                    )}
                    style={{ width: `${share * 100}%` }}
                  />
                ) : null}
              </div>
              {!a.checked && UNCHECKED[a.key] ? (
                <span className="col-span-2 text-xs text-faint">{UNCHECKED[a.key]}</span>
              ) : null}
            </li>
          )
        })}
      </ul>
      <p className="text-xs text-faint">{atsScoreNote(report.maxScore)}</p>
    </div>
  )
}

export function FindingList({ title, items, tone }: { title: string; items: Finding[]; tone: 'bad' | 'amber' }) {
  const Icon = tone === 'bad' ? AlertTriangle : Sparkles
  return (
    <div className="flex flex-col gap-2">
      <h4 className="text-xs font-semibold tracking-wide text-faint uppercase">{title}</h4>
      <ul className="flex flex-col gap-2">
        {items.map((f) => (
          <li
            key={f.area + f.title}
            className={cn(
              'flex gap-3 rounded-xl border p-3.5 text-[13px]',
              tone === 'bad' ? 'border-bad/25 bg-bad-soft/40' : 'border-line',
            )}
          >
            <Icon className={cn('mt-0.5 size-4 shrink-0', tone === 'bad' ? 'text-bad' : 'text-amber')} aria-hidden />
            <div className="flex min-w-0 flex-col gap-1">
              <p className="font-medium">{f.title}</p>
              <p className="text-muted">{f.detail}</p>
              {f.examples?.length ? (
                <ul className="mt-1 flex flex-col gap-1">
                  {f.examples.map((e) => (
                    <li key={e} className="truncate rounded-md bg-raised px-2 py-1 text-xs text-muted" title={e}>
                      {e}
                    </li>
                  ))}
                </ul>
              ) : null}
            </div>
          </li>
        ))}
      </ul>
    </div>
  )
}

export function Keywords({ report }: { report: AtsReport }) {
  const oneJob = report.source === 'JOB'
  return (
    <div className="flex flex-col gap-2">
      <h4 className="text-xs font-semibold tracking-wide text-faint uppercase">
        {oneJob ? 'Skills this job asks for' : 'Skills your jobs ask for'}
      </h4>
      <ul className="flex flex-wrap gap-1.5">
        {report.keywords.map((k) => (
          <li
            key={k.skill}
            className={cn(
              'inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-xs',
              k.have ? 'border-good/30 bg-good-soft text-good' : 'border-dashed border-line-strong text-muted',
            )}
            title={oneJob ? undefined : `${Math.round(k.share * 100)}% of the jobs ask for it`}
          >
            {k.have ? <Check className="size-3" aria-hidden /> : <X className="size-3" aria-hidden />}
            {k.skill}
            {oneJob ? null : <span className="tabular-nums opacity-70">{Math.round(k.share * 100)}%</span>}
            <span className="sr-only">{k.have ? '(on your resume)' : '(missing)'}</span>
          </li>
        ))}
      </ul>
      <p className="text-xs text-faint">
        {oneJob
          ? 'From the job description you pasted.'
          : report.source === 'SEARCH'
            ? `From ${report.basis} recent open job${report.basis === 1 ? '' : 's'} like the ones you search for, until you have more matches.`
            : `From ${report.basis} job${report.basis === 1 ? '' : 's'} matched to you.`}{' '}
        Only add skills you really have.
      </p>
    </div>
  )
}

export function Working({ items }: { items: Finding[] }) {
  const [open, setOpen] = useState(false)
  return (
    <div className="flex flex-col gap-2">
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-expanded={open}
        className="flex items-center gap-1.5 self-start text-xs font-semibold tracking-wide text-faint uppercase hover:text-muted"
      >
        Working well ({items.length})
        <ChevronDown className={cn('size-3.5 transition-transform', open && 'rotate-180')} aria-hidden />
      </button>
      {open ? (
        <ul className="flex flex-col gap-1.5">
          {items.map((f) => (
            <li key={f.area + f.title} className="flex gap-2.5 text-[13px]">
              <Check className="mt-0.5 size-4 shrink-0 text-good" aria-hidden />
              <span>
                <span className="font-medium">{f.title}.</span> <span className="text-muted">{f.detail}</span>
              </span>
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  )
}
