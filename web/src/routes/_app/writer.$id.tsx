import { useQuery, useQueryClient } from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import {
  ArrowLeft,
  Check,
  CircleAlert,
  Download,
  FileCode2,
  FileDown,
  Loader2,
  MoreHorizontal,
  Send,
  Sparkles,
} from 'lucide-react'
import { lazy, Suspense, useEffect, useRef, useState } from 'react'

import { ApiError, errorMessage } from '@/api/client'
import { Editor } from '@/features/builder/editor'
import { PagePreview } from '@/features/builder/page-preview'
import { type Doc, useDebounced } from '@/features/builder/queries'
import { allSections } from '@/features/builder/sections'
import { ContactForm } from '@/features/writer/contact-form'
import {
  type Content,
  type Contact,
  download,
  pdfUrl,
  previewBody,
  previewQuery,
  printWritten,
  type Template,
  texUrl,
  useCopyWritten,
  useReword,
  useUseWritten,
  useWriterPreview,
  type Written,
  writtenQuery,
} from '@/features/writer/queries'
import { ScorePanel } from '@/features/writer/score-panel'
import { TEMPLATES } from '@/features/writer/templates'
import { type SaveState, useAutosave } from '@/features/writer/use-autosave'
import { CreditsLeft } from '@/features/plan/credits'
import { isLocked, useFeature } from '@/features/plan/queries'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { ErrorState } from '@/ui/empty-state'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/ui/menu'
import { Page } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { Segmented } from '@/ui/segmented'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

// the code editor is only fetched when the resume is edited as code
const CodeEditor = lazy(() => import('@/features/writer/code-editor').then((m) => ({ default: m.CodeEditor })))

export const Route = createFileRoute('/_app/writer/$id')({
  validateSearch: (s: Record<string, unknown>): { mode?: 'form' } => ({ mode: s.mode === 'form' ? 'form' : undefined }),
  component: WriterEditorPage,
})

function WriterEditorPage() {
  const { id } = Route.useParams()
  const written = useQuery(writtenQuery(id))
  return (
    <Page className="max-w-[1560px] lg:pb-8">
      {written.isPending ? (
        <div className="grid gap-5 lg:grid-cols-2" aria-busy aria-label="Opening the resume">
          <Skeleton className="h-[70vh] rounded-panel" />
          <Skeleton className="h-[70vh] rounded-panel" />
        </div>
      ) : written.isError ? (
        <Panel>
          <ErrorState
            message={errorMessage(written.error)}
            onRetry={
              written.error instanceof ApiError && written.error.status === 404
                ? undefined
                : () => void written.refetch()
            }
          />
          <p className="pb-8 text-center text-sm">
            <Link to="/writer" className="text-accent hover:underline">
              All written resumes
            </Link>
          </p>
        </Panel>
      ) : (
        <Workspace key={id} start={written.data} />
      )}
    </Page>
  )
}

function Workspace({ start }: { start: Written }) {
  const id = start.id
  const qc = useQueryClient()
  const navigate = useNavigate({ from: '/writer/$id' })
  const mode = Route.useSearch().mode ?? 'code'
  const [name, setName] = useState(start.name)
  const [template, setTemplate] = useState(start.template as Template)
  const [target, setTarget] = useState(start.target)
  const [content, setContent] = useState<Content>({ source: start.source, doc: null, contact: null })
  const [left, setLeft] = useState(start.rewritesLeft)
  const [view, setView] = useState<'edit' | 'page'>('edit')
  const noTex = isLocked(useFeature('TEX_FILE'))
  const [printing, setPrinting] = useState(false)
  const reword = useReword()
  const use = useUseWritten(id)

  const draft = { name, template, target, content }
  const { state, flush, keepMine } = useAutosave(id, draft, start.revision)
  const body = previewBody(draft)
  const asked = useDebounced(body, 400)
  const preview = useWriterPreview(asked)
  const current = asked === body && !preview.isPlaceholderData
  const p = preview.data

  // the form shows the source as fields until one is changed; then the fields are the resume
  const fields: { doc: Doc; contact: Contact } | null = content.doc
    ? { doc: content.doc, contact: content.contact }
    : p && current
      ? { doc: p.doc, contact: p.contact }
      : null
  const editFields = (next: Partial<{ doc: Doc; contact: Contact }>) =>
    fields && setContent({ source: content.source, ...fields, ...next })

  // while the AI rewords, or the form becomes code, the text waits: anything typed meanwhile would be lost
  const [switching, setSwitching] = useState(false)
  const busy = reword.isPending || switching
  const latest = useRef(content)
  useEffect(() => {
    latest.current = content
  })

  // the form writes the source anew, which drops a LaTeX file's setup and whatever couldn't be read
  const [rewrite, setRewrite] = useState(false)
  const skipped = p && current && !content.doc ? p.problems.length : 0
  const loses = !content.doc && !rewrite && (skipped > 0 || content.source.includes('\\begin{document}'))
  const copy = useCopyWritten()
  const onCopyFirst = async () => {
    if (!(await saved())) return
    copy.mutate(id, {
      onSuccess: (c) => {
        setRewrite(true)
        toast.success('Your LaTeX is kept', {
          description: `It's in “${c.name}”. This one is now yours to edit as fields.`,
        })
      },
      onError: (e) => toast.error(errorMessage(e)),
    })
  }

  /** The resume as source now, whatever it is being edited as. */
  const sourceNow = async () => (content.doc ? (await qc.fetchQuery(previewQuery(body))).source : content.source)

  const setMode = async (next: string) => {
    setSwitching(true)
    try {
      if (next === 'code' && content.doc) setContent({ source: await sourceNow(), doc: null, contact: null })
      void navigate({ search: { mode: next === 'form' ? 'form' : undefined }, replace: true })
    } catch (e) {
      toast.error(errorMessage(e))
    } finally {
      setSwitching(false)
    }
  }

  const undo = (before: Content, after: Content) => {
    if (latest.current === after) setContent(before)
    else toast.info("You've edited it since, so nothing was undone.")
  }

  const onReword = async () => {
    const before = content
    try {
      const r = await reword.mutateAsync({ source: await sourceNow(), target })
      setLeft(r.rewritesLeft)
      if (!r.changed) {
        toast.info('Nothing to reword', { description: 'The lines already read well, or the fact check kept yours.' })
        return
      }
      const after: Content = { source: r.source, doc: null, contact: null }
      setContent(after)
      toast.success(`Reworded ${r.changed} line${r.changed === 1 ? '' : 's'}`, {
        description: r.removed.length
          ? `${r.removed.length} change${r.removed.length === 1 ? '' : 's'} not backed by your resume kept out.`
          : 'Every change checked against your own words.',
        action: { label: 'Undo', onClick: () => undo(before, after) },
        duration: 12_000,
      })
    } catch (e) {
      toast.error(errorMessage(e))
    }
  }

  const saved = async () => {
    if (await flush()) return true
    toast.error("Your last changes aren't saved yet, so this can't start.")
    return false
  }

  const onPdf = async () => {
    setPrinting(true)
    try {
      if (!(await saved())) return
      await printWritten(id)
      download(pdfUrl(id))
    } catch (e) {
      toast.error(errorMessage(e))
    } finally {
      setPrinting(false)
    }
  }

  const onUse = async () => {
    if (!(await saved())) return
    use.mutate(undefined, {
      onSuccess: (r) =>
        toast.success(r.replaced ? 'New version added to My resumes' : 'Added to My resumes', {
          description: 'Confirm it there and jobs are matched with it.',
          action: { label: 'Open it', onClick: () => void navigate({ to: '/resumes', search: { id: r.resumeId } }) },
          duration: 12_000,
        }),
      onError: (e) => toast.error(errorMessage(e)),
    })
  }

  return (
    <>
      <div className="flex flex-col gap-3">
        <Link to="/writer" className="inline-flex items-center gap-1.5 self-start text-[13px] text-muted hover:text-fg">
          <ArrowLeft className="size-4" aria-hidden /> Written resumes
        </Link>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-3">
          <h1 className="sr-only">{name || 'Resume'}</h1>
          <div className="flex min-w-0 flex-1 basis-64 flex-col">
            <input
              aria-label="Resume name"
              value={name}
              maxLength={60}
              onChange={(e) => setName(e.target.value)}
              className="-mx-2 w-full max-w-md truncate rounded-lg bg-transparent px-2 font-display text-[26px] leading-tight font-bold outline-none hover:bg-raised/60 focus-visible:bg-raised/60 focus-visible:ring-2 focus-visible:ring-accent/40"
            />
            <SaveNote
              state={state}
              named={!!name.trim()}
              onRetry={() => void flush()}
              onKeepMine={() => void keepMine()}
            />
            <CreditsLeft feature="REWORDING" label="AI rewording" />
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Button
              variant="secondary"
              loading={reword.isPending}
              disabled={left === 0}
              onClick={() => void onReword()}
              title="Numbers, skills and names you didn't write are put back"
            >
              <Sparkles /> {left === 0 ? 'No rewordings left' : 'Reword with AI'}
            </Button>
            <Button variant="secondary" loading={printing} disabled={use.isPending} onClick={() => void onPdf()}>
              <FileDown /> PDF
            </Button>
            <Button variant="primary" loading={use.isPending} disabled={printing} onClick={() => void onUse()}>
              <Send /> Use for jobs
            </Button>
            <DropdownMenu>
              <DropdownMenuTrigger
                aria-label="More"
                className="grid size-10 place-items-center rounded-[10px] border border-line bg-raised text-muted hover:border-line-strong hover:text-fg"
              >
                <MoreHorizontal className="size-4" />
              </DropdownMenuTrigger>
              <DropdownMenuContent>
                <DropdownMenuItem
                  disabled={noTex}
                  onSelect={() => void saved().then((ok) => ok && download(texUrl(id)))}
                >
                  <Download /> Download .tex for Overleaf{noTex ? ' (Pro)' : ''}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>
      </div>

      <Segmented
        label="Edit or see the page"
        className="self-start lg:hidden"
        value={view}
        onChange={(v) => setView(v as 'edit' | 'page')}
        options={[
          { value: 'edit', label: 'Edit' },
          { value: 'page', label: p ? `Page and score (${p.report.score})` : 'Page and score' },
        ]}
      />

      <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] xl:grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)]">
        <div
          inert={busy}
          aria-busy={busy}
          className={cn(
            'flex flex-col gap-3 transition-opacity',
            reword.isPending && 'opacity-60',
            mode === 'code' && 'lg:sticky lg:top-20',
            view === 'page' && 'max-lg:hidden',
          )}
        >
          <div className="flex flex-wrap items-center justify-between gap-2">
            <Segmented
              label="Write as"
              value={mode}
              onChange={(v) => void setMode(v)}
              options={[
                { value: 'code', label: 'LaTeX' },
                { value: 'form', label: 'Form' },
              ]}
            />
            {mode === 'code' ? (
              <span className="flex items-center gap-1.5 text-[13px] text-faint">
                <FileCode2 className="size-4" aria-hidden /> Type \ to see what you can add
              </span>
            ) : null}
          </div>
          {mode === 'code' ? (
            <Panel className="h-[calc(100dvh-240px)] min-h-[440px] overflow-hidden lg:h-[calc(100dvh-160px)]">
              <Suspense fallback={<Skeleton className="h-full rounded-none" />}>
                <CodeEditor
                  value={content.source}
                  onChange={(source) => setContent({ source, doc: null, contact: null })}
                  problems={p && !content.doc ? p.problems : NONE}
                />
              </Suspense>
            </Panel>
          ) : fields ? (
            <div className="flex flex-col gap-4">
              {loses ? (
                <Panel className="flex flex-col gap-3 p-5">
                  <p className="text-sm">
                    <strong className="font-semibold">Editing here rewrites your LaTeX.</strong> It keeps what you see
                    on the page and drops the file's own setup and notes
                    {skipped ? `, and the ${skipped} part${skipped === 1 ? '' : 's'} marked as a problem` : ''}.
                  </p>
                  <div className="flex flex-wrap gap-2">
                    <Button variant="primary" loading={copy.isPending} onClick={() => void onCopyFirst()}>
                      Keep a copy, then edit
                    </Button>
                    <Button variant="secondary" disabled={copy.isPending} onClick={() => setRewrite(true)}>
                      Edit without a copy
                    </Button>
                  </div>
                </Panel>
              ) : null}
              <div inert={loses} className={cn('flex flex-col gap-4', loses && 'opacity-60')}>
                <ContactForm value={fields.contact} onChange={(contact) => editFields({ contact })} />
                <Editor
                  grouped
                  doc={fields.doc}
                  order={allSections(fields.doc)}
                  onChange={(doc) => editFields({ doc: { ...doc, sections: doc.sections ?? allSections(doc) } })}
                />
              </div>
            </div>
          ) : preview.isError ? (
            <Panel>
              <ErrorState message={errorMessage(preview.error)} onRetry={() => void preview.refetch()} />
            </Panel>
          ) : (
            <Skeleton className="h-[60vh] rounded-panel" />
          )}
        </div>

        {/* the form is long: the page and score stay in view beside it */}
        <div
          className={cn(
            'flex flex-col gap-4',
            mode === 'form' && 'lg:sticky lg:top-20 lg:-mr-3 lg:max-h-[calc(100dvh-96px)] lg:overflow-y-auto lg:pr-3',
            view === 'edit' && 'max-lg:hidden',
          )}
        >
          <div className="flex flex-wrap items-center justify-between gap-2">
            <Segmented
              label="Template"
              value={template}
              onChange={(v) => setTemplate(v as Template)}
              options={TEMPLATES}
            />
            {preview.isFetching ? (
              <span className="flex items-center gap-1.5 text-[13px] text-faint">
                <Loader2 className="size-3.5 animate-spin" aria-hidden /> Updating
              </span>
            ) : null}
          </div>
          {preview.isError ? (
            <p role="alert" className="rounded-xl border border-bad/30 bg-bad-soft/40 px-4 py-3 text-[13px]">
              The page and score aren't updating: {errorMessage(preview.error)}{' '}
              <button type="button" className="font-medium underline" onClick={() => void preview.refetch()}>
                Try again
              </button>
            </p>
          ) : null}
          <ScorePanel report={p?.report} updating={!current} target={target} onTarget={setTarget} />
          <PagePreview html={p?.html} />
        </div>
      </div>
    </>
  )
}

const NONE: [] = []

function SaveNote({
  state,
  named,
  onRetry,
  onKeepMine,
}: {
  state: SaveState
  named: boolean
  onRetry: () => void
  onKeepMine: () => void
}) {
  if (state.is === 'outdated') {
    return (
      <p role="alert" className="flex flex-wrap items-center gap-x-2 text-[13px] text-bad">
        <CircleAlert className="size-4" aria-hidden /> Changed in another tab, so this one isn't saving.
        <button type="button" className="font-medium underline" onClick={() => window.location.reload()}>
          Use that version
        </button>
        <button type="button" className="font-medium underline" onClick={onKeepMine}>
          Keep this one
        </button>
      </p>
    )
  }
  if (!named) return <p className="text-[13px] text-amber">Give it a name to keep saving.</p>
  if (state.is === 'failed') {
    return (
      <p role="alert" className="flex flex-wrap items-center gap-x-2 text-[13px] text-bad">
        <CircleAlert className="size-4" aria-hidden /> Not saved: {state.message}
        <button type="button" className="font-medium underline" onClick={onRetry}>
          Try now
        </button>
      </p>
    )
  }
  return (
    <p className="flex items-center gap-1.5 text-[13px] text-faint">
      {state.is === 'saved' ? <Check className="size-3.5 text-good" aria-hidden /> : null}
      {state.is === 'saved' ? 'Saved' : 'Saving…'}
    </p>
  )
}
