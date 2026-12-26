import { useQuery } from '@tanstack/react-query'
import { Check, ExternalLink, FlaskConical, X } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { resumesQuery } from '@/features/resumes/queries'
import { categoryLabel } from '@/features/search/options'
import { cn } from '@/lib/cn'
import { formatLpa, formatPosted } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, SheetContent } from '@/ui/dialog'
import { ErrorState } from '@/ui/empty-state'
import { Pill } from '@/ui/pill'
import { ScoreRing } from '@/ui/score-ring'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { jobQuery, type MatchDetail, matchQuery, useApprove, useDryRunNow, useReject } from './queries'
import { FitChip } from './match-row'
import { Tailoring } from './tailoring'
import { CTC_SOURCE, SPONSORSHIP, STATUS_LABEL } from './status'

// outOf: the breakdown stores the first four and experience as 0–1, the quick score and AI fit out of 100;
// optional parts only show when the match has them
const PARTS = [
  { key: 'role', label: 'Role fit', hint: 'Your resume tags against the role', outOf: 1 },
  { key: 'mustHave', label: 'Must-have skills', hint: 'Share of required skills you have', outOf: 1 },
  { key: 'niceToHave', label: 'Nice-to-have skills', hint: 'Share of bonus skills you have', outOf: 1 },
  { key: 'similarity', label: 'Overall similarity', hint: 'How close your resume reads to the description', outOf: 1 },
  {
    key: 'experience',
    label: 'Experience fit',
    hint: 'Your years against the years the job asks for',
    outOf: 1,
    optional: true,
  },
  {
    key: 'quick',
    label: 'Quick score',
    hint: 'The score before the AI read the job and your resume',
    outOf: 100,
    optional: true,
  },
  { key: 'fit', label: 'AI fit', hint: 'The AI review of your resume against this job', outOf: 100, optional: true },
] as const

export function MatchDrawer({ id, onClose }: { id: string | undefined; onClose: () => void }) {
  return (
    <Dialog open={!!id} onOpenChange={(o) => !o && onClose()}>
      {id ? <DrawerBody id={id} onClose={onClose} /> : null}
    </Dialog>
  )
}

function DrawerBody({ id, onClose }: { id: string; onClose: () => void }) {
  const match = useQuery(matchQuery(id))
  const m = match.data

  return (
    <SheetContent
      title={m ? m.job.title : 'Match'}
      description={m ? `${m.job.company}${m.job.locations ? ` · ${m.job.locations}` : ''}` : undefined}
    >
      {match.isPending ? (
        <div className="flex flex-col gap-4">
          <Skeleton className="h-28 w-full" />
          <Skeleton className="h-40 w-full" />
          <Skeleton className="h-64 w-full" />
        </div>
      ) : match.isError ? (
        <ErrorState message={errorMessage(match.error)} onRetry={() => void match.refetch()} />
      ) : (
        <Detail m={match.data} onClose={onClose} />
      )}
    </SheetContent>
  )
}

function Detail({ m, onClose }: { m: MatchDetail; onClose: () => void }) {
  const job = useQuery(jobQuery(m.job.id))
  const status = STATUS_LABEL[m.status]
  const must = m.analysis?.mustHaveSkills ?? []
  const missing = new Set(m.missingSkills.map((s) => s.toLowerCase()))
  const [showAll, setShowAll] = useState(false)

  return (
    <div className="flex flex-col gap-7 pb-28">
      {/* score */}
      <section className="flex items-center gap-5">
        <ScoreRing score={m.score} size={76} />
        <div className="flex min-w-0 flex-col gap-1.5">
          <div className="flex flex-wrap gap-1.5">
            <Pill tone={status.tone}>{status.label}</Pill>
            <Pill>Tier {m.tier}</Pill>
            {m.postedAt ? (
              <Pill>Posted {formatPosted(m.postedAt).replace(/^[TYj]/, (c) => c.toLowerCase())}</Pill>
            ) : null}
            {m.abroad ? <Pill tone="accent">Outside India</Pill> : null}
          </div>
          <p className="text-sm text-muted">{m.reason}</p>
          {m.abroad ? (
            <p className="text-[13px] text-muted">
              Visa sponsorship: <span className="text-fg">{SPONSORSHIP[m.sponsorship] ?? 'not stated'}</span>
            </p>
          ) : null}
          {m.statusReason ? <p className="text-[13px] text-faint">{m.statusReason}</p> : null}
        </div>
      </section>

      <FitReview m={m} />

      {m.scoreBreakdown.role != null ? (
        <section className="flex flex-col gap-3">
          <h3 className="text-sm font-semibold">How the score was made</h3>
          {PARTS.filter((p) => !('optional' in p) || m.scoreBreakdown[p.key] != null).map((p) => {
            const v = Number(m.scoreBreakdown[p.key] ?? 0) / p.outOf
            return (
              <div key={p.key} className="grid grid-cols-[150px_minmax(0,1fr)_44px] items-center gap-3 text-[13px]">
                <span className="text-muted" title={p.hint}>
                  {p.label}
                </span>
                <span className="h-1.5 overflow-hidden rounded-full bg-raised">
                  <span className="block h-full rounded-full bg-accent" style={{ width: `${Math.round(v * 100)}%` }} />
                </span>
                <span className="text-right font-mono tabular-nums">{Math.round(v * 100)}%</span>
              </div>
            )
          })}
        </section>
      ) : null}

      {must.length ? (
        <section className="flex flex-col gap-2.5">
          <h3 className="text-sm font-semibold">Must-have skills</h3>
          <div className="flex flex-wrap gap-1.5">
            {must.map((s) => {
              const hit = !missing.has(s.toLowerCase())
              return (
                <span
                  key={s}
                  className={cn(
                    'inline-flex items-center gap-1 rounded-md border px-2 py-0.5 text-[12.5px]',
                    hit ? 'border-good/35 bg-good-soft text-good' : 'border-bad/35 bg-bad-soft text-bad',
                  )}
                >
                  {hit ? <Check className="size-3" aria-hidden /> : <X className="size-3" aria-hidden />}
                  {s}
                  <span className="sr-only">{hit ? '(on your resume)' : '(missing)'}</span>
                </span>
              )
            })}
          </div>
          {m.analysis?.niceToHaveSkills.length ? (
            <p className="text-[13px] text-muted">Nice to have: {m.analysis.niceToHaveSkills.join(', ')}</p>
          ) : null}
        </section>
      ) : null}

      <section className="grid grid-cols-2 gap-3">
        <Fact label="Salary" value={formatLpa(m.ctcEstimateLpa)} hint={CTC_SOURCE[m.ctcSource] ?? ''} />
        <Fact
          label="Resume"
          value={m.resume.name}
          hint={`${RESUME_PICK[m.resume.pick] ?? ''} · version ${m.resume.versionNo}`}
        />
        {m.analysis ? (
          <>
            <Fact
              label="Role"
              value={categoryLabel(m.analysis.roleCategory)}
              hint={[m.analysis.seniority.toLowerCase(), m.analysis.domain].filter(Boolean).join(' · ')}
            />
            <Fact
              label="Experience asked"
              value={
                m.analysis.experienceMinYears != null
                  ? `${m.analysis.experienceMinYears}${m.analysis.experienceMaxYears != null ? `–${m.analysis.experienceMaxYears}` : '+'} years`
                  : 'Not stated'
              }
            />
          </>
        ) : null}
        <ResumeWhy name={m.resume.name} reason={m.resume.reason} />
      </section>

      <Tailoring m={m} />

      <section className="flex flex-col gap-2.5">
        <h3 className="text-sm font-semibold">Job description</h3>
        {job.isPending ? (
          <Skeleton className="h-40 w-full" />
        ) : job.data ? (
          <>
            <div
              className={cn(
                'relative text-[13.5px] leading-relaxed whitespace-pre-line text-muted',
                !showAll && 'max-h-72 overflow-hidden',
              )}
            >
              {job.data.jdText}
              {!showAll ? (
                <span
                  aria-hidden
                  className="absolute inset-x-0 bottom-0 h-20 bg-gradient-to-t from-overlay to-transparent"
                />
              ) : null}
            </div>
            <Button variant="link" className="self-start" onClick={() => setShowAll((v) => !v)}>
              {showAll ? 'Show less' : 'Show the full description'}
            </Button>
          </>
        ) : (
          <p className="text-sm text-muted">The description couldn't be loaded.</p>
        )}
      </section>

      <Actions m={m} onClose={onClose} />
    </div>
  )
}

/** The AI's reasons this job suits the resume, and what it found missing. */
function FitReview({ m }: { m: MatchDetail }) {
  if (!m.fit) {
    return m.status === 'REVIEW' ? (
      <p className="rounded-xl border border-line bg-surface px-3.5 py-3 text-[13px] text-muted">
        The AI hasn't read this job against your resume yet. Its review shows here once it has.
      </p>
    ) : null
  }
  return (
    <section className="flex flex-col gap-4 rounded-xl border border-line bg-surface px-4 py-3.5">
      <div className="flex items-center gap-2">
        <h3 className="text-sm font-semibold">AI review</h3>
        <FitChip match={m} />
      </div>
      {m.fit.reasons.length ? <FitList title="Why it fits" items={m.fit.reasons} good /> : null}
      {m.fit.gaps.length ? <FitList title="Gaps" items={m.fit.gaps} /> : null}
    </section>
  )
}

function FitList({ title, items, good }: { title: string; items: string[]; good?: boolean }) {
  const Icon = good ? Check : X
  return (
    <div className="flex flex-col gap-1.5">
      <h4 className="text-[12.5px] font-medium text-muted">{title}</h4>
      <ul aria-label={title} className="flex flex-col gap-1.5">
        {items.map((t) => (
          <li key={t} className="flex items-start gap-2 text-[13px]">
            <Icon className={cn('mt-0.5 size-3.5 shrink-0', good ? 'text-good' : 'text-amber')} aria-hidden />
            {t}
          </li>
        ))}
      </ul>
    </div>
  )
}

const RESUME_PICK: Record<string, string> = { SCORE: 'Best fit', AI: 'Picked by AI', USER: 'Your choice' }

/** Why this resume: the pick's reason without the resume name it starts with. */
function ResumeWhy({ name, reason }: { name: string; reason: string | null }) {
  if (!reason) return null
  const text = reason.startsWith(`${name}: `) ? reason.slice(name.length + 2) : reason
  return (
    <p className="col-span-2 rounded-xl border border-line bg-surface px-3.5 py-3 text-[13px] text-muted">
      <span className="font-medium text-fg">Why {name}: </span>
      {text}
    </p>
  )
}

function Fact({ label, value, hint }: { label: string; value: string; hint?: string }) {
  return (
    <div className="flex flex-col gap-0.5 rounded-xl border border-line bg-surface px-3.5 py-3">
      <span className="text-[11.5px] tracking-wide text-faint uppercase">{label}</span>
      <span className="truncate text-sm font-medium capitalize">{value}</span>
      {hint ? <span className="truncate text-xs text-muted">{hint}</span> : null}
    </div>
  )
}

function Actions({ m, onClose }: { m: MatchDetail; onClose: () => void }) {
  const approve = useApprove()
  const reject = useReject()
  const dryRun = useDryRunNow()
  const resumes = useQuery({ ...resumesQuery, enabled: m.status === 'REVIEW' })
  // a resume is usable with confirmed skills, or with the skills read from it until they are confirmed
  const usable = (resumes.data?.resumes ?? []).filter(
    (r) => r.state === 'CONFIRMED' && r.isActive && (r.skills.length || r.currentVersion?.suggestedSkills.length),
  )
  const [resumeId, setResumeId] = useState(m.resume.id)
  const reviewing = m.status === 'REVIEW'
  const canDryRun = !['APPLYING', 'APPLIED'].includes(m.status)

  return (
    <div className="fixed inset-x-0 bottom-0 flex flex-col gap-3 border-t border-line bg-overlay/95 px-6 pt-4 pb-[max(16px,env(safe-area-inset-bottom))] backdrop-blur-xl sm:left-auto sm:w-full sm:max-w-[640px]">
      {reviewing && usable.length > 1 ? (
        <div className="flex items-center gap-3 text-[13px]">
          <span className="shrink-0 text-muted">Apply with</span>
          <Select
            value={resumeId}
            onChange={setResumeId}
            options={usable.map((r) => ({ value: r.id, label: r.name }))}
            className="h-9"
          />
        </div>
      ) : null}
      <div className="flex flex-wrap items-center gap-2">
        <Button asChild variant="ghost" size="sm">
          <a href={m.job.applyUrl} target="_blank" rel="noreferrer">
            Posting <ExternalLink />
          </a>
        </Button>
        {canDryRun ? (
          <Button
            variant="ghost"
            size="sm"
            loading={dryRun.isPending}
            onClick={() =>
              dryRun.mutate(m.id, {
                onSuccess: () =>
                  toast.success('Dry run queued', {
                    description: 'The form is filled within a minute, never submitted. See it under Dry runs.',
                  }),
                onError: (err) => toast.error(errorMessage(err)),
              })
            }
          >
            <FlaskConical /> Dry run now
          </Button>
        ) : null}
        <span className="flex-1" />
        {reviewing ? (
          <>
            <Button
              variant="secondary"
              loading={reject.isPending}
              onClick={() =>
                reject.mutate(m.id, {
                  onSuccess: () => {
                    toast.success('Rejected')
                    onClose()
                  },
                  onError: (err) => toast.error(errorMessage(err)),
                })
              }
            >
              <X /> Reject
            </Button>
            <Button
              variant="primary"
              loading={approve.isPending}
              onClick={() =>
                approve.mutate(
                  { id: m.id, resumeId: resumeId !== m.resume.id ? resumeId : undefined },
                  {
                    onSuccess: () => {
                      toast.success('Approved and queued')
                      onClose()
                    },
                    onError: (err) => toast.error(errorMessage(err)),
                  },
                )
              }
            >
              <Check /> Approve and queue
            </Button>
          </>
        ) : null}
      </div>
    </div>
  )
}
