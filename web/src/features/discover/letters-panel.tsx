import { PenLine } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { CreditsLeft } from '@/features/plan/credits'
import { LockedNote } from '@/features/plan/locked'
import { isLocked, NO_LIMIT, useFeature } from '@/features/plan/queries'
import { Button } from '@/ui/button'
import { CopyButton } from '@/ui/copy-button'
import { Textarea } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { Segmented } from '@/ui/segmented'

import { type Draft, type DraftKind, type JobDetail, useDraft } from './queries'

const KINDS: { value: DraftKind; label: string }[] = [
  { value: 'COVER_LETTER', label: 'Cover letter' },
  { value: 'WHY_ROLE', label: '“Why this role?”' },
]

export function LettersPanel({ job }: { job: JobDetail }) {
  const locked = isLocked(useFeature('MESSAGES'))
  const [kind, setKind] = useState<string>(KINDS[0]!.value)
  // each kind keeps its own text, so switching between them loses nothing
  const [drafts, setDrafts] = useState<Record<string, Draft>>({})
  const write = useDraft(job.id)
  const draft = drafts[kind]
  if (locked)
    return <LockedNote feature="MESSAGES">Cover letters and answers, written from your resume for this job.</LockedNote>

  return (
    <Panel className="flex flex-col gap-5 pb-5">
      <PanelHeader title="Cover letter and answers" description="Written from your resume, for this job." />
      <div className="flex flex-col gap-4 px-5">
        <Segmented
          label="What to write"
          value={kind}
          onChange={(v) => {
            setKind(v)
            if (!write.isPending) write.reset() // resetting one being written would lose it
          }}
          options={KINDS}
          className="self-start"
        />
        {draft ? (
          <div className="flex flex-col gap-2">
            {draft.subject ? <p className="text-[13px] text-muted">Subject: {draft.subject}</p> : null}
            <Textarea
              aria-label="Draft, edit it as you like"
              className="min-h-64"
              value={draft.body}
              onChange={(e) => setDrafts((d) => ({ ...d, [kind]: { ...draft, body: e.target.value } }))}
            />
            <CopyButton value={draft.body} label="the text" className="self-end" />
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
                { kind: kind as DraftKind },
                { onSuccess: (d) => setDrafts((all) => ({ ...all, [kind]: d })) },
              )
            }
          >
            <PenLine /> {draft ? 'Write it again' : 'Write it'}
            {job.draftsLeft !== NO_LIMIT && job.draftTries === 0 ? ' · uses 1' : ''}
          </Button>
          {job.draftsLeft !== NO_LIMIT && job.draftTries > 0 ? (
            <span className="text-[12.5px] text-muted">{job.draftTries} more for this job, no extra credit</span>
          ) : null}
        </div>
        <CreditsLeft feature="MESSAGES" />
      </div>
    </Panel>
  )
}
