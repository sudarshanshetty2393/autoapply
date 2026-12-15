import { useQuery } from '@tanstack/react-query'
import { ExternalLink, FileText, FileUp, Lock } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { cn } from '@/lib/cn'
import { formatDate } from '@/lib/format'
import { Button } from '@/ui/button'
import { ChipInput } from '@/ui/chip-input'
import { SheetContent } from '@/ui/dialog'
import { Dropzone } from '@/ui/dropzone'
import { ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Pill } from '@/ui/pill'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { fileSize, ROLE_TAGS } from './options'
import {
  isBuilding,
  isExtracting,
  MAX_RESUME_BYTES,
  type ResumeDetail,
  resumeQuery,
  useConfirmResume,
  useConfirmSkills,
  useReplaceFile,
  useUpdateResume,
} from './queries'
import { AtsSection } from './ats-report'
import { LockMeter } from './resume-card'
import { SkillPicker } from './skill-picker'
import { usePickedSkills } from './use-picked-skills'

const VERSION_TONE = { CONFIRMED: 'good', DRAFT: 'amber', SUPERSEDED: 'neutral' } as const
const VERSION_LABEL = { CONFIRMED: 'In use', DRAFT: 'Draft', SUPERSEDED: 'Old' } as const

export function ResumeDrawer({ id }: { id: string }) {
  const resume = useQuery({
    ...resumeQuery(id),
    refetchInterval: (q) => (isExtracting(q.state.data) || isBuilding(q.state.data) ? 1500 : false),
  })
  const r = resume.data

  return (
    <SheetContent
      title={r?.name ?? 'Resume'}
      description={r ? `${r.versions.length} version${r.versions.length === 1 ? '' : 's'}` : undefined}
    >
      {resume.isPending ? (
        <Skeleton className="h-96 w-full" />
      ) : resume.isError ? (
        <ErrorState message={errorMessage(resume.error)} onRetry={() => void resume.refetch()} />
      ) : r ? (
        // keyed by version so the forms start fresh when a new version is confirmed
        <div key={r.currentVersion?.id ?? 'draft'} className="flex flex-col gap-8">
          <LockMeter resume={r} />
          {r.draftVersion ? <DraftBanner r={r} /> : null}
          {r.state === 'CONFIRMED' ? <AtsSection r={r} /> : null}
          <Details r={r} />
          {r.state === 'CONFIRMED' ? <Skills r={r} /> : null}
          <Versions r={r} />
          <Replace r={r} />
        </div>
      ) : null}
    </SheetContent>
  )
}

function DraftBanner({ r }: { r: ResumeDetail }) {
  const confirm = useConfirmResume()
  const v = r.draftVersion
  if (!v) return null
  return (
    <section className="flex flex-col gap-3 rounded-xl border border-amber/30 bg-amber-soft/50 p-4">
      <div className="flex items-start gap-3">
        <FileText className="mt-0.5 size-5 shrink-0 text-amber" aria-hidden />
        <div className="min-w-0 flex-1 text-sm">
          <p className="font-medium">
            {r.state === 'DRAFT' ? 'Confirm this file to start using it' : 'A new file is waiting to be confirmed'}
          </p>
          <p className="truncate text-[13px] text-muted">
            {isBuilding(r)
              ? 'Building the PDF…'
              : v.extractionStatus === 'FAILED'
                ? (v.extractionError ?? 'Building the PDF failed')
                : `${v.fileName} · ${fileSize(v.sizeBytes)}`}
          </p>
        </div>
        {v.ats ? (
          <span className="shrink-0 text-right text-[13px]">
            <span className="block font-semibold tabular-nums">ATS {v.ats.score}</span>
            {r.currentVersion?.ats ? (
              <span className="text-xs text-muted">in use: {r.currentVersion.ats.score}</span>
            ) : null}
          </span>
        ) : null}
      </div>
      <p className="flex gap-2 text-[13px] text-muted">
        <Lock className="mt-0.5 size-3.5 shrink-0" aria-hidden />
        Confirming makes it the file every application sends, reads its skills, and locks the resume for a day.
      </p>
      <div className="flex flex-wrap gap-2">
        <Button
          variant="primary"
          size="sm"
          disabled={isBuilding(r) || v.extractionStatus === 'FAILED'}
          loading={confirm.isPending}
          onClick={() =>
            confirm.mutate(r.id, {
              onSuccess: () => toast.success('Confirmed', { description: 'Reading the skills now.' }),
              onError: (e) => toast.error(errorMessage(e)),
            })
          }
        >
          Confirm v{v.versionNo}
        </Button>
        {isBuilding(r) || v.extractionStatus === 'FAILED' ? null : (
          <Button asChild variant="secondary" size="sm">
            <a href={v.viewUrl} target="_blank" rel="noreferrer">
              View it <ExternalLink />
            </a>
          </Button>
        )}
      </div>
    </section>
  )
}

function Details({ r }: { r: ResumeDetail }) {
  const update = useUpdateResume()
  const [name, setName] = useState(r.name)
  const [tags, setTags] = useState(r.roleTags)
  const locked = r.lockState === 'LOCKED'
  const changed = name.trim() !== r.name || tags.join() !== r.roleTags.join()

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault()
        update.mutate(
          { id: r.id, name: name.trim(), roleTags: locked ? undefined : tags },
          { onSuccess: () => toast.success('Saved'), onError: (err) => toast.error(errorMessage(err)) },
        )
      }}
    >
      <h3 className="text-sm font-semibold">Details</h3>
      <Field id="r-name" label="Name">
        <Input id="r-name" value={name} maxLength={60} onChange={(e) => setName(e.target.value)} />
      </Field>
      <Field
        id="r-tags"
        label="Roles this resume is for"
        hint={locked ? 'Roles can change once the lock ends.' : 'Used to pick the right resume for each job.'}
      >
        <ChipInput
          id="r-tags"
          value={tags}
          onChange={setTags}
          suggestions={ROLE_TAGS}
          placeholder={locked ? '' : 'Type or pick'}
          max={10}
          disabled={locked}
        />
      </Field>
      <Button
        type="submit"
        variant="secondary"
        size="sm"
        className="self-start"
        disabled={!changed || !name.trim()}
        loading={update.isPending}
      >
        Save details
      </Button>
    </form>
  )
}

function Skills({ r }: { r: ResumeDetail }) {
  const save = useConfirmSkills()
  const suggested = r.currentVersion?.suggestedSkills ?? []
  const [picked, setPicked] = usePickedSkills(r.skills, suggested)
  const changed = !r.skillsConfirmedAt || [...picked].sort().join() !== [...r.skills].sort().join()

  if (isExtracting(r))
    return (
      <section
        className="flex items-center gap-3 rounded-xl border border-line px-4 py-5 text-sm text-muted"
        aria-live="polite"
      >
        <span className="size-4 animate-spin rounded-full border-2 border-line border-t-accent" aria-hidden />
        Reading the skills in this file…
      </section>
    )

  return (
    <section className="flex flex-col gap-4">
      <div className="flex flex-col gap-1">
        <h3 className="text-sm font-semibold">Skills</h3>
        <p className="text-[13px] text-muted">
          {r.currentVersion?.extractionStatus === 'FAILED'
            ? "This PDF's text couldn't be read. Add the skills by hand."
            : 'Only the skills you keep are used to score jobs for this resume.'}
        </p>
      </div>
      <SkillPicker suggested={suggested} picked={picked} onChange={setPicked} />
      <Button
        variant="secondary"
        size="sm"
        className="self-start"
        disabled={!changed || picked.length === 0}
        loading={save.isPending}
        onClick={() =>
          save.mutate(
            { id: r.id, skills: picked },
            {
              onSuccess: () => toast.success(`${picked.length} skills saved`),
              onError: (e) => toast.error(errorMessage(e)),
            },
          )
        }
      >
        Save {picked.length} skills
      </Button>
    </section>
  )
}

function Versions({ r }: { r: ResumeDetail }) {
  return (
    <section className="flex flex-col gap-3">
      <h3 className="text-sm font-semibold">Versions</h3>
      <ol className="flex flex-col divide-y divide-line rounded-xl border border-line">
        {[...r.versions].reverse().map((v) => (
          <li key={v.id} className="flex items-center gap-3 px-4 py-3 text-[13px]">
            <span className="w-7 font-mono text-xs text-faint">v{v.versionNo}</span>
            <div className="flex min-w-0 flex-1 flex-col">
              <span className={cn('truncate', v.status === 'SUPERSEDED' && 'text-muted')}>{v.fileName}</span>
              <span className="text-xs text-faint">
                {fileSize(v.sizeBytes)} · {formatDate(v.confirmedAt ?? v.createdAt)}
              </span>
            </div>
            <Pill tone={VERSION_TONE[v.status]}>{VERSION_LABEL[v.status]}</Pill>
            <Button asChild variant="ghost" size="icon-sm">
              <a href={v.viewUrl} target="_blank" rel="noreferrer" aria-label={`View version ${v.versionNo}`}>
                <ExternalLink />
              </a>
            </Button>
          </li>
        ))}
      </ol>
      <p className="text-xs text-faint">Old versions are kept so you can see exactly what each application sent.</p>
    </section>
  )
}

function Replace({ r }: { r: ResumeDetail }) {
  const replace = useReplaceFile()
  const locked = r.lockState === 'LOCKED'

  return (
    <section className="flex flex-col gap-3">
      <h3 className="flex items-center gap-2 text-sm font-semibold">
        <FileUp className="size-4 text-muted" aria-hidden /> Upload a new version
      </h3>
      {locked ? (
        <p className="flex gap-2 rounded-xl border border-dashed border-line px-4 py-5 text-[13px] text-muted">
          <Lock className="mt-0.5 size-4 shrink-0 text-amber" aria-hidden />
          You can upload a new version once the lock ends. Locking stops a resume from changing while applications that
          use it are in flight.
        </p>
      ) : replace.isPending ? (
        <Skeleton className="h-28 rounded-xl" />
      ) : (
        <Dropzone
          maxBytes={MAX_RESUME_BYTES}
          title={r.draftVersion ? 'Drop a PDF to replace the draft' : 'Drop the updated PDF here'}
          hint={
            r.state === 'CONFIRMED'
              ? `v${r.currentVersion?.versionNo ?? 1} stays in use until you confirm the new one.`
              : 'Replaces the draft.'
          }
          onFile={(file) =>
            replace.mutate(
              { id: r.id, file },
              {
                onSuccess: () => toast.success('Uploaded', { description: 'Confirm it to start using it.' }),
                onError: (e) => toast.error(errorMessage(e)),
              },
            )
          }
          onReject={(m) => toast.error(m)}
        />
      )}
    </section>
  )
}
