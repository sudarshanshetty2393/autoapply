import { useQuery } from '@tanstack/react-query'
import { Check, Copy, ExternalLink, MessageSquare, MoreHorizontal, PenLine, Search, Users } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { CreditsLeft } from '@/features/plan/credits'
import { LockedNote } from '@/features/plan/locked'
import { isLimited, isLocked, isUsedUp, useFeature } from '@/features/plan/queries'
import { cn } from '@/lib/cn'
import { formatDate } from '@/lib/format'
import { Button } from '@/ui/button'
import { CopyButton } from '@/ui/copy-button'
import { Textarea } from '@/ui/input'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/ui/menu'
import { Monogram } from '@/ui/monogram'
import { Pill } from '@/ui/pill'
import { Segmented } from '@/ui/segmented'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import {
  type JobDetail,
  jobDetailQuery,
  type Referral,
  type ReferralPerson,
  useAskReferral,
  useEditReferral,
  useMarkPerson,
  useRewriteReferral,
} from './queries'
import { copyNow, messageFor, NOTE_LIMIT, noteFor } from './referral-text'

/**
 * Asking for a referral: a few people at the company and what to send them. One card, the same wherever a job is open.
 * The user opens each profile and sends the text themselves; nothing is sent for them.
 */
export function ReferralCard({ job }: { job: JobDetail }) {
  const f = useFeature('REFERRALS')
  const ask = useAskReferral(job.id)
  const r = job.referral

  // people already found stay open when the plan ends
  if (isLocked(f) && !r) {
    return (
      <LockedNote feature="REFERRALS">
        Ask for a referral: people to message at {job.company}, and what to write.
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
            {r?.enough
              ? `People at ${job.company} you can ask before you apply.`
              : `Get 2 to 4 people at ${job.company} to ask, with a message ready to send.`}
          </p>
        </div>
      </div>

      {r ? <Asked job={job} r={r} /> : null}
      {r?.enough ? null : (
        <div className="flex flex-col items-start gap-2">
          {ask.isPending ? (
            <output className="text-[13px] text-muted">
              Looking for people at {job.company} and writing your message. This can take half a minute.
            </output>
          ) : null}
          <Button
            variant={r ? 'secondary' : 'primary'}
            className="max-sm:w-full"
            loading={ask.isPending}
            disabled={isUsedUp(f) || isLocked(f)}
            onClick={() => ask.mutate()}
          >
            <Search /> {r ? 'Look again' : 'Find people'}
            {isLimited(f) ? ' · uses 1' : ''}
          </Button>
          {ask.isError ? (
            <p role="alert" className="text-[13px] text-bad">
              {errorMessage(ask.error)}
            </p>
          ) : null}
        </div>
      )}
      <CreditsLeft feature="REFERRALS" />
      <LinkedInSearches job={job} />
    </section>
  )
}

function Asked({ job, r }: { job: JobDetail; r: Referral }) {
  return (
    <>
      {r.enough ? (
        <p className="rounded-xl border border-line bg-surface px-3.5 py-3 text-[13px] text-muted">
          <b className="font-semibold text-fg">Try a message first.</b> If LinkedIn doesn’t let you message them, tap
          Connect, choose “Add a note” and paste the short note.
        </p>
      ) : (
        <p className="rounded-xl border border-line bg-surface px-3.5 py-3 text-[13px] text-muted">
          <b className="font-semibold text-fg">
            {r.people.length ? 'We found only one person' : 'We couldn’t find anyone'} at {job.company}.
          </b>{' '}
          No credit was used. Your message is ready below: use a LinkedIn search to pick someone, or look again
          tomorrow.
        </p>
      )}
      {r.people.length ? (
        <ul aria-label="People to ask" className="flex flex-col gap-2.5">
          {r.people.map((p) => (
            <Person key={p.id} jobId={job.id} p={p} r={r} />
          ))}
        </ul>
      ) : r.enough ? (
        <p className="text-[13px] text-muted">Nobody is left in this list. Try the LinkedIn searches below.</p>
      ) : null}
      {/* a new text from the AI replaces what is in the boxes */}
      <Texts key={r.rewritesLeft} job={job} r={r} />
    </>
  )
}

function Person({ jobId, p, r }: { jobId: string; p: ReferralPerson; r: Referral }) {
  const mark = useMarkPerson(jobId)
  const set = (status: ReferralPerson['status']) => mark.mutate({ personId: p.id, status })
  // the link opens the profile by itself; this only puts the text on the clipboard before it does
  const copy = (link: HTMLElement, text: string, what: string) =>
    void copyNow(text, link).then((ok) =>
      ok
        ? toast.success(`${what} copied. Paste it on ${p.firstName}’s profile.`)
        : toast.error('Copy failed. Copy the text below by hand.'),
    )

  return (
    <li className="flex flex-col gap-3 rounded-xl border border-line bg-surface p-3.5">
      <div className="flex items-start gap-3">
        <Monogram name={p.name} />
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <p className="text-[14px] font-semibold break-words">{p.name}</p>
          {p.role ? <p className="text-[13px] break-words">{p.role}</p> : null}
          <p className="text-[12.5px] text-muted">{p.why}</p>
        </div>
        <DropdownMenu>
          <DropdownMenuTrigger
            aria-label={`More for ${p.name}`}
            className="-mt-1 -mr-1 grid size-9 shrink-0 place-items-center rounded-lg text-muted hover:bg-raised hover:text-fg"
          >
            <MoreHorizontal className="size-4" />
          </DropdownMenuTrigger>
          <DropdownMenuContent>
            {p.status === 'NOT_ASKED' ? null : (
              <DropdownMenuItem onSelect={() => set('NOT_ASKED')}>I haven’t asked yet</DropdownMenuItem>
            )}
            <DropdownMenuItem onSelect={() => set('WRONG')}>Not the right person</DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
      <div className="grid gap-2 @md:grid-cols-2">
        <Button asChild size="sm" variant={p.status === 'NOT_ASKED' ? 'primary' : 'secondary'} className="max-sm:h-11">
          <a
            href={p.url}
            target="_blank"
            rel="noreferrer"
            aria-label={`Copy the message and open ${p.name}’s profile`}
            onClick={(e) => copy(e.currentTarget, messageFor(p.firstName, r.message), 'Message')}
          >
            <MessageSquare /> Copy message & open
          </a>
        </Button>
        <Button asChild size="sm" className="max-sm:h-11">
          <a
            href={p.url}
            target="_blank"
            rel="noreferrer"
            aria-label={`Copy the short note and open ${p.name}’s profile`}
            onClick={(e) => copy(e.currentTarget, noteFor(p.firstName, r.note), 'Note')}
          >
            <Copy /> Copy note & open
          </a>
        </Button>
      </div>
      <div className="flex min-h-8 flex-wrap items-center gap-2 text-[12.5px] text-muted">
        {p.status === 'NOT_ASKED' ? (
          <Button size="sm" variant="ghost" onClick={() => set('ASKED')}>
            <Check /> I asked {p.firstName}
          </Button>
        ) : (
          <>
            <Pill tone={p.status === 'REPLIED' ? 'good' : 'accent'}>
              {p.status === 'REPLIED' ? 'Replied' : 'Asked'}
            </Pill>
            <span>{formatDate(p.statusAt)}</span>
            {p.status === 'ASKED' ? (
              <Button size="sm" variant="ghost" onClick={() => set('REPLIED')}>
                They replied
              </Button>
            ) : null}
          </>
        )}
      </div>
    </li>
  )
}

/** Both texts, to edit. They are kept when the user leaves the box, so the copy buttons above use their wording. */
function Texts({ job, r }: { job: JobDetail; r: Referral }) {
  const [tab, setTab] = useState('message')
  const [message, setMessage] = useState(r.message)
  const [note, setNote] = useState(r.note)
  const edit = useEditReferral(job.id)
  const rewrite = useRewriteReferral(job.id)
  const canWrite = !isLocked(useFeature('REFERRALS'))
  const isNote = tab === 'note'

  const longest = Math.max(0, ...r.people.map((p) => p.firstName.length))
  const length = note.trim().length + (longest ? `Hi , `.length + longest : 0)
  const save = () => {
    const next = { message: message.trim(), note: note.trim() }
    // an emptied box goes back to the text it had
    if (!next.message) return setMessage(r.message)
    if (!next.note) return setNote(r.note)
    if (next.message !== r.message || next.note !== r.note) edit.mutate(next)
  }

  return (
    <div className="flex flex-col gap-3 border-t border-line pt-4">
      <h4 className="text-[13.5px] font-semibold">What you’ll send</h4>
      <Segmented
        label="Which text"
        value={tab}
        onChange={setTab}
        options={[
          { value: 'message', label: 'Message' },
          { value: 'note', label: 'Short note' },
        ]}
        className="self-start"
      />
      <Textarea
        aria-label={isNote ? 'Short note, edit it as you like' : 'Message, edit it as you like'}
        className={isNote ? 'min-h-28' : 'min-h-60'}
        maxLength={isNote ? 300 : 4000}
        value={isNote ? note : message}
        onChange={(e) => (isNote ? setNote : setMessage)(e.target.value)}
        onBlur={save}
      />
      <div className="flex items-center justify-between gap-3">
        <p className="text-[12.5px] text-muted">
          {r.people.length ? '“Hi” and their first name are added for each person. ' : ''}
          {isNote ? (
            <span className={cn('tabular-nums', length > NOTE_LIMIT && 'text-bad')}>
              {length} of {NOTE_LIMIT} characters.
            </span>
          ) : null}
        </p>
        <CopyButton value={isNote ? note : message} label={isNote ? 'the note' : 'the message'} />
      </div>
      {isNote ? (
        <p className="text-[12.5px] text-muted">
          Free LinkedIn accounts can add a note to about 3 requests a month. Keep them for the people you want most, and
          connect with the others without one: once they accept, send the message.
        </p>
      ) : null}
      {canWrite ? (
        <div className="flex flex-wrap items-center gap-3">
          <Button
            size="sm"
            loading={rewrite.isPending}
            disabled={r.rewritesLeft === 0}
            onClick={() => rewrite.mutate()}
          >
            <PenLine /> Write both again
          </Button>
          <span className="text-[12.5px] text-muted">
            {r.rewritesLeft === 0
              ? 'No more for this job. You can still edit them.'
              : `${r.rewritesLeft} more for this job, no extra credit. Replaces your edits.`}
          </span>
        </div>
      ) : null}
    </div>
  )
}

function LinkedInSearches({ job }: { job: JobDetail }) {
  if (!job.people.length) return null
  return (
    <div className="flex flex-col gap-2 border-t border-line pt-4">
      <h4 className="text-[13px] font-medium text-muted">Or look yourself on LinkedIn, free</h4>
      <ul className="grid gap-2 @md:grid-cols-2">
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
    </div>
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
