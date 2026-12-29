import { useQuery } from '@tanstack/react-query'
import { Check, ExternalLink, FlaskConical, X } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { approveLabel, useApprovedToast, useBot } from '@/features/bot/use-bot'
import { JobReferral } from '@/features/discover/referral-card'
import { lockedTitle } from '@/features/plan/text'
import { resumesQuery } from '@/features/resumes/queries'
import { categoryLabel } from '@/features/search/options'
import { cn } from '@/lib/cn'
import { formatLpa, formatPostedInline } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, SheetContent } from '@/ui/dialog'
import { ErrorState } from '@/ui/empty-state'
import { Monogram } from '@/ui/monogram'
import { Pill } from '@/ui/pill'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { jobQuery, type MatchDetail, matchQuery, useApprove, useDryRunNow, useReject } from './queries'
import { LockedMatch } from './locked-match'
import { Tailoring } from './tailoring'
import { CTC_SOURCE, matchStatus, SPONSORSHIP } from './status'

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
      title={m ? (m.locked ? lockedTitle(m.kind) : m.job.title) : 'Match'}
      description={
        m?.locked
          ? m.cities.join(' / ')
          : m
            ? `${m.job.company}${m.job.locations ? ` · ${m.job.locations}` : ''}`
            : undefined
      }
    >
      {match.isPending ? (
        <div className="flex flex-col gap-4">
          <Skeleton className="h-28 w-full" />
          <Skeleton className="h-40 w-full" />
          <Skeleton className="h-64 w-full" />
        </div>
      ) : match.isError ? (
        <ErrorState message={errorMessage(match.error)} onRetry={() => void match.refetch()} />
      ) : match.data.locked ? (
        <LockedMatch m={match.data} />
      ) : (
        <Detail m={match.data} onClose={onClose} />
      )}
    </SheetContent>
  )
}

function Detail({ m, onClose }: { m: MatchDetail; onClose: () => void }) {
  const job = useQuery(jobQuery(m.job.id))
  const status = matchStatus(m.status, useBot())
  const must = m.analysis?.mustHaveSkills ?? []
  const missing = new Set(m.missingSkills.map((s) => s.toLowerCase()))
  const [showAll, setShowAll] = useState(false)

  return (
    <div className="flex flex-col gap-7 pb-40 sm:pb-28">
      <section className="flex items-start gap-4">
        <Monogram name={m.job.company} className="size-14 rounded-2xl text-lg" />
        <div className="flex min-w-0 flex-col gap-1.5">
          <div className="flex flex-wrap gap-1.5">
            <Pill tone={status.tone}>{status.label}</Pill>
            <Pill>Tier {m.tier}</Pill>
            {m.postedAt ? <Pill>Posted {formatPostedInline(m.postedAt)}</Pill> : null}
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

      {['REJECTED', 'EXPIRED', 'CANCELLED'].includes(m.status) ? null : <JobReferral jobId={m.job.id} />}

      <FitReview m={m} />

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
      <h3 className="text-sm font-semibold">AI review</h3>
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
  const bot = useBot()
  const approved = useApprovedToast()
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
  const canDryRun = bot && !['APPLYING', 'APPLIED'].includes(m.status)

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
        {reviewing ? (
          // on a phone the two decisions share a row of their own
          <div className="flex gap-2 max-sm:w-full max-sm:*:flex-1 sm:ml-auto">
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
                      approved()
                      onClose()
                    },
                    onError: (err) => toast.error(errorMessage(err)),
                  },
                )
              }
            >
              <Check /> {approveLabel(bot)}
            </Button>
          </div>
        ) : null}
      </div>
    </div>
  )
}
