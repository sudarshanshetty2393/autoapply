import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { resumesQuery } from '@/features/resumes/queries'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { Field } from '@/ui/field'
import { Input, Textarea } from '@/ui/input'
import { Select } from '@/ui/select'
import { toast } from '@/ui/toaster'

import { useCreateWritten } from './queries'
import { type Start, STARTS } from './starts'

export function NewResume({ start, onClose }: { start: Start | null; onClose: () => void }) {
  return (
    <Dialog open={!!start} onOpenChange={(o) => !o && onClose()}>
      {start ? <Body first={start} /> : null}
    </Dialog>
  )
}

function Body({ first }: { first: Start }) {
  const navigate = useNavigate()
  const create = useCreateWritten()
  const resumes = useQuery(resumesQuery)
  // only a resume the AI has read has text to start from
  const ready = (resumes.data?.resumes ?? []).filter((r) => r.currentVersion?.extractionStatus === 'DONE')
  const [start, setStart] = useState(first)
  const [name, setName] = useState('')
  const [picked, setPicked] = useState('')
  const [source, setSource] = useState('')
  const resume = ready.find((r) => r.id === picked) ?? ready[0]
  const missing = start === 'RESUME' ? !resume : start === 'PASTE' ? !source.trim() : false

  return (
    <DialogContent
      title="Write a resume"
      description="It stays separate from your other resumes until you use it for jobs."
    >
      <form
        className="flex flex-col gap-5"
        onSubmit={(e) => {
          e.preventDefault()
          create.mutate(
            {
              name: name.trim() || (start === 'RESUME' && resume ? resume.name : 'My resume'),
              start,
              resumeId: start === 'RESUME' ? resume?.id : '',
              source: start === 'PASTE' ? source : '',
            },
            {
              onSuccess: (r) => void navigate({ to: '/writer/$id', params: { id: r.id } }),
              onError: (err) => toast.error(errorMessage(err)),
            },
          )
        }}
      >
        <fieldset className="grid gap-2 sm:grid-cols-3">
          <legend className="sr-only">Start from</legend>
          {STARTS.map((s) => (
            <label
              key={s.value}
              className={cn(
                'flex cursor-pointer flex-col gap-1 rounded-xl border p-3 transition-colors has-focus-visible:ring-2 has-focus-visible:ring-accent/40',
                start === s.value ? 'border-accent bg-accent-soft' : 'border-line hover:border-line-strong',
              )}
            >
              <input
                type="radio"
                name="start"
                className="sr-only"
                checked={start === s.value}
                onChange={() => setStart(s.value)}
              />
              <s.icon className="mb-1 size-4 text-muted" aria-hidden />
              <span className="text-sm font-medium">{s.label}</span>
              <span className="text-xs text-muted">{s.hint}</span>
            </label>
          ))}
        </fieldset>

        {start === 'RESUME' ? (
          ready.length ? (
            <Field id="writer-from" label="Resume">
              <Select
                aria-label="Resume"
                value={resume!.id}
                onChange={setPicked}
                options={ready.map((r) => ({ value: r.id, label: r.name }))}
              />
            </Field>
          ) : (
            <p className="text-sm text-muted">
              {resumes.isPending
                ? 'Looking for your resumes…'
                : 'None of your resumes has been read yet. Start from an example instead.'}
            </p>
          )
        ) : null}
        {start === 'PASTE' ? (
          <Field
            id="writer-source"
            label="LaTeX"
            hint="Common Overleaf resume templates are read; the looks come from the templates here."
          >
            <Textarea
              id="writer-source"
              rows={8}
              spellCheck={false}
              className="font-mono text-[12.5px]"
              placeholder="\documentclass{article}…"
              value={source}
              onChange={(e) => setSource(e.target.value)}
            />
          </Field>
        ) : null}
        <Field id="writer-name" label="Name" hint="Only you see it." optional>
          <Input
            id="writer-name"
            maxLength={60}
            placeholder={start === 'RESUME' && resume ? resume.name : 'My resume'}
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
        </Field>
        <Button type="submit" variant="primary" className="self-end" disabled={missing} loading={create.isPending}>
          Start writing
        </Button>
      </form>
    </DialogContent>
  )
}
