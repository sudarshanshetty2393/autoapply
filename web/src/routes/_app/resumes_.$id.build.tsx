import { useQuery } from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { AlertTriangle, ArrowLeft, ChevronDown, ShieldCheck, Sparkles, Wand2 } from 'lucide-react'
import { useEffect, useLayoutEffect, useRef, useState } from 'react'

import { errorMessage } from '@/api/client'
import { Editor } from '@/features/builder/editor'
import {
  builderQuery,
  type Doc,
  draftStore,
  type Template,
  usePreview,
  useRewrite,
  useSaveBuilt,
} from '@/features/builder/queries'
import { atsScoreNote, atsVerdict } from '@/features/resumes/options'
import { resumeQuery } from '@/features/resumes/queries'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { ErrorState } from '@/ui/empty-state'
import { Page, PageHeader } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { ScoreRing } from '@/ui/score-ring'
import { Segmented } from '@/ui/segmented'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

export const Route = createFileRoute('/_app/resumes_/$id/build')({
  component: BuilderPage,
})

const ALL = ['summary', 'experience', 'projects', 'skills', 'education', 'certifications', 'achievements']
const FRESHER = ['summary', 'education', 'projects', 'skills', 'experience', 'certifications', 'achievements']

/** The section order to edit and print in: the doc's own, or the usual one (freshers lead with education). */
function orderOf(doc: Doc) {
  if (!doc.sections?.length) return doc.experience.length ? ALL : FRESHER
  return [...new Set([...doc.sections, ...ALL])].filter((s) => ALL.includes(s))
}

function BuilderPage() {
  const { id } = Route.useParams()
  const builder = useQuery(builderQuery(id))
  const resume = useQuery(resumeQuery(id))

  return (
    <Page>
      <Link
        to="/resumes"
        search={{ id }}
        className="inline-flex items-center gap-1.5 self-start text-[13px] text-muted hover:text-fg"
      >
        <ArrowLeft className="size-4" aria-hidden /> {resume.data?.name ?? 'Resume'}
      </Link>
      {builder.isPending ? (
        <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_400px]">
          <Skeleton className="h-[640px]" />
          <Skeleton className="h-[640px]" />
        </div>
      ) : builder.isError ? (
        <ErrorState message={errorMessage(builder.error)} onRetry={() => void builder.refetch()} />
      ) : (
        <Workspace
          id={id}
          baseVersionId={builder.data.baseVersionId}
          start={builder.data.doc}
          rewritesLeft={builder.data.rewritesLeft}
          contact={[builder.data.contact.name, builder.data.contact.email, builder.data.contact.phone]
            .filter(Boolean)
            .join(' · ')}
          before={resume.data?.currentVersion?.ats?.score}
        />
      )}
    </Page>
  )
}

function Workspace({
  id,
  baseVersionId,
  start,
  rewritesLeft: initialLeft,
  contact,
  before,
}: {
  id: string
  baseVersionId: string
  start: Doc
  rewritesLeft: number
  contact: string
  before?: number
}) {
  const navigate = useNavigate()
  // an unsaved edit from before a refresh comes back, unless another version came into use since
  const [doc, setDoc] = useState<Doc>(() => draftStore.read(id, baseVersionId)?.doc ?? start)
  const [template, setTemplate] = useState<Template>(() => draftStore.read(id, baseVersionId)?.template ?? 'MODERN')
  const [edited, setEdited] = useState(() => draftStore.read(id, baseVersionId) !== null)
  const [confirming, setConfirming] = useState(false)
  const [removed, setRemoved] = useState<{ text: string; reason: string }[]>([])
  const [left, setLeft] = useState(initialLeft)
  const [view, setView] = useState<'edit' | 'preview'>('edit')
  const rewrite = useRewrite(id)
  const save = useSaveBuilt(id)
  const preview = usePreview(id, doc, template)
  const order = orderOf(doc)

  useEffect(() => {
    if (edited) draftStore.write(id, { baseVersionId, doc, template })
  }, [id, baseVersionId, doc, template, edited])

  const edit = (d: Doc) => {
    setDoc(d)
    setEdited(true)
  }

  // the AI rewords the resume in use, so it replaces hand edits: asked first when there are some
  const reword = () => {
    if (edited && !confirming) {
      setConfirming(true)
      return
    }
    setConfirming(false)
    rewrite.mutate(undefined, {
      onSuccess: (b) => {
        setDoc({ ...b.doc, sections: order })
        setEdited(false)
        setRemoved(b.removed)
        setLeft(b.rewritesLeft)
        toast.success('Reworded', {
          description: b.removed.length
            ? `${b.removed.length} change${b.removed.length === 1 ? '' : 's'} kept out by the fact check.`
            : 'Every change checked against your resume.',
        })
      },
      onError: (e) => toast.error(errorMessage(e)),
    })
  }

  const onSave = () =>
    save.mutate(
      { baseVersionId, doc: { ...doc, sections: order }, template },
      {
        onSuccess: (r) => {
          draftStore.clear(id)
          toast.success(`Saved as draft v${r.draftVersion?.versionNo ?? ''}`, {
            description: 'Building the PDF now. Confirm it on the resume to start using it.',
          })
          void navigate({ to: '/resumes', search: { id } })
        },
        onError: (e) => toast.error(errorMessage(e)),
      },
    )

  return (
    <>
      <PageHeader
        title="ATS-friendly version"
        description="Edit any line; the score and page update as you type. Saving adds a new version: the one in use stays until you confirm it."
        actions={
          <>
            <Segmented
              label="Template"
              value={template}
              onChange={(v) => setTemplate(v as Template)}
              options={[
                { value: 'MODERN', label: 'Modern' },
                { value: 'CLASSIC', label: 'Classic' },
              ]}
            />
            <Button variant="primary" loading={save.isPending} onClick={onSave}>
              Save as new version
            </Button>
          </>
        }
      />

      <Panel className="flex flex-wrap items-center gap-x-4 gap-y-3 p-4">
        <Wand2 className="size-5 shrink-0 text-gold" aria-hidden />
        <div className="min-w-0 flex-1 basis-64 text-[13px]">
          <p className="font-medium text-fg">Reword it with AI</p>
          <p className="text-muted">
            Action verbs, results first, your skills named where you used them. Any number, skill or name that
            isn&apos;t in your resume is put back.
          </p>
        </div>
        {confirming ? (
          <div className="flex flex-wrap items-center gap-2" role="alert">
            <span className="text-[13px] text-amber">This replaces your edits.</span>
            <Button variant="ghost" size="sm" onClick={() => setConfirming(false)}>
              Keep my edits
            </Button>
            <Button variant="primary" size="sm" onClick={reword}>
              Reword anyway
            </Button>
          </div>
        ) : (
          <Button variant="secondary" loading={rewrite.isPending} disabled={left <= 0} onClick={reword}>
            <Sparkles /> {left > 0 ? `Reword (${left} left today)` : 'No rewrites left today'}
          </Button>
        )}
      </Panel>

      {removed.length ? <Removed items={removed} /> : null}

      <div
        className="flex gap-1 rounded-xl border border-line bg-surface p-1 lg:hidden"
        role="tablist"
        aria-label="Edit or preview"
      >
        {(['edit', 'preview'] as const).map((v) => (
          <button
            key={v}
            role="tab"
            id={`builder-tab-${v}`}
            aria-controls={`builder-panel-${v}`}
            aria-selected={view === v}
            onClick={() => setView(v)}
            className="h-9 flex-1 rounded-lg text-[13px] font-medium text-muted aria-selected:bg-raised aria-selected:text-fg"
          >
            {v === 'edit' ? 'Edit' : `Score ${preview.data ? preview.data.report.score : ''} · Page`}
          </button>
        ))}
      </div>

      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_400px]">
        <div
          id="builder-panel-edit"
          aria-labelledby="builder-tab-edit"
          className={cn('flex flex-col gap-4', view === 'preview' && 'max-lg:hidden')}
        >
          <p className="text-[13px] text-muted">
            Contact line from your{' '}
            <Link to="/profile" className="text-fg underline-offset-2 hover:underline">
              profile
            </Link>
            : {contact || 'add your name, email and phone there'}
          </p>
          <Editor doc={doc} order={order} onChange={edit} />
          <Button
            variant="ghost"
            size="sm"
            className="self-start text-muted"
            onClick={() => {
              setDoc(start)
              setRemoved([])
              setEdited(false)
              draftStore.clear(id)
            }}
          >
            Start over from the resume in use
          </Button>
        </div>
        <div
          id="builder-panel-preview"
          aria-labelledby="builder-tab-preview"
          className={cn('flex flex-col gap-4 lg:sticky lg:top-6', view === 'edit' && 'max-lg:hidden')}
        >
          <ScoreCard
            score={preview.data?.report.score}
            verdict={preview.data?.report.verdict}
            max={preview.data?.report.maxScore}
            before={before}
            findings={preview.data?.report.findings ?? []}
            updating={preview.isFetching}
          />
          <PagePreview html={preview.data?.html} />
        </div>
      </div>
    </>
  )
}

function ScoreCard({
  score,
  verdict,
  max,
  before,
  findings,
  updating,
}: {
  score?: number
  verdict?: string
  max?: number
  before?: number
  findings: { level: string; title: string; detail: string }[]
  updating: boolean
}) {
  const todo = findings.filter((f) => f.level !== 'GOOD').slice(0, 4)
  return (
    <Panel className="flex flex-col gap-4 p-4">
      <div className="flex items-center gap-4">
        {score === undefined ? (
          <Skeleton className="size-16 rounded-full" />
        ) : (
          <ScoreRing score={score} size={64} label="ATS score" className={cn(updating && 'opacity-60')} />
        )}
        <div className="flex min-w-0 flex-col gap-0.5">
          {score !== undefined ? (
            <p className={cn('font-medium', atsVerdict(verdict).tone)}>{atsVerdict(verdict).label}</p>
          ) : null}
          <p className="text-[13px] text-muted" aria-live="polite">
            {before !== undefined && score !== undefined
              ? score > before
                ? `Up from ${before} for the version in use`
                : score === before
                  ? `Same as the version in use (${before})`
                  : `Down from ${before} for the version in use`
              : 'Checking…'}
          </p>
        </div>
      </div>
      {todo.length ? (
        <ul className="flex flex-col gap-2 border-t border-line pt-3">
          {todo.map((f) => (
            <li key={f.title} className="flex gap-2 text-[13px]">
              <AlertTriangle
                className={cn('mt-0.5 size-3.5 shrink-0', f.level === 'FIX' ? 'text-bad' : 'text-amber')}
                aria-hidden
              />
              <span>
                <span className="font-medium">{f.title}.</span> <span className="text-muted">{f.detail}</span>
              </span>
            </li>
          ))}
        </ul>
      ) : score !== undefined ? (
        <p className="flex items-center gap-2 border-t border-line pt-3 text-[13px] text-good">
          <ShieldCheck className="size-4" aria-hidden /> Nothing left to fix.
        </p>
      ) : null}
      <p className="text-xs text-faint">{atsScoreNote(max)}</p>
    </Panel>
  )
}

const A4 = { w: 794, h: 1123 } // CSS pixels at 96 dpi

/** The page as it will print, scaled to the column. */
function PagePreview({ html }: { html?: string }) {
  const box = useRef<HTMLDivElement>(null)
  const [scale, setScale] = useState(0.45)
  useLayoutEffect(() => {
    const el = box.current
    if (!el) return
    const fit = () => setScale(el.clientWidth / A4.w)
    fit()
    const ro = new ResizeObserver(fit)
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  return (
    <div
      ref={box}
      className="overflow-hidden rounded-xl border border-line bg-white shadow-panel"
      style={{ height: A4.h * scale }}
    >
      {html ? (
        <iframe
          title="Page preview"
          srcDoc={html}
          sandbox=""
          tabIndex={-1}
          className="pointer-events-none origin-top-left border-0"
          style={{ width: A4.w, height: A4.h, transform: `scale(${scale})` }}
        />
      ) : (
        <Skeleton className="h-full w-full rounded-none" />
      )}
    </div>
  )
}

function Removed({ items }: { items: { text: string; reason: string }[] }) {
  const [open, setOpen] = useState(false)
  return (
    <div className="rounded-xl border border-line bg-raised/40 px-4 py-3 text-[13px]">
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-expanded={open}
        className="flex w-full items-center gap-2 text-left"
      >
        <ShieldCheck className="size-4 shrink-0 text-good" aria-hidden />
        <span className="flex-1">
          The fact check kept out {items.length} change{items.length === 1 ? '' : 's'} not backed by your resume; your
          own words stay there.
        </span>
        <ChevronDown className={cn('size-4 text-muted transition-transform', open && 'rotate-180')} aria-hidden />
      </button>
      {open ? (
        <ul className="mt-3 flex flex-col gap-2 border-t border-line pt-3">
          {items.map((r, i) => (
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
