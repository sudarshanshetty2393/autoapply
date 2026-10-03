import { useQuery } from '@tanstack/react-query'
import { MessageSquareText, Plus, Trash2 } from 'lucide-react'
import { useMemo, useState } from 'react'

import { errorMessage } from '@/api/client'
import { resumesQuery } from '@/features/resumes/queries'
import { cn } from '@/lib/cn'
import { formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { ChipInput } from '@/ui/chip-input'
import { Dialog, DialogContent } from '@/ui/dialog'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Input, Textarea } from '@/ui/input'
import { Panel } from '@/ui/panel'
import { Segmented } from '@/ui/segmented'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { type Answer, answerKey, answersQuery, type SaveAnswer, useDeleteAnswer, useSaveAnswer } from './queries'

const TYPES = [
  { value: 'TEXT', label: 'Text' },
  { value: 'YES_NO', label: 'Yes / No' },
  { value: 'CHOICE', label: 'Choice' },
]

export function AnswerBank() {
  const answers = useQuery(answersQuery)
  const resumes = useQuery(resumesQuery)
  const [adding, setAdding] = useState(false)
  const roleTags = useMemo(() => [...new Set((resumes.data?.resumes ?? []).flatMap((r) => r.roleTags))], [resumes.data])

  if (answers.isPending)
    return (
      <div className="flex flex-col gap-3">
        {Array.from({ length: 4 }, (_, i) => (
          <Skeleton key={i} className="h-32 rounded-panel" />
        ))}
      </div>
    )
  if (answers.isError)
    return (
      <Panel>
        <ErrorState message={errorMessage(answers.error)} onRetry={() => void answers.refetch()} />
      </Panel>
    )

  const empty = answers.data.filter((a) => !a.value.trim()).length

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-[13px] text-muted">
          {answers.data.length} saved answers
          {empty ? <span className="text-amber"> · {empty} still blank</span> : null}. Questions you answer in the inbox
          land here too.
        </p>
        <Button variant="secondary" size="sm" onClick={() => setAdding(true)}>
          <Plus /> Add an answer
        </Button>
      </div>

      {answers.data.length === 0 ? (
        <Panel>
          <EmptyState
            icon={MessageSquareText}
            title="No saved answers"
            description="Add answers to questions forms often ask."
          />
        </Panel>
      ) : (
        <ul className="flex flex-col gap-3">
          {answers.data.map((a) => (
            <li key={a.key}>
              <AnswerCard answer={a} roleTags={roleTags} />
            </li>
          ))}
        </ul>
      )}

      <AddAnswerDialog open={adding} onOpenChange={setAdding} taken={answers.data.map((a) => a.key)} />
    </div>
  )
}

function AnswerCard({ answer: a, roleTags }: { answer: Answer; roleTags: string[] }) {
  const save = useSaveAnswer()
  const del = useDeleteAnswer()
  const [value, setValue] = useState(a.value)
  const [variants, setVariants] = useState<Record<string, string>>(a.variants ?? {})
  const dirty = value !== a.value || JSON.stringify(variants) !== JSON.stringify(a.variants ?? {})
  const freeTags = roleTags.filter((t) => !(t in variants))

  const submit = () =>
    save.mutate(
      {
        key: a.key,
        question: a.question,
        type: a.type,
        options: a.options,
        value: value.trim(),
        variants: Object.fromEntries(Object.entries(variants).filter(([, v]) => v.trim())),
      },
      { onSuccess: () => toast.success('Answer saved'), onError: (e) => toast.error(errorMessage(e)) },
    )

  return (
    <Panel className={cn('flex flex-col gap-3 p-5', !a.value.trim() && 'border-amber/30')}>
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-0.5">
          <label htmlFor={`ans-${a.key}`} className="text-[15px] leading-snug font-medium">
            {a.question}
          </label>
          <span className="text-xs text-faint">
            {a.value.trim() ? `Updated ${formatWhen(a.updatedAt)}` : 'Blank: forms asking this go to your inbox'}
          </span>
        </div>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label={`Delete “${a.question}”`}
          onClick={() =>
            del.mutate(a.key, {
              onSuccess: () => toast.success('Answer deleted'),
              onError: (e) => toast.error(errorMessage(e)),
            })
          }
        >
          <Trash2 />
        </Button>
      </div>

      <ValueInput id={`ans-${a.key}`} type={a.type} options={a.options} value={value} onChange={setValue} />

      {a.type === 'TEXT' && (Object.keys(variants).length || freeTags.length) ? (
        <div className="flex flex-col gap-2">
          {Object.entries(variants).map(([tag, text]) => (
            <div key={tag} className="flex flex-col gap-1.5 rounded-xl border border-line bg-raised/40 p-3">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-muted">For {tag} roles</span>
                <button
                  type="button"
                  className="text-xs text-faint hover:text-bad"
                  onClick={() => setVariants((v) => Object.fromEntries(Object.entries(v).filter(([k]) => k !== tag)))}
                >
                  Remove
                </button>
              </div>
              <Textarea
                aria-label={`Answer for ${tag} roles`}
                rows={2}
                value={text}
                onChange={(e) => setVariants((v) => ({ ...v, [tag]: e.target.value }))}
              />
            </div>
          ))}
          {freeTags.length ? (
            <div className="flex flex-wrap items-center gap-1.5 text-xs text-faint">
              Different answer for:
              {freeTags.map((t) => (
                <button
                  key={t}
                  type="button"
                  onClick={() => setVariants((v) => ({ ...v, [t]: value }))}
                  className="inline-flex items-center gap-1 rounded-md border border-dashed border-line px-2 py-0.5 text-muted hover:border-accent/50 hover:text-fg"
                >
                  <Plus className="size-3" aria-hidden /> {t}
                </button>
              ))}
            </div>
          ) : null}
        </div>
      ) : null}

      {dirty ? (
        <div className="flex justify-end gap-2">
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              setValue(a.value)
              setVariants(a.variants ?? {})
            }}
          >
            Undo
          </Button>
          <Button variant="primary" size="sm" loading={save.isPending} onClick={submit}>
            Save answer
          </Button>
        </div>
      ) : null}
    </Panel>
  )
}

function ValueInput({
  id,
  type,
  options,
  value,
  onChange,
}: {
  id: string
  type: Answer['type']
  options: string[]
  value: string
  onChange: (v: string) => void
}) {
  if (type === 'YES_NO')
    return (
      <Segmented
        label="Answer"
        value={value}
        onChange={onChange}
        options={[
          { value: 'Yes', label: 'Yes' },
          { value: 'No', label: 'No' },
        ]}
        className="self-start"
      />
    )
  if (type === 'CHOICE' && options.length)
    return (
      <Select
        id={id}
        value={value || undefined}
        onChange={onChange}
        options={options.map((o) => ({ value: o, label: o }))}
      />
    )
  return value.length > 80 ? (
    <Textarea id={id} rows={3} value={value} onChange={(e) => onChange(e.target.value)} placeholder="Your answer" />
  ) : (
    <Input id={id} value={value} onChange={(e) => onChange(e.target.value)} placeholder="Your answer" />
  )
}

function AddAnswerDialog({
  open,
  onOpenChange,
  taken,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  taken: string[]
}) {
  const save = useSaveAnswer()
  const [question, setQuestion] = useState('')
  const [type, setType] = useState<SaveAnswer['type']>('TEXT')
  const [options, setOptions] = useState<string[]>([])
  const [value, setValue] = useState('')
  const key = answerKey(question)
  const clash = !!question.trim() && taken.includes(key)

  const close = (o: boolean) => {
    if (!o) {
      setQuestion('')
      setType('TEXT')
      setOptions([])
      setValue('')
    }
    onOpenChange(o)
  }

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent
        title="Add an answer"
        description="Write the question the way forms ask it. Similar wordings are matched too."
      >
        <form
          className="flex flex-col gap-5"
          onSubmit={(e) => {
            e.preventDefault()
            save.mutate(
              {
                key,
                question: question.trim(),
                type,
                options: type === 'CHOICE' ? options : undefined,
                value: value.trim(),
              },
              {
                onSuccess: () => {
                  toast.success('Answer added')
                  close(false)
                },
                onError: (err) => toast.error(errorMessage(err)),
              },
            )
          }}
        >
          <Field
            id="new-q"
            label="Question"
            error={clash ? 'You already have an answer for this question.' : undefined}
          >
            <Input
              id="new-q"
              value={question}
              maxLength={500}
              onChange={(e) => setQuestion(e.target.value)}
              placeholder="Why do you want to work here?"
            />
          </Field>
          <Field id="new-type" label="Kind of answer">
            <Segmented
              label="Kind of answer"
              value={type}
              onChange={(v) => {
                setType(v as SaveAnswer['type'])
                setValue('')
              }}
              options={TYPES}
              className="self-start"
            />
          </Field>
          {type === 'CHOICE' ? (
            <Field id="new-options" label="Choices">
              <ChipInput id="new-options" value={options} onChange={setOptions} placeholder="Add a choice" max={20} />
            </Field>
          ) : null}
          <Field id="new-value" label="Your answer" optional>
            <ValueInput id="new-value" type={type} options={options} value={value} onChange={setValue} />
          </Field>
          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={() => close(false)}>
              Cancel
            </Button>
            <Button
              type="submit"
              variant="primary"
              disabled={!question.trim() || clash || (type === 'CHOICE' && options.length < 2)}
              loading={save.isPending}
            >
              Add answer
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  )
}
