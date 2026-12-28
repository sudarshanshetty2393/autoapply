import { useQuery } from '@tanstack/react-query'
import { ExternalLink, Mail, PenLine, Users } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { LockedNote, NextPlan } from '@/features/plan/locked'
import { isLocked, NO_LIMIT, useFeature } from '@/features/plan/queries'
import { Button } from '@/ui/button'
import { CopyButton } from '@/ui/copy-button'
import { Field } from '@/ui/field'
import { Input, Textarea } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { Segmented } from '@/ui/segmented'
import { Skeleton } from '@/ui/skeleton'

import { gmailLink } from './labels'
import { type Draft, type DraftKind, type JobDetail, jobDetailQuery, useDraft } from './queries'

const REFERRAL = [
  { value: 'LINKEDIN_NOTE', label: 'LinkedIn note' },
  { value: 'REFERRAL_EMAIL', label: 'Message' },
  { value: 'RECRUITER_EMAIL', label: 'Recruiter' },
]
const LETTERS = [
  { value: 'COVER_LETTER', label: 'Cover letter' },
  { value: 'WHY_ROLE', label: '“Why this role?”' },
]
const NOTE_LIMIT = 300

/**
 * Asking for a referral: who to look for at the company and what to write. One card, the same wherever a job is open.
 * The links open LinkedIn as the user; nothing is sent for them.
 */
export function ReferralCard({ job }: { job: JobDetail }) {
  const [writing, setWriting] = useState(false)
  const locked = isLocked(useFeature('REFERRALS'))
  if (locked) {
    return (
      <LockedNote feature="REFERRALS">
        Ask for a referral: who to message at {job.company}, and what to write.
      </LockedNote>
    )
  }
  return (
    <section
      aria-labelledby={`referral-${job.id}`}
      className="@container flex flex-col gap-4 rounded-panel border border-accent/40 bg-accent-soft/50 p-4 sm:p-5"
    >
      <div className="flex items-start gap-3">
        <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-accent text-accent-ink">
          <Users className="size-5" aria-hidden />
        </span>
        <div className="flex min-w-0 flex-col gap-0.5">
          <h3 id={`referral-${job.id}`} className="text-[15px] leading-snug font-semibold">
            Ask for a referral
          </h3>
          <p className="text-[13px] text-muted">
            Find someone at {job.company} on LinkedIn and message them before you apply.
          </p>
        </div>
      </div>
      <ul aria-label="Who to ask, on LinkedIn" className="grid gap-2 @md:grid-cols-2">
        {job.people.map((p) => (
          <li key={p.label}>
            <a
              href={p.url}
              target="_blank"
              rel="noreferrer"
              title={p.why}
              className="flex h-11 items-center gap-2 rounded-xl border border-line bg-surface px-3.5 text-[13.5px] font-medium transition-colors hover:border-line-strong hover:bg-raised"
            >
              <span className="min-w-0 flex-1 truncate">{p.label}</span>
              <ExternalLink className="size-3.5 shrink-0 text-faint" aria-label="Opens LinkedIn" />
            </a>
          </li>
        ))}
      </ul>
      {writing ? (
        <div className="border-t border-line pt-4">
          <Writer job={job} options={REFERRAL} withPerson />
        </div>
      ) : (
        <Button variant="primary" className="self-start max-sm:w-full" onClick={() => setWriting(true)}>
          <PenLine /> Write my message
        </Button>
      )}
    </section>
  )
}

/** The referral card for a job known only by its id (a match, a job to apply to by hand). */
export function JobReferral({ jobId }: { jobId: string }) {
  const job = useQuery(jobDetailQuery(jobId))
  if (job.isPending) return <Skeleton className="h-52 w-full rounded-panel" />
  if (job.isError) {
    return (
      <p className="rounded-xl border border-line bg-surface px-3.5 py-3 text-[13px] text-muted">
        Referral help couldn't be loaded.{' '}
        <button type="button" className="text-accent underline" onClick={() => void job.refetch()}>
          Try again
        </button>
      </p>
    )
  }
  const j = job.data
  return !j.locked && j.open && j.resumeName ? <ReferralCard job={j} /> : null
}

export function LettersPanel({ job }: { job: JobDetail }) {
  if (isLocked(useFeature('MESSAGES')))
    return <LockedNote feature="MESSAGES">Cover letters and answers, written from your resume for this job.</LockedNote>
  return (
    <Panel className="flex flex-col gap-5 pb-5">
      <PanelHeader title="Cover letter and answers" description="Written from your resume, for this job." />
      <div className="px-5">
        <Writer job={job} options={LETTERS} />
      </div>
    </Panel>
  )
}

function Writer({
  job,
  options,
  withPerson,
}: {
  job: JobDetail
  options: { value: string; label: string }[]
  withPerson?: boolean
}) {
  const [kind, setKind] = useState(options[0]!.value)
  const [person, setPerson] = useState('')
  // each kind keeps its own text, so switching between them loses nothing
  const [drafts, setDrafts] = useState<Record<string, Draft>>({})
  const write = useDraft(job.id)
  const draft = drafts[kind]
  const isNote = kind === 'LINKEDIN_NOTE'
  const id = `draft-${options[0]!.value.toLowerCase()}`

  return (
    <div className="flex flex-col gap-4">
      <Segmented
        label="What to write"
        value={kind}
        onChange={(v) => {
          setKind(v)
          if (!write.isPending) write.reset() // resetting one being written would lose it
        }}
        options={options}
        className="self-start"
      />
      {withPerson ? (
        <Field id={`${id}-person`} label="Who is it to?" optional>
          <Input
            id={`${id}-person`}
            value={person}
            maxLength={60}
            placeholder="Their first name"
            onChange={(e) => setPerson(e.target.value)}
          />
        </Field>
      ) : null}
      {draft ? (
        <div className="flex flex-col gap-2">
          {draft.subject ? <p className="text-[13px] text-muted">Subject: {draft.subject}</p> : null}
          <Textarea
            aria-label="Draft, edit it as you like"
            className={isNote ? 'min-h-32' : 'min-h-64'}
            value={draft.body}
            onChange={(e) => setDrafts((d) => ({ ...d, [kind]: { ...draft, body: e.target.value } }))}
          />
          <div className="flex items-center gap-2">
            {isNote ? (
              <span className={draft.body.length > NOTE_LIMIT ? 'text-[12.5px] text-bad' : 'text-[12.5px] text-faint'}>
                {draft.body.length} of {NOTE_LIMIT} characters
              </span>
            ) : null}
            <span className="flex-1" />
            <CopyButton value={draft.body} label="the text" />
            {kind.endsWith('_EMAIL') ? (
              <Button asChild size="sm">
                <a href={gmailLink(draft.subject, draft.body)} target="_blank" rel="noreferrer">
                  <Mail /> Open in Gmail
                </a>
              </Button>
            ) : null}
          </div>
          {draft.removed.length ? (
            <p className="rounded-lg border border-line bg-raised/50 px-3 py-2 text-[12.5px] text-muted">
              Left out because your resume doesn’t say it: {draft.removed.map((r) => `“${r}”`).join(' ')}
            </p>
          ) : null}
        </div>
      ) : null}
      {write.isError ? (
        <p role="alert" className="text-[13px] text-bad">
          {errorMessage(write.error)}
        </p>
      ) : null}
      <div className="flex flex-wrap items-center gap-3">
        <Button
          variant={draft ? 'secondary' : 'primary'}
          loading={write.isPending}
          disabled={job.draftsLeft === 0 && job.draftTries === 0}
          onClick={() =>
            write.mutate(
              { kind: kind as DraftKind, person: person.trim() },
              { onSuccess: (d) => setDrafts((all) => ({ ...all, [kind]: d })) },
            )
          }
        >
          <PenLine /> {draft ? 'Write it again' : 'Write it'}
        </Button>
        <span className="text-[12.5px] text-faint">
          <DraftsLeft job={job} />
        </span>
      </div>
    </div>
  )
}

function DraftsLeft({ job }: { job: JobDetail }) {
  if (job.draftsLeft === NO_LIMIT) return null
  if (job.draftTries > 0)
    return (
      <>
        {job.draftTries} more for this job at no extra cost · {job.draftsLeft} jobs left this month
      </>
    )
  if (job.draftsLeft === 0)
    return (
      <>
        This month’s messages are used. <NextPlan feature="MESSAGES" />
      </>
    )
  return <>Uses 1 of the {job.draftsLeft} jobs you can still write for this month</>
}
