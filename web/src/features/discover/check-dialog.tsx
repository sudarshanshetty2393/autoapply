import { CreditsLeft } from '@/features/plan/credits'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'

import { ApiError, errorMessage } from '@/api/client'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { Field } from '@/ui/field'
import { Input, Textarea } from '@/ui/input'
import { Pill } from '@/ui/pill'
import { ScoreRing } from '@/ui/score-ring'

import { FIT } from './labels'
import { Checks, SkillChips } from './parts'
import { useCheckJob } from './queries'

/** Check a job found anywhere: a link opens our page for it when we have the job, else its text is scored. */
export function CheckDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (o: boolean) => void }) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      {open ? <Body onClose={() => onOpenChange(false)} /> : null}
    </Dialog>
  )
}

function Body({ onClose }: { onClose: () => void }) {
  const navigate = useNavigate()
  const check = useCheckJob()
  const [url, setUrl] = useState('')
  const [title, setTitle] = useState('')
  const [text, setText] = useState('')
  const [needText, setNeedText] = useState(false)
  const result = check.data && !check.data.jobId ? check.data : null

  const submit = () =>
    check.mutate(
      { url: url.trim(), title: title.trim(), text: text.trim() },
      {
        onSuccess: (r) => {
          if (!r.jobId) return
          onClose()
          void navigate({ to: '/jobs/$id', params: { id: r.jobId } })
        },
        onError: (err) => setNeedText(err instanceof ApiError && err.status === 404),
      },
    )

  if (result) {
    const fit = FIT[result.fitLabel] ?? FIT.LOW!
    return (
      <DialogContent title="How this job fits" description={`Checked against ${result.resumeName}. Nothing was saved.`}>
        <div className="flex items-center gap-4">
          <ScoreRing score={result.fit} size={68} label="Fit" />
          <div className="flex flex-col items-start gap-1.5">
            <Pill tone={fit.tone}>{fit.label}</Pill>
            <p className="text-[13px] text-muted">A quick score from the kind of work, skills and years.</p>
          </div>
        </div>
        <Checks checks={result.checks} />
        <SkillChips have={result.have} missing={result.missing} />
        <div className="flex justify-end gap-2">
          <Button onClick={() => check.reset()}>Check another</Button>
          <Button variant="primary" onClick={onClose}>
            Done
          </Button>
        </div>
      </DialogContent>
    )
  }

  return (
    <DialogContent
      title="Check a job you found"
      description="Paste its link. If we don't have that job, paste its description and it is scored the same way."
    >
      <form
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          submit()
        }}
      >
        <Field id="check-url" label="Link to the job" optional>
          <Input
            id="check-url"
            type="url"
            value={url}
            onChange={(e) => setUrl(e.target.value)}
            placeholder="https://…"
          />
        </Field>
        <Field id="check-title" label="Job title" optional>
          <Input id="check-title" value={title} maxLength={200} onChange={(e) => setTitle(e.target.value)} />
        </Field>
        <Field
          id="check-text"
          label="Job description"
          optional={!needText}
          error={check.isError ? errorMessage(check.error) : undefined}
        >
          <Textarea
            id="check-text"
            className="min-h-40"
            value={text}
            aria-invalid={check.isError || undefined}
            onChange={(e) => setText(e.target.value)}
          />
        </Field>
        <CreditsLeft feature="JOB_CHECKS" label="Job checks" />
        <Button type="submit" variant="primary" loading={check.isPending} disabled={!url.trim() && !text.trim()}>
          Check the fit
        </Button>
      </form>
    </DialogContent>
  )
}
