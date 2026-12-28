import { useIsMutating, useQuery } from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { useBot } from '@/features/bot/use-bot'
import {
  ArrowDown,
  ArrowLeft,
  ArrowUp,
  Check,
  ChevronDown,
  PencilLine,
  ShieldCheck,
  Sparkles,
  Wand2,
} from 'lucide-react'
import { useEffect, useRef, useState } from 'react'

import { errorMessage } from '@/api/client'
import { PagePreview } from '@/features/builder/page-preview'
import {
  matchQuery,
  type Tailored,
  type TailoredDoc,
  tailoredQuery,
  useApproveTailored,
  useDiscardTailored,
  useEditTailored,
  useTailor,
  useTailorPreview,
} from '@/features/matches/queries'
import { TailoredPdfLink } from '@/features/matches/tailoring'
import { LockedMatch } from '@/features/matches/locked-match'
import { NextPlan } from '@/features/plan/locked'
import { isLimited, useFeature } from '@/features/plan/queries'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { ErrorState } from '@/ui/empty-state'
import { Textarea } from '@/ui/input'
import { Page, PageHeader } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { Segmented } from '@/ui/segmented'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

type Template = 'CLASSIC' | 'MODERN'

export const Route = createFileRoute('/_app/matches_/$id/tailor')({
  validateSearch: (s: Record<string, unknown>): { start?: boolean } => ({ start: s.start === true || undefined }),
  component: TailorPage,
})

function TailorPage() {
  const { id } = Route.useParams()
  const { start } = Route.useSearch()
  const match = useQuery(matchQuery(id))
  const tailored = useQuery({ ...tailoredQuery(id), retry: false })
  const tailor = useTailor(id)
  const navigate = useNavigate()
  const tailoring = useIsMutating({ mutationKey: ['tailor', id] }) > 0
  const started = useRef(false)

  // opened from the list's Tailor button: make it at once (one metered call, asked for by that click)
  const none = tailored.isSuccess && !tailored.data
  useEffect(() => {
    if (start && none && match.data?.status === 'REVIEW' && !started.current && !tailoring) {
      started.current = true
      // the click asked for one tailoring: Back, a refresh or a second visit must not make another
      void navigate({ to: '/matches/$id/tailor', params: { id }, search: {}, replace: true })
      tailor.mutate(undefined, { onError: (e) => toast.error(errorMessage(e)) })
    }
  }, [start, none, match.data?.status, tailor, tailoring, navigate, id])

  const m = match.data
  return (
    <Page>
      <Link
        to="/matches"
        search={{ id }}
        className="inline-flex items-center gap-1.5 self-start text-[13px] text-muted hover:text-fg"
      >
        <ArrowLeft className="size-4" aria-hidden /> Back to the match
      </Link>
      {m?.locked ? (
        <Panel className="flex flex-col gap-4 p-6">
          <h1 className="text-[22px] font-bold">Open this match to tailor for it</h1>
          <LockedMatch m={m} />
        </Panel>
      ) : match.isError || tailored.isError ? (
        <ErrorState
          message={errorMessage(match.error ?? tailored.error)}
          onRetry={() => void Promise.all([match.refetch(), tailored.refetch()])}
        />
      ) : !m || tailored.isPending || tailoring ? (
        <Loading making={tailoring} />
      ) : !tailored.data || tailored.data.state === 'FAILED' || tailored.data.outdated ? (
        <Offer
          title={`${m.job.title} · ${m.job.company}`}
          t={tailored.data}
          reviewing={m.status === 'REVIEW'}
          onTailor={() => tailor.mutate(undefined, { onError: (e) => toast.error(errorMessage(e)) })}
        />
      ) : (
        <Review
          key={tailored.data.createdAt}
          id={id}
          title={`${m.job.title} · ${m.job.company}`}
          t={tailored.data}
          editable={m.status === 'REVIEW' && tailored.data.state === 'PROPOSED'}
        />
      )}
    </Page>
  )
}

function Loading({ making }: { making: boolean }) {
  return (
    <div className="flex flex-col gap-6">
      {making ? (
        <p className="flex items-center gap-2 text-[14px] text-muted" aria-live="polite">
          <span className="size-4 animate-spin rounded-full border-2 border-line border-t-accent" aria-hidden />
          Tailoring your resume for this job. This takes a few seconds.
        </p>
      ) : null}
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_420px]">
        <Skeleton className="h-[560px]" />
        <Skeleton className="h-[560px]" />
      </div>
    </div>
  )
}

/** What another tailoring costs; nothing on a plan without a limit. */
function TailorsLeft() {
  const f = useFeature('TAILORING')
  if (!isLimited(f)) return null
  return (
    <p className="text-[13px] text-muted">
      {f!.left} of {f!.limit} jobs left to tailor for this month. One job can be tailored for twice.{' '}
      {f!.left === 0 ? <NextPlan feature="TAILORING" /> : null}
    </p>
  )
}

function Offer({
  title,
  t,
  reviewing,
  onTailor,
}: {
  title: string
  t: Tailored | null | undefined
  reviewing: boolean
  onTailor: () => void
}) {
  return (
    <>
      <PageHeader title="Tailor your resume" description={title} />
      <Panel className="flex flex-col items-start gap-4 p-6">
        <Wand2 className="size-6 text-gold" aria-hidden />
        <p className="max-w-xl text-[14px] text-muted">
          {!reviewing
            ? 'Tailoring is for jobs waiting for your approval. This one has moved on.'
            : t?.state === 'FAILED'
              ? "The last tailored resume couldn't be built. Tailor it again, or approve the job with your normal resume."
              : t?.outdated
                ? 'This job now uses another of your resumes. Tailor it again from that one.'
                : 'Rewords your resume to lead with what this job asks for, using only what your resume says. You review every change before anything is sent.'}
        </p>
        {reviewing ? <TailorsLeft /> : null}
        {reviewing ? (
          <Button variant="primary" onClick={onTailor}>
            <Sparkles /> {t ? 'Tailor again' : 'Tailor my resume for this job'}
          </Button>
        ) : null}
      </Panel>
    </>
  )
}

function Review({ id, title, t, editable }: { id: string; title: string; t: Tailored; editable: boolean }) {
  const navigate = useNavigate()
  const [doc, setDoc] = useState<TailoredDoc>(t.doc)
  const [template, setTemplate] = useState<Template>(t.template as Template)
  const textEdited = JSON.stringify(doc) !== JSON.stringify(t.doc)
  const edited = textEdited || template !== t.template
  const preview = useTailorPreview(id, edited ? doc : undefined, template)
  const edit = useEditTailored(id)
  const bot = useBot()
  const approve = useApproveTailored(id)
  const discard = useDiscardTailored(id)
  const busy = edit.isPending || approve.isPending || discard.isPending
  const dirty = edited
  const empty = [
    doc.summary,
    ...doc.experience.flatMap((r) => r.bullets),
    ...doc.projects.flatMap((p) => p.bullets),
  ].some((line, i) => i > 0 && !line.trim())

  const named = preview.data?.namedAfter ?? t.namedAfter
  const missing = preview.data?.missing ?? t.missing
  const total = named.length + missing.length

  const save = async () => {
    if (empty) throw new Error('A line is empty: write something, or pick Yours or Tailored for it.')
    if (!dirty) return
    const saved = await edit.mutateAsync({ createdAt: t.createdAt, doc, template })
    setDoc(saved.doc) // as stored (trimmed), so it no longer reads as unsaved
  }
  // the look alone is saved as it is picked; with edits waiting, it is saved with them
  const pickTemplate = (next: Template) => {
    const before = template
    setTemplate(next)
    if (textEdited) return
    edit.mutate(
      { createdAt: t.createdAt, doc: t.doc, template: next },
      {
        onError: (e) => {
          setTemplate(before)
          toast.error(errorMessage(e))
        },
      },
    )
  }
  const onApprove = async () => {
    try {
      await save()
      await approve.mutateAsync({ template, createdAt: t.createdAt })
      toast.success('Approved with your tailored resume', {
        description: bot
          ? 'It is built first; this job gets it, your other applications don’t.'
          : 'It is being built. The job is in Apply by hand as soon as it’s ready.',
      })
      void navigate({ to: '/matches' })
    } catch (e) {
      toast.error(errorMessage(e))
    }
  }

  return (
    <>
      <PageHeader
        title="Review your tailored resume"
        description={title}
        actions={
          editable ? (
            <>
              <Button
                variant="ghost"
                disabled={busy}
                loading={discard.isPending}
                onClick={() =>
                  discard.mutate(undefined, {
                    onSuccess: () => void navigate({ to: '/matches', search: { id } }),
                    onError: (e) => toast.error(errorMessage(e)),
                  })
                }
              >
                Discard
              </Button>
              {dirty && textEdited ? (
                <Button
                  variant="secondary"
                  disabled={busy}
                  loading={edit.isPending && !approve.isPending}
                  onClick={() =>
                    void save()
                      .then(() => toast.success('Changes saved'))
                      .catch((e) => toast.error(errorMessage(e)))
                  }
                >
                  Save changes
                </Button>
              ) : null}
              <Button variant="primary" disabled={busy} loading={approve.isPending} onClick={() => void onApprove()}>
                <Check /> Use it and approve
              </Button>
            </>
          ) : null
        }
      />

      {!editable ? (
        <p className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-xl border border-line bg-surface px-4 py-3 text-[13px] text-muted">
          {t.state === 'READY'
            ? bot
              ? 'This job was approved with this resume; it is the one sent for it.'
              : 'This job was approved with this resume. Apply by hand gives you this one for it.'
            : t.state === 'PRINTING'
              ? bot
                ? 'Approved: the PDF is being built, then the job is applied to with it.'
                : 'Approved: the PDF is being built, then the job is in Apply by hand.'
              : 'This job has moved on, so the tailored resume can no longer be changed.'}
          {t.state === 'READY' ? <TailoredPdfLink id={id} /> : null}
        </p>
      ) : null}

      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_420px]">
        <div className="flex flex-col gap-4">
          <FactCheck t={t} />
          <Changes original={t.original} proposed={t.proposed} doc={doc} setDoc={setDoc} editable={editable} />
        </div>

        <div className="flex flex-col gap-4 lg:sticky lg:top-6">
          <Panel className="flex flex-col gap-3 p-4">
            <div className="flex items-center gap-2">
              <h2 className="flex-1 text-sm font-semibold">The page</h2>
              {editable ? (
                <Segmented
                  label="Template"
                  value={template}
                  onChange={(v) => pickTemplate(v as Template)}
                  options={[
                    { value: 'MODERN', label: 'Modern' },
                    { value: 'CLASSIC', label: 'Classic' },
                  ]}
                />
              ) : (
                <span className="text-[13px] text-muted">{template === 'CLASSIC' ? 'Classic' : 'Modern'}</span>
              )}
            </div>
            <PagePreview html={preview.data?.html ?? t.html} />
          </Panel>
          {total ? (
            <Panel className="flex flex-col gap-2 p-4 text-[13px]">
              <p className="font-medium">
                Names {named.length} of the job&apos;s {total} must-have skills
                {named.length > t.namedBefore.length ? (
                  <span className="font-normal text-muted"> (your resume named {t.namedBefore.length})</span>
                ) : null}
              </p>
              {missing.length ? (
                <p className="text-muted">
                  Still missing: <span className="text-fg">{missing.join(', ')}</span>. Real gaps: tailoring never adds
                  a skill you haven&apos;t got. If you do have one, add it under Skills on the left.
                </p>
              ) : (
                <p className="text-good">Every must-have skill is named.</p>
              )}
            </Panel>
          ) : null}
        </div>
      </div>
    </>
  )
}

function FactCheck({ t }: { t: Tailored }) {
  const [open, setOpen] = useState(false)
  return (
    <div className="rounded-xl border border-line bg-surface px-4 py-3 text-[13px]">
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-expanded={open}
        disabled={!t.removed.length}
        className="flex w-full items-center gap-2 text-left"
      >
        <ShieldCheck className="size-4 shrink-0 text-good" aria-hidden />
        <span className="flex-1">
          {t.removed.length
            ? `The fact check kept out ${t.removed.length} suggestion${t.removed.length === 1 ? '' : 's'} your resume doesn't back; your own words stay there.`
            : 'Every change was checked against your resume: nothing added that isn’t in it.'}
        </span>
        {t.removed.length ? (
          <ChevronDown className={cn('size-4 text-muted transition-transform', open && 'rotate-180')} aria-hidden />
        ) : null}
      </button>
      {open ? (
        <ul className="mt-3 flex flex-col gap-2 border-t border-line pt-3">
          {t.removed.map((r, i) => (
            <li key={i} className="flex flex-col">
              <span className="text-muted line-through decoration-faint">{r.text}</span>
              <span className="text-xs text-faint">{r.reason}</span>
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  )
}

/** Every changed line as yours → the AI's, with the choice of either or your own edit. */
function Changes({
  original,
  proposed,
  doc,
  setDoc,
  editable,
}: {
  original: TailoredDoc
  proposed: TailoredDoc
  doc: TailoredDoc
  setDoc: (d: TailoredDoc) => void
  editable: boolean
}) {
  const [showSame, setShowSame] = useState(false)
  let unchanged = 0

  const bullet = (kind: 'experience' | 'projects', i: number, j: number) => {
    const mine = original[kind][i]?.bullets[j] ?? ''
    const ai = proposed[kind][i]?.bullets[j] ?? mine
    const now = doc[kind][i]?.bullets[j] ?? ai
    if (mine === ai && now === mine) unchanged++
    if (mine === ai && now === mine && !showSame) return null
    const set = (v: string) => {
      const items = doc[kind].map((it, k) =>
        k === i ? { ...it, bullets: it.bullets.map((b, l) => (l === j ? v : b)) } : it,
      )
      setDoc({ ...doc, [kind]: items })
    }
    const where = kind === 'experience' ? doc.experience[i]?.company || doc.experience[i]?.title : doc.projects[i]?.name
    return (
      <Line
        key={`${kind}${i}.${j}`}
        name={`${where ?? ''} line ${j + 1}`}
        mine={mine}
        ai={ai}
        now={now}
        onChange={set}
        editable={editable}
      />
    )
  }

  const groups = [
    ...doc.experience.map((r, i) => ({
      key: `e${i}`,
      title: [r.title, r.company].filter(Boolean).join(' · '),
      lines: r.bullets.map((_, j) => bullet('experience', i, j)),
    })),
    ...doc.projects.map((p, i) => ({
      key: `p${i}`,
      title: p.name,
      lines: p.bullets.map((_, j) => bullet('projects', i, j)),
    })),
  ]
  const summaryChanged = original.summary !== proposed.summary || doc.summary !== original.summary

  return (
    <div className="flex flex-col gap-4">
      {summaryChanged || showSame ? (
        <Panel className="flex flex-col gap-3 p-4">
          <h2 className="text-sm font-semibold">Summary</h2>
          <Line
            name="Summary"
            mine={original.summary}
            ai={proposed.summary}
            now={doc.summary}
            onChange={(summary) => setDoc({ ...doc, summary })}
            editable={editable}
            long
          />
        </Panel>
      ) : null}

      {groups.map((g) =>
        g.lines.some(Boolean) ? (
          <Panel key={g.key} className="flex flex-col gap-3 p-4">
            <h2 className="text-sm font-semibold">{g.title}</h2>
            {g.lines}
          </Panel>
        ) : null,
      )}

      <SkillsOrder original={original.skills} doc={doc} setDoc={setDoc} editable={editable} />

      {unchanged ? (
        <Button variant="ghost" size="sm" className="self-start text-muted" onClick={() => setShowSame((s) => !s)}>
          {showSame ? 'Hide unchanged lines' : `Show ${unchanged} unchanged line${unchanged === 1 ? '' : 's'}`}
        </Button>
      ) : null}
    </div>
  )
}

/** One line: what your resume says, what the AI proposes, and the choice between them or your own words. */
function Line({
  name,
  mine,
  ai,
  now,
  onChange,
  editable,
  long,
}: {
  name: string
  mine: string
  ai: string
  now: string
  onChange: (v: string) => void
  editable: boolean
  long?: boolean
}) {
  const [editing, setEditing] = useState(false)
  const choice = now === ai ? 'ai' : now === mine ? 'mine' : 'own'
  const same = mine === ai
  const open = editing || choice === 'own'

  return (
    <div className="flex flex-col gap-2 rounded-xl border border-line p-3 text-[13.5px]">
      {same ? (
        <p>{mine}</p>
      ) : (
        <>
          <p className="flex gap-3 max-sm:flex-col max-sm:gap-0.5">
            <span className="w-[4.5rem] shrink-0 pt-px text-[11px] font-medium tracking-wide text-faint uppercase">
              Yours
            </span>
            <span className={cn(choice === 'mine' ? 'text-fg' : 'text-muted line-through decoration-faint')}>
              {mine || '—'}
            </span>
          </p>
          <p className="flex gap-3 max-sm:flex-col max-sm:gap-0.5">
            <span className="w-[4.5rem] shrink-0 pt-px text-[11px] font-medium tracking-wide text-gold uppercase">
              Tailored
            </span>
            <span className={cn(choice === 'ai' ? 'text-fg' : 'text-muted line-through decoration-faint')}>{ai}</span>
          </p>
        </>
      )}
      {open ? (
        <Textarea
          aria-label={`Your wording: ${name}`}
          rows={long ? 4 : 2}
          value={now}
          disabled={!editable}
          onChange={(e) => onChange(e.target.value)}
          className="text-[13.5px]"
        />
      ) : null}
      {editable ? (
        <div className="flex flex-wrap items-center gap-2">
          {!same ? (
            <Segmented
              label={`Use which wording: ${name}`}
              value={choice === 'own' ? '' : choice}
              onChange={(v) => {
                setEditing(false)
                onChange(v === 'ai' ? ai : mine)
              }}
              options={[
                { value: 'ai', label: 'Tailored' },
                { value: 'mine', label: 'Yours' },
              ]}
            />
          ) : null}
          {open ? null : (
            <Button variant="ghost" size="sm" aria-label={`Edit ${name}`} onClick={() => setEditing(true)}>
              <PencilLine /> Edit
            </Button>
          )}
          {choice === 'own' ? <span className="text-xs text-faint">Your own wording</span> : null}
        </div>
      ) : null}
    </div>
  )
}

function SkillsOrder({
  original,
  doc,
  setDoc,
  editable,
}: {
  original: string[]
  doc: TailoredDoc
  setDoc: (d: TailoredDoc) => void
  editable: boolean
}) {
  const move = (i: number, d: number) => {
    const s = [...doc.skills]
    s.splice(i + d, 0, ...s.splice(i, 1))
    setDoc({ ...doc, skills: s })
  }
  const [add, setAdd] = useState('')

  return (
    <Panel className="flex flex-col gap-3 p-4">
      <div className="flex flex-col gap-0.5">
        <h2 className="text-sm font-semibold">Skills, in the order they appear</h2>
        <p className="text-xs text-faint">
          Yours: {original.slice(0, 8).join(', ')}
          {original.length > 8 ? '…' : ''}
        </p>
      </div>
      <ol className="flex flex-wrap gap-1.5">
        {doc.skills.map((s, i) => (
          <li
            key={s}
            className="inline-flex items-center gap-0.5 rounded-lg border border-line bg-surface py-0.5 pr-0.5 pl-2.5 text-[13px]"
          >
            {s}
            {editable ? (
              <>
                <button
                  type="button"
                  aria-label={`Move ${s} earlier`}
                  disabled={i === 0}
                  onClick={() => move(i, -1)}
                  className="rounded p-1 text-faint hover:text-fg disabled:opacity-30"
                >
                  <ArrowUp className="size-3.5 -rotate-90" />
                </button>
                <button
                  type="button"
                  aria-label={`Move ${s} later`}
                  disabled={i === doc.skills.length - 1}
                  onClick={() => move(i, 1)}
                  className="rounded p-1 text-faint hover:text-fg disabled:opacity-30"
                >
                  <ArrowDown className="size-3.5 -rotate-90" />
                </button>
              </>
            ) : null}
          </li>
        ))}
      </ol>
      {editable ? (
        <form
          className="flex gap-2"
          onSubmit={(e) => {
            e.preventDefault()
            const v = add.trim()
            if (v && !doc.skills.some((s) => s.toLowerCase() === v.toLowerCase()))
              setDoc({ ...doc, skills: [...doc.skills, v] })
            setAdd('')
          }}
        >
          <input
            aria-label="Add a skill you have"
            value={add}
            maxLength={40}
            onChange={(e) => setAdd(e.target.value)}
            placeholder="Add a skill you have"
            className="h-9 min-w-0 flex-1 rounded-[10px] border border-line bg-surface px-3 text-[13px] outline-none focus-visible:border-accent/60"
          />
          <Button type="submit" variant="secondary" size="sm" disabled={!add.trim()}>
            Add
          </Button>
        </form>
      ) : null}
    </Panel>
  )
}
