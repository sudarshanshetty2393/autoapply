import { Sparkles } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { Button } from '@/ui/button'
import { ChipInput } from '@/ui/chip-input'
import { Dialog, DialogContent, DialogTrigger } from '@/ui/dialog'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { toast } from '@/ui/toaster'

import { type Resume, useUpdateFocus } from './queries'

const SHOWN_STACK = 5

/**
 * What the AI read the resume as: the role it targets and its main stack. Matching uses it to pick the right
 * resume for each job; the user can correct it.
 */
export function FocusSummary({ resume: r }: { resume: Resume }) {
  const focus = r.currentVersion?.focus
  const extracted = r.currentVersion?.extractionStatus === 'DONE'

  if (!focus)
    return extracted ? (
      <p className="flex items-center gap-2 text-[13px] text-muted">
        <Sparkles className="size-4 text-faint" aria-hidden /> Not read by the AI yet; it will be within the hour.
      </p>
    ) : null

  return (
    <div className="flex flex-col gap-1.5 rounded-xl border border-line bg-surface px-3.5 py-3">
      <div className="flex items-start justify-between gap-2">
        <div className="flex min-w-0 flex-col">
          <span className="text-[11.5px] tracking-wide text-faint uppercase">
            {focus.edited ? 'Aimed at (your correction)' : 'Reads as'}
          </span>
          <span className="text-sm font-medium">{focus.role || 'No role found'}</span>
        </div>
        <FocusEditor resume={r} />
      </div>
      {focus.mainStack.length ? (
        <p className="text-[13px] text-muted">
          {focus.mainStack.slice(0, SHOWN_STACK).join(' · ')}
          {focus.mainStack.length > SHOWN_STACK ? ` +${focus.mainStack.length - SHOWN_STACK}` : ''}
        </p>
      ) : null}
    </div>
  )
}

function FocusEditor({ resume: r }: { resume: Resume }) {
  const focus = r.currentVersion?.focus
  const save = useUpdateFocus()
  const [open, setOpen] = useState(false)
  const [role, setRole] = useState(focus?.role ?? '')
  const [stack, setStack] = useState<string[]>(focus?.mainStack ?? [])
  const invalid = role.trim().length < 2 || stack.length === 0

  const onOpenChange = (next: boolean) => {
    setOpen(next)
    if (next) {
      setRole(focus?.role ?? '')
      setStack(focus?.mainStack ?? [])
    }
  }

  const submit = () =>
    save.mutate(
      { id: r.id, role: role.trim(), mainStack: stack },
      {
        onSuccess: () => {
          toast.success(`${r.name} updated; matches are being re-checked`)
          setOpen(false)
        },
        onError: (e) => toast.error(errorMessage(e)),
      },
    )

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogTrigger asChild>
        <Button type="button" variant="ghost" size="sm" className="relative z-10 -mt-1 -mr-2">
          Correct
        </Button>
      </DialogTrigger>
      <DialogContent
        title={`What is ${r.name} for?`}
        description="JobStride uses this to pick the right resume for each job. Put the strongest skills first."
      >
        <form
          className="flex flex-col gap-4"
          onSubmit={(e) => {
            e.preventDefault()
            if (!invalid) submit()
          }}
        >
          <Field id={`focus-role-${r.id}`} label="Role it targets" hint="e.g. Java backend developer">
            <Input id={`focus-role-${r.id}`} value={role} maxLength={80} onChange={(e) => setRole(e.target.value)} />
          </Field>
          <Field id={`focus-stack-${r.id}`} label="Main stack, most important first" hint="Up to 10.">
            <ChipInput
              id={`focus-stack-${r.id}`}
              value={stack}
              onChange={setStack}
              max={10}
              placeholder="Java, Spring Boot…"
            />
          </Field>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="ghost" onClick={() => setOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" variant="primary" disabled={invalid} loading={save.isPending}>
              Save
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  )
}
