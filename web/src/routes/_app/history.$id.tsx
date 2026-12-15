import { useQuery } from '@tanstack/react-query'
import { createFileRoute, Link } from '@tanstack/react-router'
import { AlertTriangle, ArrowLeft, ChevronDown, ExternalLink, ImageOff, Maximize2 } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { controlsQuery } from '@/features/controls/queries'
import { SubmitForReal } from '@/features/history/submit-for-real'
import { type ApplicationDetail, applicationQuery, screenshotUrl, useChangeStatus } from '@/features/history/queries'
import { APP_STATUS, APP_STATUSES, ORIGIN_LABEL, SOURCE_LABEL } from '@/features/history/status'
import { cn } from '@/lib/cn'
import { formatDate, formatLpa, formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Textarea } from '@/ui/input'
import { Page } from '@/ui/page'
import { Panel, PanelHeader } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { ScoreRing } from '@/ui/score-ring'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

export const Route = createFileRoute('/_app/history/$id')({
  component: ApplicationPage,
})

function ApplicationPage() {
  const { id } = Route.useParams()
  const app = useQuery(applicationQuery(id))

  return (
    <Page>
      <Link to="/history" className="inline-flex items-center gap-1.5 self-start text-[13px] text-muted hover:text-fg">
        <ArrowLeft className="size-4" aria-hidden /> History
      </Link>

      {app.isPending ? (
        <div className="flex flex-col gap-6">
          <Skeleton className="h-16 w-2/3" />
          <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
            <Skeleton className="h-96 rounded-panel" />
            <Skeleton className="h-96 rounded-panel" />
          </div>
        </div>
      ) : app.isError ? (
        <Panel>
          <ErrorState message={errorMessage(app.error)} onRetry={() => void app.refetch()} />
        </Panel>
      ) : (
        <Detail a={app.data} />
      )}
    </Page>
  )
}

function Detail({ a }: { a: ApplicationDetail }) {
  const st = APP_STATUS[a.status]
  return (
    <>
      <header className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex min-w-0 flex-col gap-2">
          <div className="flex flex-wrap items-center gap-2">
            {a.isDryRun ? <Pill tone="accent">Dry run: not submitted</Pill> : <Pill tone={st.tone}>{st.label}</Pill>}
            <span className="text-[13px] text-faint">{ORIGIN_LABEL[a.origin] ?? a.origin}</span>
          </div>
          <h1 className="text-[26px] leading-tight font-bold sm:text-[30px]">{a.jobTitle}</h1>
          <p className="text-[15px] text-muted">
            {a.company}
            {a.locations ? ` · ${a.locations}` : ''} · {formatDate(a.appliedAt)}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          {a.isDryRun && a.matchId ? <SubmitForReal a={a} /> : null}
          <Button asChild variant="secondary">
            <a href={a.applyUrl} target="_blank" rel="noreferrer">
              Job posting <ExternalLink />
            </a>
          </Button>
        </div>
      </header>

      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
        <div className="flex min-w-0 flex-col gap-6">
          <Screenshots a={a} />
          <Answers a={a} />
          <JobDescription text={a.jdSnapshot} />
        </div>
        <aside className="flex flex-col gap-6 lg:sticky lg:top-6">
          {a.isDryRun ? null : <StatusCard a={a} />}
          <Timeline a={a} />
          <Facts a={a} />
        </aside>
      </div>
    </>
  )
}

function Screenshots({ a }: { a: ApplicationDetail }) {
  const [zoom, setZoom] = useState<'before' | 'after' | null>(null)
  const shots = [
    { which: 'before' as const, label: 'Filled form', has: a.hasScreenshotBefore },
    { which: 'after' as const, label: a.isDryRun ? 'After' : 'After submitting', has: a.hasScreenshotAfter },
  ].filter((s) => s.has)

  return (
    <Panel>
      <PanelHeader
        title="Screenshots"
        description={
          a.isDryRun
            ? 'The form as the bot left it. Nothing was sent.'
            : shots.length > 1
              ? 'The form before and after it was sent.'
              : 'The form as the bot left it.'
        }
      />
      {shots.length === 0 ? (
        <div className="m-5 flex items-center gap-3 rounded-xl border border-dashed border-line px-4 py-6 text-sm text-muted">
          <ImageOff className="size-5 text-faint" aria-hidden /> No screenshots were kept for this one.
        </div>
      ) : (
        <div className={cn('grid gap-4 p-5', shots.length > 1 && 'sm:grid-cols-2')}>
          {shots.map((s) => (
            <figure key={s.which} className="flex flex-col gap-2">
              <button
                type="button"
                onClick={() => setZoom(s.which)}
                className="group relative overflow-hidden rounded-xl border border-line bg-raised"
              >
                <img
                  src={screenshotUrl(a.id, s.which)}
                  alt={`${s.label}: ${a.jobTitle}`}
                  loading="lazy"
                  className="aspect-[4/3] w-full object-cover object-top transition-transform duration-500 group-hover:scale-[1.02]"
                />
                <span className="absolute right-3 bottom-3 inline-flex items-center gap-1.5 rounded-lg bg-overlay/90 px-2.5 py-1 text-xs opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100">
                  <Maximize2 className="size-3.5" aria-hidden /> Full size
                </span>
              </button>
              <figcaption className="text-xs text-muted">{s.label}</figcaption>
            </figure>
          ))}
        </div>
      )}
      <Dialog open={!!zoom} onOpenChange={(o) => !o && setZoom(null)}>
        {zoom ? (
          <DialogContent title={zoom === 'before' ? 'Filled form' : 'After'} className="max-w-5xl">
            <div className="max-h-[75dvh] overflow-auto rounded-lg border border-line">
              <img src={screenshotUrl(a.id, zoom)} alt="Full-size screenshot" className="w-full" />
            </div>
          </DialogContent>
        ) : null}
      </Dialog>
    </Panel>
  )
}

function Answers({ a }: { a: ApplicationDetail }) {
  return (
    <Panel>
      <PanelHeader
        title="What was filled in"
        description={`${a.answers.length} field${a.answers.length === 1 ? '' : 's'}, and where each answer came from.`}
      />
      {a.answers.length === 0 ? (
        <p className="p-5 text-sm text-muted">No fields were recorded.</p>
      ) : (
        <dl className="m-5 flex flex-col divide-y divide-line rounded-xl border border-line">
          {a.answers.map((f, i) => (
            <div
              key={`${f.label}-${i}`}
              className="grid gap-1 px-4 py-3 text-[13px] sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] sm:items-baseline sm:gap-4"
            >
              <dt className="text-muted">
                {f.label}
                {f.required ? <span className="text-faint"> *</span> : null}
              </dt>
              <dd className={cn('break-words', !f.value && 'text-faint')}>{f.value || '—'}</dd>
              <dd className="text-xs text-faint sm:text-right">{SOURCE_LABEL[f.source] ?? f.source}</dd>
            </div>
          ))}
        </dl>
      )}
    </Panel>
  )
}

function JobDescription({ text }: { text: string }) {
  const [open, setOpen] = useState(false)
  if (!text.trim()) return null
  return (
    <Panel>
      <PanelHeader title="Job description" description="As it was when the application went out." />
      <div className="relative p-5">
        <div
          id="jd"
          className={cn(
            'text-[13.5px] leading-relaxed whitespace-pre-line text-muted',
            !open && 'max-h-56 overflow-hidden',
          )}
        >
          {text}
        </div>
        {!open ? (
          <div className="pointer-events-none absolute inset-x-5 bottom-5 h-20 bg-gradient-to-t from-surface to-transparent" />
        ) : null}
      </div>
      <div className="px-5 pb-5">
        <Button variant="ghost" size="sm" aria-expanded={open} aria-controls="jd" onClick={() => setOpen((o) => !o)}>
          <ChevronDown className={cn('transition-transform', open && 'rotate-180')} />
          {open ? 'Show less' : 'Show all'}
        </Button>
      </div>
    </Panel>
  )
}

function StatusCard({ a }: { a: ApplicationDetail }) {
  const controls = useQuery(controlsQuery)
  const change = useChangeStatus(a.id)
  const [status, setStatus] = useState<ApplicationDetail['status']>(a.status)
  const [note, setNote] = useState('')
  const toOffer = status === 'OFFER' && a.status !== 'OFFER'
  const offerStops = toOffer && !!controls.data?.autoStopOnOffer

  return (
    <Panel>
      <PanelHeader title="Status" description="Update it when the company gets back to you." />
      <form
        className="flex flex-col gap-4 p-5"
        onSubmit={(e) => {
          e.preventDefault()
          change.mutate(
            { status, note: note.trim() || undefined },
            {
              onSuccess: () => {
                setNote('')
                toast.success(`Marked as ${APP_STATUS[status].label.toLowerCase()}`, {
                  description: offerStops
                    ? 'Congratulations! Applying is stopped and the queue was cleared.'
                    : undefined,
                })
              },
              onError: (err) => toast.error(errorMessage(err)),
            },
          )
        }}
      >
        <Field id="status" label="Status" hint={APP_STATUS[status].hint}>
          <Select
            id="status"
            value={status}
            onChange={(v) => setStatus(v as ApplicationDetail['status'])}
            options={APP_STATUSES.map((s) => ({ value: s, label: APP_STATUS[s].label }))}
          />
        </Field>
        <Field id="note" label="Note" hint="Optional: who called, when the interview is.">
          <Textarea id="note" value={note} onChange={(e) => setNote(e.target.value)} maxLength={500} rows={2} />
        </Field>
        {offerStops ? (
          <p className="flex gap-2.5 rounded-xl border border-amber/30 bg-amber-soft/60 px-3.5 py-3 text-[13px]">
            <AlertTriangle className="mt-0.5 size-4 shrink-0 text-amber" aria-hidden />
            Saving an offer stops applying, because “stop on offer” is on in Settings. Jobs waiting in the apply queue
            are cancelled.
          </p>
        ) : toOffer ? (
          <p className="text-[13px] text-muted">
            “Stop on offer” is off, so the bot keeps applying. Turn it on in Settings if you want it to stop.
          </p>
        ) : null}
        <Button
          type="submit"
          variant="primary"
          loading={change.isPending}
          disabled={status === a.status && !note.trim()}
        >
          {status === a.status ? 'Add note' : `Mark as ${APP_STATUS[status].label.toLowerCase()}`}
        </Button>
      </form>
    </Panel>
  )
}

function Timeline({ a }: { a: ApplicationDetail }) {
  const events = [...a.timeline].reverse()
  return (
    <Panel>
      <PanelHeader title="Timeline" />
      <ol className="flex flex-col p-5">
        {events.map((e, i) => {
          const to = APP_STATUS[e.toStatus as ApplicationDetail['status']]
          const last = i === events.length - 1
          return (
            <li key={`${e.at}-${i}`} className="relative flex gap-3 pb-5 last:pb-0">
              {!last ? <span className="absolute top-4 bottom-0 left-[5px] w-px bg-line" aria-hidden /> : null}
              <span
                className={cn(
                  'relative mt-1.5 size-[11px] shrink-0 rounded-full border-2 border-surface',
                  i === 0 ? 'bg-accent shadow-[0_0_0_3px_var(--accent-soft)]' : 'bg-line-strong',
                )}
                aria-hidden
              />
              <div className="flex min-w-0 flex-col gap-0.5">
                <span className="text-sm font-medium">
                  {e.fromStatus ? (to?.label ?? e.toStatus) : a.isDryRun ? 'Dry run finished' : 'Applied'}
                </span>
                {e.note ? <span className="text-[13px] break-words text-muted">{e.note}</span> : null}
                <time className="text-xs text-faint" dateTime={e.at}>
                  {formatWhen(e.at)}
                </time>
              </div>
            </li>
          )
        })}
      </ol>
    </Panel>
  )
}

function Facts({ a }: { a: ApplicationDetail }) {
  const ctc = a.ctcListed ?? (a.ctcEstimateLpa != null ? `about ${formatLpa(a.ctcEstimateLpa)}` : null)
  return (
    <Panel>
      <PanelHeader title="Details" />
      <div className="flex flex-col gap-4 p-5">
        {a.matchScore != null ? (
          <div className="flex items-center gap-3">
            <ScoreRing score={a.matchScore} size={48} />
            <p className="text-[13px] text-muted">{a.matchReason ?? 'Match score when it was applied to.'}</p>
          </div>
        ) : null}
        <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-2 text-[13px]">
          <dt className="text-muted">Resume</dt>
          <dd>
            {a.resume.name} <span className="text-faint">v{a.resume.versionNo}</span>
            {a.resume.tailored ? <span className="text-muted"> · tailored for this job</span> : null}
          </dd>
          <dt className="text-muted">Company tier</dt>
          <dd>Tier {a.tier}</dd>
          {ctc ? (
            <>
              <dt className="text-muted">Salary</dt>
              <dd>{ctc}</dd>
            </>
          ) : null}
          <dt className="text-muted">Job board</dt>
          <dd className="capitalize">{a.source.toLowerCase()}</dd>
          {a.confirmationText ? (
            <>
              <dt className="text-muted">Confirmation</dt>
              <dd className="break-words">{a.confirmationText}</dd>
            </>
          ) : null}
        </dl>
        {a.matchId ? (
          <Button asChild variant="ghost" size="sm" className="self-start">
            <Link to="/matches" search={{ id: a.matchId, tab: 'applied' }}>
              See the match
            </Link>
          </Button>
        ) : null}
      </div>
    </Panel>
  )
}
