import { useQuery } from '@tanstack/react-query'
import { createFileRoute, Link, useRouter } from '@tanstack/react-router'
import { ArrowLeft, Check, Columns2, ExternalLink, Sparkles, Wand2, X } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { useBot } from '@/features/bot/use-bot'
import { FollowButton } from '@/features/discover/follow-button'
import { FIT_VERDICT, FIT, modeLabel, salaryLabel, yearsLabel } from '@/features/discover/labels'
import { LettersPanel } from '@/features/discover/letters-panel'
import { Checks, SaveButton, SkillChips } from '@/features/discover/parts'
import { type JobDetail, jobDetailQuery, useOpenJob, useReviewJob } from '@/features/discover/queries'
import { useTailor } from '@/features/discover/use-tailor'
import { ReferralCard } from '@/features/discover/referral-card'
import { CreditsLeft } from '@/features/plan/credits'
import { LeftToOpen, LockedNote, OpenButton } from '@/features/plan/locked'
import { isLocked, useFeature } from '@/features/plan/queries'
import { lockedTitle } from '@/features/plan/text'
import { cn } from '@/lib/cn'
import { formatPostedInline } from '@/lib/format'
import { Button } from '@/ui/button'
import { ErrorState } from '@/ui/empty-state'
import { Page } from '@/ui/page'
import { Panel, PanelHeader } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { ScoreRing } from '@/ui/score-ring'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

export const Route = createFileRoute('/_app/jobs/$id')({ component: JobPage })

function JobPage() {
  const { id } = Route.useParams()
  const job = useQuery(jobDetailQuery(id))
  const router = useRouter()

  return (
    <Page>
      <Link
        to="/jobs"
        onClick={(e) => {
          // back to the list as it was: its filters and page are in the previous address
          if (e.metaKey || e.ctrlKey || !router.history.canGoBack()) return
          e.preventDefault()
          router.history.back()
        }}
        className="inline-flex items-center gap-1.5 self-start text-[13px] text-muted hover:text-fg"
      >
        <ArrowLeft className="size-4" aria-hidden /> Back to jobs
      </Link>
      {job.isPending ? (
        <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_380px]" aria-busy aria-label="Loading">
          <Skeleton className="h-[480px] w-full" />
          <Skeleton className="h-72 w-full" />
        </div>
      ) : job.isError ? (
        <Panel>
          <ErrorState message={errorMessage(job.error)} onRetry={() => void job.refetch()} />
        </Panel>
      ) : job.data.locked ? (
        <LockedJob job={job.data} />
      ) : (
        <Loaded key={id} job={job.data} />
      )}
    </Page>
  )
}

function LockedJob({ job: j }: { job: JobDetail }) {
  const open = useOpenJob()
  const title = lockedTitle(j.kind)
  const fit = FIT[j.fitLabel] ?? FIT.LOW!
  const facts = [j.cities.join(' / '), modeLabel(j.workMode), `Posted ${formatPostedInline(j.postedAt)}`].filter(
    Boolean,
  )
  return (
    <Panel className="flex flex-col items-start gap-5 p-6">
      <div className="flex items-center gap-4">
        {j.resumeName ? <ScoreRing score={j.fit} size={68} label="Fit" /> : null}
        <div className="flex flex-col items-start gap-1.5">
          <h1 className="text-[22px] leading-tight font-bold">{title}</h1>
          <p className="text-sm text-muted">{facts.join(' · ')}</p>
          {j.resumeName ? <Pill tone={fit.tone}>{fit.label}</Pill> : null}
        </div>
      </div>
      <p className="max-w-xl text-sm text-muted">
        Open it to see the company, the full posting, how each skill compares and the link to apply. It then stays open.
      </p>
      <OpenButton
        feature="JOB_VIEWS"
        size="md"
        what={title}
        loading={open.isPending}
        onOpen={() => open.mutate(j.id)}
      />
      <LeftToOpen feature="JOB_VIEWS" noun="jobs" />
    </Panel>
  )
}

function Loaded({ job: j }: { job: JobDetail }) {
  const facts = [
    j.locations.join(' / '),
    modeLabel(j.workMode),
    yearsLabel(j.expMin, j.expMax),
    salaryLabel(j) ?? 'Salary not listed',
    `Posted ${formatPostedInline(j.postedAt)}`,
  ].filter(Boolean)

  return (
    <>
      <header className="flex flex-col gap-4">
        <div className="flex flex-col gap-1.5">
          <h1 className="text-[26px] leading-tight font-bold sm:text-[32px]">{j.title}</h1>
          <div className="flex flex-wrap items-center gap-3 text-[15px]">
            <Link to="/jobs" search={{ view: 'all', companyId: j.companyId }} className="font-medium hover:text-accent">
              {j.company}
            </Link>
            <FollowButton companyId={j.companyId} name={j.company} />
          </div>
          <p className="text-sm text-muted">{facts.join(' · ')}</p>
        </div>
        {j.open ? <Actions job={j} /> : <Pill className="self-start">This job has closed</Pill>}
      </header>

      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_380px]">
        {/* one column on a phone (referral, fit, posting, letters); on a wide screen two that fill up on their own */}
        <div className="flex flex-col gap-6 max-lg:contents">
          <div className="max-lg:order-3">
            <Description text={j.jdText} />
          </div>
          {j.open && j.resumeName ? (
            <div className="max-lg:order-4">
              <LettersPanel job={j} />
            </div>
          ) : null}
        </div>
        <div className="flex flex-col gap-6 max-lg:contents">
          {j.open && j.resumeName ? (
            <div className="max-lg:order-1">
              <ReferralCard job={j} />
            </div>
          ) : null}
          <div className="max-lg:order-2">
            <FitPanel job={j} />
          </div>
        </div>
      </div>
    </>
  )
}

function Actions({ job: j }: { job: JobDetail }) {
  const bot = useBot()
  const { pick, canPick, canTailor, tailor } = useTailor(j)

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap gap-2">
        {canTailor ? (
          <Button variant="primary" loading={pick.isPending} onClick={tailor}>
            <Wand2 /> Tailor my resume
          </Button>
        ) : null}
        {j.resumeName && canPick ? (
          <Button
            disabled={pick.isPending}
            onClick={() => pick.mutate(undefined, { onSuccess: () => toast.success('Added to your matches') })}
          >
            <Check /> Add to my matches
          </Button>
        ) : j.matchId ? (
          <Button asChild>
            <Link to="/matches" search={{ id: j.matchId }}>
              Open in matches
            </Link>
          </Button>
        ) : null}
        <SaveButton job={j} withLabel />
        <Button asChild variant="ghost">
          <a href={j.applyUrl} target="_blank" rel="noreferrer">
            Company page <ExternalLink />
          </a>
        </Button>
      </div>
      {canTailor ? <CreditsLeft feature="TAILORING" label="Tailored resumes" /> : null}
      <p className="text-[13px] text-muted">
        {!bot
          ? 'Approve it in your matches and it goes to Apply by hand with your resume and answers ready.'
          : j.botCanFill
            ? 'Once you approve it in your matches, the bot can fill in this company’s form.'
            : 'This company’s form isn’t automated: approve it and it goes to Apply by hand with your answers ready.'}
      </p>
    </div>
  )
}

function FitPanel({ job: j }: { job: JobDetail }) {
  const review = useReviewJob(j.id)
  const canAsk = useFeature('JOB_REVIEW')
  const compare = useFeature('JOB_COMPARE')
  if (!j.resumeName) {
    return (
      <Panel className="flex flex-col items-start gap-3 p-5 text-sm">
        Add a resume and confirm its skills to see how well this job fits you.
        <Button asChild size="sm" variant="primary">
          <Link to="/resumes">Add a resume</Link>
        </Button>
      </Panel>
    )
  }
  const fit = FIT[j.fitLabel] ?? FIT.LOW!
  const verdict = j.review ? FIT_VERDICT[j.review.verdict as keyof typeof FIT_VERDICT] : null

  return (
    <Panel className="flex flex-col gap-5 pb-5">
      <PanelHeader title="How it fits you" description={`Checked against ${j.resumeName}`} />
      <div className="flex items-center gap-4 px-5">
        <ScoreRing score={j.fit} size={68} label="Fit" />
        <div className="flex flex-col items-start gap-1.5">
          <Pill tone={fit.tone}>{fit.label}</Pill>
          <p className="text-[12.5px] text-muted">
            {j.review ? 'Quick score and AI review together' : 'Quick score, no AI'}
          </p>
        </div>
      </div>
      <div className="px-5">
        <Checks checks={j.checks} />
      </div>
      {j.have.length + j.missing.length ? (
        <div className="flex flex-col gap-2 px-5">
          <h4 className="text-[13px] font-medium">Skills it asks for</h4>
          <SkillChips have={j.have} missing={j.missing} />
        </div>
      ) : null}
      {isLocked(compare) ? (
        <LockedNote feature="JOB_COMPARE" className="mx-5">
          Compare side by side: each skill it asks for, beside the line of your resume that shows it.
        </LockedNote>
      ) : (
        <Button asChild size="sm" className="mx-5 self-start">
          <Link to="/jobs/$id/compare" params={{ id: j.id }}>
            <Columns2 /> Compare side by side
          </Link>
        </Button>
      )}
      {j.review ? (
        <div className="flex flex-col gap-3 border-t border-line px-5 pt-5">
          <div className="flex items-center justify-between gap-2">
            <h4 className="text-[13px] font-medium">AI review of your resume</h4>
            {verdict ? (
              <Pill tone={verdict.tone}>
                {verdict.label} <span className="font-mono tabular-nums">{j.review.score}</span>
              </Pill>
            ) : null}
          </div>
          <Points items={j.review.reasons} good />
          <Points items={j.review.gaps} />
        </div>
      ) : j.canReview && j.open ? (
        <div className="flex flex-col items-start gap-1.5 px-5">
          <Button size="sm" loading={review.isPending} onClick={() => review.mutate()}>
            <Sparkles /> {review.isPending ? 'Reading both…' : 'Have the AI read both'}
          </Button>
          <p className="text-[12.5px] text-faint">
            Reads the full posting and your resume, and lists strengths and gaps.
          </p>
        </div>
      ) : isLocked(canAsk) && j.open ? (
        <LockedNote feature="JOB_REVIEW" className="mx-5">
          Have the AI read the posting against your resume.
        </LockedNote>
      ) : null}
    </Panel>
  )
}

function Points({ items, good }: { items: string[]; good?: boolean }) {
  const Icon = good ? Check : X
  if (!items.length) return null
  return (
    <ul className="flex flex-col gap-1.5 text-[13px] text-muted" aria-label={good ? 'Strengths' : 'Gaps'}>
      {items.map((p) => (
        <li key={p} className="flex gap-2">
          <Icon className={cn('mt-0.5 size-3.5 shrink-0', good ? 'text-good' : 'text-bad')} aria-hidden />
          {p}
        </li>
      ))}
    </ul>
  )
}

function Description({ text }: { text: string }) {
  const [all, setAll] = useState(false)
  const long = text.length > 2500
  return (
    <Panel className="flex flex-col gap-3 p-5 sm:p-6">
      <h2 className="text-[17px] font-semibold">About the job</h2>
      {text ? (
        <div
          className={cn(
            'text-[14.5px] leading-relaxed break-words whitespace-pre-line text-muted',
            // on a phone the tools come after it, so a long posting starts folded
            long && !all && 'max-lg:line-clamp-[18]',
          )}
        >
          {text}
        </div>
      ) : (
        <p className="text-sm text-muted">The description is on the company page.</p>
      )}
      {long ? (
        <Button variant="link" className="self-start lg:hidden" onClick={() => setAll((v) => !v)}>
          {all ? 'Show less' : 'Show the full description'}
        </Button>
      ) : null}
    </Panel>
  )
}
