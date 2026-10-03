import { useQuery } from '@tanstack/react-query'
import { CheckCircle2, ExternalLink, FileText, Lock, Search, X } from 'lucide-react'
import { useMemo, useState } from 'react'

import { errorMessage } from '@/api/client'
import {
  isExtracting,
  MAX_RESUME_BYTES,
  type Resume,
  resumesQuery,
  skillSearchQuery,
  useConfirmResume,
  useConfirmSkills,
  useUploadResume,
} from '@/features/resumes/queries'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { ChipInput } from '@/ui/chip-input'
import { Dropzone } from '@/ui/dropzone'
import { ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Panel } from '@/ui/panel'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { StepActions } from './step-actions'

const ROLE_TAGS = ['Backend', 'Frontend', 'Full Stack', 'SDE-1', 'SDE-2', 'Platform', 'Data', 'DevOps', 'Mobile']

/** The resume this step works on: the first one not fully set up, else the first one. */
const working = (list: Resume[]) => list.find((r) => r.state === 'DRAFT' || !r.skillsConfirmedAt) ?? list[0]

export function ResumeStep({ onDone, onBack }: { onDone: () => void; onBack?: () => void }) {
  const resumes = useQuery({
    ...resumesQuery,
    // keep checking while the worker reads a confirmed PDF
    refetchInterval: (q) => (q.state.data?.resumes.some((r) => isExtracting(r)) ? 1500 : false),
  })

  if (resumes.isPending) return <Skeleton className="h-64 w-full rounded-panel" />
  if (resumes.isError)
    return <ErrorState message={errorMessage(resumes.error)} onRetry={() => void resumes.refetch()} />

  const r = working(resumes.data.resumes)

  if (!r) return <Upload onBack={onBack} />
  if (r.state === 'DRAFT') return <ConfirmDraft resume={r} onBack={onBack} />
  if (isExtracting(r)) return <Reading resume={r} />
  if (!r.skillsConfirmedAt) return <PickSkills resume={r} onDone={onDone} onBack={onBack} />
  return <ReadyResume resume={r} onDone={onDone} onBack={onBack} />
}

function Upload({ onBack }: { onBack?: () => void }) {
  const upload = useUploadResume()
  const [file, setFile] = useState<File | null>(null)
  const [name, setName] = useState('')
  const [tags, setTags] = useState<string[]>([])

  const submit = () => {
    if (!file) return
    upload.mutate(
      { file, name: name.trim() || 'My resume', roleTags: tags },
      { onError: (err) => toast.error(errorMessage(err)) },
    )
  }

  return (
    <div className="flex flex-col gap-6">
      {file ? (
        <Panel className="flex items-center gap-4 p-4">
          <div className="grid size-11 place-items-center rounded-xl bg-accent-soft text-accent">
            <FileText className="size-5" aria-hidden />
          </div>
          <div className="min-w-0 flex-1">
            <p className="truncate font-medium">{file.name}</p>
            <p className="text-[13px] text-muted">{(file.size / 1024).toFixed(0)} KB · PDF</p>
          </div>
          <Button variant="ghost" size="icon-sm" onClick={() => setFile(null)} aria-label="Choose another file">
            <X />
          </Button>
        </Panel>
      ) : (
        <Dropzone
          maxBytes={MAX_RESUME_BYTES}
          hint="PDF, up to 2 MB. You can keep up to five resumes for different roles."
          onFile={(f) => {
            setFile(f)
            if (!name)
              setName(
                f.name
                  .replace(/\.pdf$/i, '')
                  .replace(/[_-]+/g, ' ')
                  .slice(0, 60),
              )
          }}
          onReject={(m) => toast.error(m)}
        />
      )}

      <div className="grid gap-5 sm:grid-cols-2">
        <Field id="resumeName" label="Name" hint="Just for you, e.g. Backend – Go">
          <Input id="resumeName" value={name} maxLength={60} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field id="roleTags" label="Roles this resume is for" hint="Used to pick the right resume for each job.">
          <ChipInput
            id="roleTags"
            value={tags}
            onChange={setTags}
            suggestions={ROLE_TAGS}
            placeholder="Type or pick"
            max={10}
          />
        </Field>
      </div>

      <StepActions
        type="button"
        onBack={onBack}
        continueLabel="Upload"
        disabled={!file}
        loading={upload.isPending}
        onContinue={submit}
      />
    </div>
  )
}

function ConfirmDraft({ resume, onBack }: { resume: Resume; onBack?: () => void }) {
  const confirm = useConfirmResume()
  const v = resume.draftVersion

  return (
    <div className="flex flex-col gap-6">
      <Panel className="flex flex-col gap-4 p-5">
        <div className="flex items-start gap-4">
          <div className="grid size-11 shrink-0 place-items-center rounded-xl bg-accent-soft text-accent">
            <FileText className="size-5" aria-hidden />
          </div>
          <div className="min-w-0 flex-1">
            <p className="font-medium">{resume.name}</p>
            <p className="truncate text-[13px] text-muted">
              {v?.fileName} · {v ? `${(v.sizeBytes / 1024).toFixed(0)} KB` : ''}
            </p>
          </div>
          {v ? (
            <Button asChild variant="ghost" size="sm">
              <a href={v.viewUrl} target="_blank" rel="noreferrer">
                Open <ExternalLink />
              </a>
            </Button>
          ) : null}
        </div>
        <div className="flex gap-3 rounded-xl bg-raised px-4 py-3 text-[13.5px] text-muted">
          <Lock className="mt-0.5 size-4 shrink-0 text-amber" aria-hidden />
          <p>
            Confirming makes this the file every application uses, and locks the slot for a day: you can still view it
            and change its skills, but not replace or delete it until the lock ends.
          </p>
        </div>
      </Panel>
      <StepActions
        type="button"
        onBack={onBack}
        continueLabel="Confirm resume"
        loading={confirm.isPending}
        onContinue={() => confirm.mutate(resume.id, { onError: (err) => toast.error(errorMessage(err)) })}
      />
    </div>
  )
}

function Reading({ resume }: { resume: Resume }) {
  return (
    <Panel className="flex flex-col items-center gap-5 px-6 py-12 text-center" aria-live="polite">
      <div className="relative grid size-16 place-items-center">
        <span className="absolute inset-0 animate-spin rounded-full border-2 border-line border-t-accent [animation-duration:1.4s]" />
        <FileText className="size-6 text-accent" aria-hidden />
      </div>
      <div className="flex flex-col gap-1">
        <p className="font-display text-lg font-semibold">Reading {resume.name}</p>
        <p className="text-sm text-muted">Finding the skills it mentions. This takes a few seconds.</p>
      </div>
    </Panel>
  )
}

function PickSkills({ resume, onDone, onBack }: { resume: Resume; onDone: () => void; onBack?: () => void }) {
  const save = useConfirmSkills()
  const suggested = useMemo(() => resume.currentVersion?.suggestedSkills ?? [], [resume])
  // this screen appears once reading has finished, so the suggestions are already here
  const [picked, setPicked] = useState<string[]>(() => (resume.skills.length ? resume.skills : suggested))
  const failed = resume.currentVersion?.extractionStatus === 'FAILED'

  const toggle = (s: string) => setPicked((p) => (p.includes(s) ? p.filter((x) => x !== s) : [...p, s]))

  return (
    <div className="flex flex-col gap-6">
      {failed ? (
        <p className="rounded-xl border border-amber/35 bg-amber-soft px-4 py-3 text-sm">
          The text in this PDF couldn't be read (it may be a scanned image). Add your skills by hand below.
        </p>
      ) : (
        <p className="flex items-center gap-2 text-sm text-muted">
          <CheckCircle2 className="size-4 text-good" aria-hidden />
          Found {suggested.length} skills in {resume.name}. Keep the ones you'd want to be matched on.
        </p>
      )}

      <fieldset className="flex flex-wrap gap-2">
        <legend className="sr-only">Skills</legend>
        {[...new Set([...suggested, ...picked])].map((s) => {
          const on = picked.includes(s)
          return (
            <button
              key={s}
              type="button"
              aria-pressed={on}
              onClick={() => toggle(s)}
              className={cn(
                'rounded-lg border px-3 py-1.5 text-[13.5px] transition-colors',
                on
                  ? 'border-accent/45 bg-accent-soft text-fg'
                  : 'border-dashed border-line text-faint line-through decoration-faint/60',
              )}
            >
              {s}
            </button>
          )
        })}
      </fieldset>

      <SkillSearch onAdd={(s) => setPicked((p) => (p.includes(s) ? p : [...p, s]))} exclude={picked} />

      <StepActions
        type="button"
        onBack={onBack}
        continueLabel={`Confirm ${picked.length} skills`}
        disabled={picked.length === 0}
        loading={save.isPending}
        onContinue={() =>
          save.mutate(
            { id: resume.id, skills: picked },
            {
              onSuccess: () => {
                toast.success('Skills saved')
                onDone()
              },
              onError: (err) => toast.error(errorMessage(err)),
            },
          )
        }
      />
    </div>
  )
}

function SkillSearch({ onAdd, exclude }: { onAdd: (s: string) => void; exclude: string[] }) {
  const [q, setQ] = useState('')
  const results = useQuery(skillSearchQuery(q))
  const found = (results.data ?? []).filter((s) => !exclude.includes(s.name))

  return (
    <div className="flex flex-col gap-2">
      <div className="relative">
        <Search className="pointer-events-none absolute top-3 left-3 size-4 text-faint" aria-hidden />
        <Input
          aria-label="Add a skill"
          placeholder="Add a skill: Kafka, Spring Boot…"
          className="pl-9"
          value={q}
          onChange={(e) => setQ(e.target.value)}
        />
      </div>
      {q && found.length ? (
        <div className="flex flex-wrap gap-1.5">
          {found.map((s) => (
            <button
              key={s.name}
              type="button"
              onClick={() => {
                onAdd(s.name)
                setQ('')
              }}
              className="rounded-md border border-line bg-surface px-2.5 py-1 text-[13px] hover:border-accent/50"
            >
              {s.name} <span className="text-xs text-faint">{s.category}</span>
            </button>
          ))}
        </div>
      ) : null}
    </div>
  )
}

function ReadyResume({ resume, onDone, onBack }: { resume: Resume; onDone: () => void; onBack?: () => void }) {
  return (
    <div className="flex flex-col gap-6">
      <Panel className="flex flex-col gap-4 p-5">
        <div className="flex items-center gap-3">
          <CheckCircle2 className="size-5 text-good" aria-hidden />
          <p className="font-medium">{resume.name} is ready</p>
        </div>
        <div className="flex flex-wrap gap-1.5">
          {resume.skills.map((s) => (
            <span key={s} className="rounded-md bg-raised px-2 py-0.5 text-[13px]">
              {s}
            </span>
          ))}
        </div>
        <p className="text-[13px] text-muted">Add resumes for other roles any time from Resumes.</p>
      </Panel>
      <StepActions type="button" onBack={onBack} onContinue={onDone} />
    </div>
  )
}
