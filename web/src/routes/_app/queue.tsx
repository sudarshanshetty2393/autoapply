import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { Check, ExternalLink, Inbox, Maximize2, MessageCircleQuestion, Trash2 } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import {
  type QueueItem,
  queueItemQuery,
  queueQuery,
  screenshotUrl,
  useCompleteItem,
  useDismissItem,
} from '@/features/queue/queries'
import { QUEUE_STATUSES, REASONS } from '@/features/queue/reasons'
import { cn } from '@/lib/cn'
import { formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent, SheetContent } from '@/ui/dialog'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Page, PageHeader } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { Segmented } from '@/ui/segmented'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

interface Search {
  status?: string
  id?: string
}

export const Route = createFileRoute('/_app/queue')({
  validateSearch: (s: Record<string, unknown>): Search => ({
    status: typeof s.status === 'string' && QUEUE_STATUSES.some((o) => o.value === s.status) ? s.status : undefined,
    id: typeof s.id === 'string' ? s.id : undefined,
  }),
  component: QueuePage,
})

function QueuePage() {
  const search = Route.useSearch()
  const navigate = useNavigate({ from: '/queue' })
  const status = search.status ?? 'OPEN'
  const list = useQuery({ ...queueQuery({ status, pageSize: 60 }), placeholderData: keepPreviousData })
  const set = (next: Search) => void navigate({ search: (prev) => ({ ...prev, ...next }), replace: true })

  return (
    <Page>
      <PageHeader
        title="Continue later"
        description="Applications the bot stopped instead of guessing: a CAPTCHA, a login, questions you haven't answered, or a form it can't fill. Everything it already filled is kept here."
      />
      <Segmented
        label="Show"
        value={status}
        onChange={(v) => set({ status: v === 'OPEN' ? undefined : v })}
        options={QUEUE_STATUSES}
        className="self-start"
      />

      {list.isPending ? (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 3 }, (_, i) => (
            <Skeleton key={i} className="h-72 rounded-panel" />
          ))}
        </div>
      ) : list.isError ? (
        <Panel>
          <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
        </Panel>
      ) : list.data.items.length === 0 ? (
        <Panel>
          <EmptyState
            icon={Inbox}
            title={status === 'OPEN' ? 'Nothing is waiting for you' : 'Nothing here'}
            description={
              status === 'OPEN'
                ? 'When a form needs something only you can do, it lands here with everything already filled in.'
                : undefined
            }
          />
        </Panel>
      ) : (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {list.data.items.map((item) => (
            <ItemCard key={item.id} item={item} onOpen={() => set({ id: item.id })} />
          ))}
        </div>
      )}

      <Dialog open={!!search.id} onOpenChange={(o) => !o && set({ id: undefined })}>
        {search.id ? <ItemDrawer id={search.id} onClose={() => set({ id: undefined })} /> : null}
      </Dialog>
    </Page>
  )
}

function ItemCard({ item, onOpen }: { item: QueueItem; onOpen: () => void }) {
  const reason = REASONS[item.reason]
  const Icon = reason?.icon ?? Inbox
  const open = item.status === 'OPEN'

  return (
    <Panel className="group flex flex-col overflow-hidden transition-colors hover:border-line-strong">
      <button
        type="button"
        onClick={onOpen}
        className="relative block aspect-[16/9] w-full overflow-hidden border-b border-line bg-raised text-left"
      >
        {item.hasScreenshot ? (
          <img
            src={screenshotUrl(item.id)}
            alt={`How far the bot got on ${item.job.title}`}
            loading="lazy"
            className="size-full object-cover object-top transition-transform duration-500 group-hover:scale-[1.02]"
          />
        ) : (
          <span className="grid size-full place-items-center text-faint">
            <Icon className="size-8" aria-hidden />
          </span>
        )}
        <span className="absolute top-3 left-3">
          <Pill tone={open ? 'amber' : 'neutral'}>{reason?.label ?? item.reason}</Pill>
        </span>
      </button>
      <div className="flex flex-1 flex-col gap-3 p-4">
        <button type="button" onClick={onOpen} className="flex flex-col gap-1 text-left">
          <span className="line-clamp-2 font-medium">{item.job.title}</span>
          <span className="text-[13px] text-muted">
            {item.job.company} · {formatWhen(item.createdAt)}
          </span>
        </button>
        <p className="text-[13px] text-muted">{item.detail || reason?.what}</p>
        <p className="mt-auto text-xs text-faint">
          {item.answers.length} answer{item.answers.length === 1 ? '' : 's'} filled · {item.resume.name} v
          {item.resume.versionNo}
        </p>
      </div>
    </Panel>
  )
}

function ItemDrawer({ id, onClose }: { id: string; onClose: () => void }) {
  const item = useQuery(queueItemQuery(id))
  const complete = useCompleteItem()
  const dismiss = useDismissItem()
  const [zoom, setZoom] = useState(false)
  const it = item.data

  return (
    <SheetContent
      title={it ? it.job.title : 'Queue item'}
      description={it ? `${it.job.company} · ${REASONS[it.reason]?.label ?? it.reason}` : undefined}
    >
      {item.isPending ? (
        <Skeleton className="h-96 w-full" />
      ) : item.isError ? (
        <ErrorState message={errorMessage(item.error)} onRetry={() => void item.refetch()} />
      ) : it ? (
        <div className="flex flex-col gap-7 pb-24">
          <p className="rounded-xl border border-amber/30 bg-amber-soft/60 px-4 py-3 text-sm">
            {it.detail || REASONS[it.reason]?.what}
          </p>

          {it.hasScreenshot ? (
            <button
              type="button"
              onClick={() => setZoom(true)}
              className="group relative overflow-hidden rounded-xl border border-line"
            >
              <img
                src={screenshotUrl(it.id)}
                alt="How far the bot got"
                className="max-h-80 w-full object-cover object-top"
              />
              <span className="absolute right-3 bottom-3 inline-flex items-center gap-1.5 rounded-lg bg-overlay/90 px-2.5 py-1 text-xs opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100">
                <Maximize2 className="size-3.5" aria-hidden /> Full size
              </span>
            </button>
          ) : null}

          {it.questions?.length ? (
            <section className="flex flex-col gap-3">
              <h3 className="text-sm font-semibold">Questions to answer</h3>
              <ul className="flex flex-col gap-2">
                {it.questions.map((q) => (
                  <li
                    key={q.id}
                    className="flex items-start gap-3 rounded-xl border border-line bg-surface px-4 py-3 text-sm"
                  >
                    <MessageCircleQuestion className="mt-0.5 size-4 shrink-0 text-amber" aria-hidden />
                    <span className="flex-1">{q.label}</span>
                    {q.status === 'ANSWERED' ? <Pill tone="good">Answered</Pill> : null}
                  </li>
                ))}
              </ul>
              <Button asChild variant="secondary" className="self-start">
                <Link to="/questions">Answer them</Link>
              </Button>
              <p className="text-[13px] text-faint">
                Once every question is answered, this application goes back to the apply queue by itself.
              </p>
            </section>
          ) : null}

          <section className="flex flex-col gap-3">
            <h3 className="text-sm font-semibold">What the bot filled</h3>
            {it.answers.length === 0 ? (
              <p className="text-sm text-muted">Nothing yet.</p>
            ) : (
              <dl className="flex flex-col divide-y divide-line rounded-xl border border-line">
                {it.answers.map((a, i) => (
                  <div
                    key={`${a.label}-${i}`}
                    className="grid gap-1 px-4 py-2.5 text-[13px] sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] sm:gap-4"
                  >
                    <dt className="text-muted">{a.label}</dt>
                    <dd className={cn('break-words', !a.value && 'text-faint')}>{a.value || '—'}</dd>
                  </div>
                ))}
              </dl>
            )}
          </section>

          {it.status === 'OPEN' ? (
            <div className="fixed inset-x-0 bottom-0 flex flex-wrap items-center gap-2 border-t border-line bg-overlay/95 px-6 pt-4 pb-[max(16px,env(safe-area-inset-bottom))] backdrop-blur-xl sm:left-auto sm:w-full sm:max-w-[640px]">
              <Button
                variant="ghost"
                loading={dismiss.isPending}
                onClick={() =>
                  dismiss.mutate(it.id, {
                    onSuccess: () => {
                      toast.success('Dismissed')
                      onClose()
                    },
                    onError: (err) => toast.error(errorMessage(err)),
                  })
                }
              >
                <Trash2 /> Dismiss
              </Button>
              <span className="flex-1" />
              <Button asChild variant="secondary">
                <a href={it.job.applyUrl} target="_blank" rel="noreferrer">
                  Open the job <ExternalLink />
                </a>
              </Button>
              <Button
                variant="primary"
                loading={complete.isPending}
                onClick={() =>
                  complete.mutate(it.id, {
                    onSuccess: () => {
                      toast.success('Marked as applied', { description: 'It is in your history now.' })
                      onClose()
                    },
                    onError: (err) => toast.error(errorMessage(err)),
                  })
                }
              >
                <Check /> I applied
              </Button>
            </div>
          ) : null}

          <Dialog open={zoom} onOpenChange={setZoom}>
            <DialogContent
              title="Screenshot"
              description="How the form looked when the bot stopped."
              className="max-w-5xl"
            >
              <div className="max-h-[75dvh] overflow-auto rounded-lg border border-line">
                <img src={screenshotUrl(it.id)} alt="Full screenshot of the form" className="w-full" />
              </div>
            </DialogContent>
          </Dialog>
        </div>
      ) : null}
    </SheetContent>
  )
}
