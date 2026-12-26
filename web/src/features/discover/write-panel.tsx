import { ExternalLink, Mail, PenLine } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { Button } from '@/ui/button'
import { CopyButton } from '@/ui/copy-button'
import { Field } from '@/ui/field'
import { Input, Textarea } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { Segmented } from '@/ui/segmented'

import { gmailLink } from './labels'
import { type Draft, type DraftKind, type JobDetail, useDraft } from './queries'

const REFERRAL = [
  { value: 'LINKEDIN_NOTE', label: 'LinkedIn note' },
  { value: 'REFERRAL_EMAIL', label: 'Message or email' },
  { value: 'RECRUITER_EMAIL', label: 'To a recruiter' },
]
const LETTERS = [
  { value: 'COVER_LETTER', label: 'Cover letter' },
  { value: 'WHY_ROLE', label: '“Why this role?”' },
]
const NOTE_LIMIT = 300

/** Who to ask at the company and what to write. The searches open LinkedIn as the user; nothing is sent for them. */
export function ReferralPanel({ job }: { job: JobDetail }) {
  return (
    <Panel className="flex flex-col gap-5 pb-5">
      <PanelHeader
        title="Ask for a referral"
        description="Find someone on LinkedIn, then send them a short message. You send it yourself."
      />
      <ul className="flex flex-col divide-y divide-line border-y border-line">
        {job.people.map((p) => (
          <li key={p.label}>
            <a
              href={p.url}
              target="_blank"
              rel="noreferrer"
              className="flex items-center gap-3 px-5 py-3 transition-colors hover:bg-raised/50"
            >
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="text-sm font-medium">{p.label}</span>
                <span className="text-[12.5px] text-muted">{p.why}</span>
              </span>
              <ExternalLink className="size-4 shrink-0 text-faint" aria-label="Opens LinkedIn" />
            </a>
          </li>
        ))}
      </ul>
      <Writer job={job} options={REFERRAL} withPerson />
    </Panel>
  )
}

export function LettersPanel({ job }: { job: JobDetail }) {
  return (
    <Panel className="flex flex-col gap-5 pb-5">
      <PanelHeader title="Cover letter and answers" description="Written from your resume, for this job." />
      <Writer job={job} options={LETTERS} />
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
    <div className="flex flex-col gap-4 px-5">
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
          disabled={job.draftsLeft === 0}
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
          {job.draftsLeft === 0 ? 'Today’s drafts are used; more tomorrow' : `${job.draftsLeft} drafts left today`}
        </span>
      </div>
    </div>
  )
}
