import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { formatDistanceToNowStrict } from 'date-fns'
import {
  AlarmClock,
  Bot,
  Check,
  ChevronDown,
  Download,
  ExternalLink,
  Hand,
  Maximize2,
  Puzzle,
  Trash2,
} from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import {
  type ManualDetails,
  manualDetailsQuery,
  type ManualItem,
  manualQuery,
  screenshotUrl,
  useMarkApplied,
  useSkip,
  useSnooze,
} from '@/features/manual/queries'
import { JobReferral } from '@/features/discover/referral-card'
import { useBot } from '@/features/bot/use-bot'
import { isWorkday, MANUAL_TABS, type ManualTab, reasonOf } from '@/features/manual/reasons'
import { cn } from '@/lib/cn'
import { formatLpa, formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { CopyButton } from '@/ui/copy-button'
import { Dialog, DialogContent, SheetContent } from '@/ui/dialog'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Page, PageHeader } from '@/ui/page'
import { Pager } from '@/ui/pager'
import { Panel } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { Skeleton } from '@/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/ui/tabs'
import { toast } from '@/ui/toaster'
import { SetupGapState } from '@/features/onboarding/setup-gap'

const PAGE_SIZE = 30
const isTab = (v: unknown): v is ManualTab => MANUAL_TABS.some((t) => t.value === v)

interface Search {
  status?: ManualTab
  page?: number
  id?: string
}

export const Route = createFileRoute('/_app/manual')({
  validateSearch: (s: Record<string, unknown>): Search => ({
    status: isTab(s.status) && s.status !== 'PENDING' ? s.status : undefined,
    page: typeof s.page === 'number' && s.page > 1 ? s.page : undefined,
    id: typeof s.id === 'string' ? s.id : undefined,
  }),
  component: ManualPage,
})

function ManualPage() {
  const search = Route.useSearch()
  const bot = useBot()
  const navigate = useNavigate({ from: '/manual' })
  const status = search.status ?? 'PENDING'
  const page = search.page ?? 1
  const set = (next: Partial<Search>) => void navigate({ search: (prev) => ({ ...prev, ...next }), replace: true })
  const list = useQuery({ ...manualQuery({ status, page, pageSize: PAGE_SIZE }), placeholderData: keepPreviousData })

  return (
    <Page>
      <PageHeader
        title="Apply by hand"
        description={
          bot
            ? "Matched jobs the bot can't submit: companies set to apply by hand, job boards it can't fill yet, and forms that hit a CAPTCHA, a login or a question. The best ones are at the top."
            : 'The jobs you approved, best first. Open one to get its form, your resume and your answers; the extension can fill it in for you.'
        }
      />
      <Tabs
        className="flex flex-col gap-6"
        value={status}
        onValueChange={(v) => set({ status: v === 'PENDING' ? undefined : (v as ManualTab), page: undefined })}
      >
        <TabsList>
          {MANUAL_TABS.map((t) => (
            <TabsTrigger
              key={t.value}
              value={t.value}
              count={t.value === 'PENDING' ? list.data?.pendingCount : undefined}
            >
              {t.label}
            </TabsTrigger>
          ))}
        </TabsList>
        <TabsContent value={status} className="flex flex-col gap-4 outline-none">
          {list.isPending ? (
            <Panel className="flex flex-col divide-y divide-line">
              {Array.from({ length: 5 }, (_, i) => (
                <div key={i} className="flex items-center gap-4 px-5 py-4">
                  <Skeleton className="size-11 rounded-full" />
                  <div className="flex flex-1 flex-col gap-2">
                    <Skeleton className="h-4 w-1/3" />
                    <Skeleton className="h-3 w-1/4" />
                  </div>
                  <Skeleton className="h-8 w-28 rounded-lg" />
                </div>
              ))}
            </Panel>
          ) : list.isError ? (
            <Panel>
              <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
            </Panel>
          ) : list.data.items.length === 0 ? (
            <Panel>
              {status === 'PENDING' ? (
                <SetupGapState
                  fallback={
                    <EmptyState
                      icon={Hand}
                      title={bot ? 'Nothing to apply to by hand' : 'Nothing to apply to yet'}
                      description={
                        bot
                          ? 'Jobs land here when the bot can’t submit them itself. Everything else is applied automatically.'
                          : 'Approve a job in Matches and it’s here, with your resume and answers ready.'
                      }
                    />
                  }
                />
              ) : (
                <EmptyState icon={Hand} title="Nothing here" />
              )}
            </Panel>
          ) : (
            <div className={cn('flex flex-col gap-3 transition-opacity', list.isPlaceholderData && 'opacity-60')}>
              <Panel className="overflow-hidden">
                <ul className="divide-y divide-line">
                  {list.data.items.map((item) => (
                    <ItemRow key={item.id} item={item} onOpen={() => set({ id: item.id })} />
                  ))}
                </ul>
              </Panel>
              <Pager
                page={page}
                pages={Math.max(1, Math.ceil(list.data.total / PAGE_SIZE))}
                total={list.data.total}
                onPage={(p) => set({ page: p })}
              />
            </div>
          )}
        </TabsContent>
      </Tabs>

      <Dialog open={!!search.id} onOpenChange={(o) => !o && set({ id: undefined })}>
        {search.id ? <DetailsSheet id={search.id} onClose={() => set({ id: undefined })} /> : null}
      </Dialog>
    </Page>
  )
}

function ItemRow({ item, onOpen }: { item: ManualItem; onOpen: () => void }) {
  const bot = useBot()
  const reason = reasonOf(item.reason, bot)
  const Icon = reason?.icon ?? Hand
  const waiting = item.status === 'PENDING' || item.status === 'SNOOZED'

  return (
    <li className="relative flex items-center gap-4 px-5 py-4 transition-colors hover:bg-raised/50">
      <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-raised text-muted">
        <Icon className="size-5" aria-hidden />
      </span>
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <button
          type="button"
          onClick={onOpen}
          className="truncate text-left font-medium outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-accent/50"
        >
          {item.job.title}
        </button>
        <span className="truncate text-[13px] text-muted">
          {item.job.company} · Tier {item.tier}
          {item.job.postedAt
            ? ` · posted ${formatDistanceToNowStrict(new Date(item.job.postedAt), { addSuffix: true })}`
            : ''}
        </span>
      </div>
      <div className="hidden flex-col items-end gap-1 sm:flex">
        {waiting ? (
          <Pill tone="accent">
            <Puzzle className="size-3" aria-hidden /> Extension
          </Pill>
        ) : null}
        <Pill tone={waiting ? 'amber' : 'neutral'}>
          {item.status === 'BOT_DONE' ? (
            <>
              <Bot className="size-3" aria-hidden /> Done by the bot
            </>
          ) : (
            <>
              <Icon className="size-3" aria-hidden /> {reason?.label ?? item.reason}
            </>
          )}
        </Pill>
        <span className="text-xs text-muted">
          {item.status === 'SNOOZED' && item.snoozeUntil
            ? `back ${formatWhen(item.snoozeUntil)}`
            : `added ${formatWhen(item.createdAt)}`}
        </span>
      </div>
    </li>
  )
}

function DetailsSheet({ id, onClose }: { id: string; onClose: () => void }) {
  const bot = useBot()
  const details = useQuery(manualDetailsQuery(id))
  const d = details.data

  return (
    <SheetContent
      title={d ? d.item.job.title : 'Job'}
      description={
        d
          ? `${d.item.job.company}${bot ? ` · ${reasonOf(d.item.reason, bot)?.label ?? d.item.reason}` : ''}`
          : undefined
      }
    >
      {details.isPending ? (
        <Skeleton className="h-96 w-full" />
      ) : details.isError ? (
        <ErrorState message={errorMessage(details.error)} onRetry={() => void details.refetch()} />
      ) : d ? (
        <Details d={d} onClose={onClose} />
      ) : null}
    </SheetContent>
  )
}

function Details({ d, onClose }: { d: ManualDetails; onClose: () => void }) {
  const bot = useBot()
  const it = d.item
  const waiting = it.status === 'PENDING' || it.status === 'SNOOZED'

  return (
    <div className="flex flex-col gap-7 pb-24">
      <p className="rounded-xl border border-amber/30 bg-amber-soft/60 px-4 py-3 text-sm">
        {(bot && it.detail) || reasonOf(it.reason, bot)?.what}
      </p>

      {waiting ? (
        <section className="flex flex-col gap-2 rounded-xl border border-accent/35 bg-accent-soft/60 px-4 py-3 text-sm">
          <p className="flex items-center gap-2 font-medium text-accent">
            <Puzzle className="size-4" aria-hidden /> Fill it with the JobStride extension
          </p>
          <p className="text-muted">
            {isWorkday(d.applyUrl)
              ? `Open the application and sign in to ${it.job.company}'s Workday site. The JobStride panel appears by itself: click Fill this step on each step.`
              : 'Open the application, then click the JobStride icon in Chrome’s toolbar. The panel opens on the page: click Fill this step.'}{' '}
            You check everything and click Submit yourself; the job moves to History by itself.
          </p>
          <Link
            to="/settings"
            search={{ tab: 'extension' }}
            className="self-start text-accent underline underline-offset-2"
          >
            Set up the extension
          </Link>
        </section>
      ) : null}

      {/* the two things needed first: the form and the resume */}
      <div className="grid gap-2 sm:grid-cols-2">
        <Button asChild variant="primary">
          <a href={d.applyUrl} target="_blank" rel="noreferrer">
            Open the application <ExternalLink />
          </a>
        </Button>
        <Button asChild variant="secondary">
          <a href={d.resumeDownloadUrl} download>
            <Download /> {d.resumeFileName || 'Resume'}
          </a>
        </Button>
      </div>
      <p className="-mt-4 text-[13px] text-muted">
        Upload {it.resume.name} v{it.resume.versionNo}: the resume closest to this job.
        {it.matchReason ? ` ${it.matchReason}.` : ''}
      </p>

      {waiting ? <JobReferral jobId={it.job.id} /> : null}

      <CopyPanel d={d} />

      {it.reason === 'NEEDS_INPUT' && it.questions?.length ? (
        <section className="flex flex-col gap-2 rounded-xl border border-line p-4 text-sm">
          <p>
            {it.questions.length} question{it.questions.length === 1 ? '' : 's'} had no saved answer. Answer them once
            {bot
              ? ' and the bot tries this application again by itself.'
              : ' and the extension fills them in on every form.'}
          </p>
          <Button asChild variant="secondary" size="sm" className="self-start">
            <Link to="/questions">Answer the questions</Link>
          </Button>
        </section>
      ) : null}

      {it.hasScreenshot ? <Screenshot id={it.id} /> : null}

      <JobDescription text={d.jdSnapshot} />

      {waiting ? <Actions id={it.id} snoozed={it.status === 'SNOOZED'} onClose={onClose} /> : null}
    </div>
  )
}

function CopyPanel({ d }: { d: ManualDetails }) {
  const p = d.copyPanel
  const rows: [string, string | null | undefined][] = [
    ['Full name', p.fullName],
    ['Email', p.email],
    ['Phone', p.phone],
    ['LinkedIn', p.linkedIn],
    ['GitHub', p.gitHub],
    ['Portfolio', p.portfolio],
    ['Current city', p.currentCity],
    ['Notice period', p.noticePeriodDays != null ? `${p.noticePeriodDays} days` : null],
    ['Current CTC', p.currentCtcLpa != null ? formatLpa(p.currentCtcLpa) : null],
    ['Expected CTC', p.expectedCtcLpa != null ? formatLpa(p.expectedCtcLpa) : null],
  ]
  const filled = rows.filter((r): r is [string, string] => !!r[1])

  return (
    <section className="flex flex-col gap-3">
      <h3 className="text-sm font-semibold">Copy into the form</h3>
      {filled.length === 0 ? (
        <p className="text-sm text-muted">
          Your profile is empty.{' '}
          <Link to="/profile" className="text-accent hover:underline">
            Fill it in
          </Link>{' '}
          to copy from here.
        </p>
      ) : (
        <dl className="flex flex-col divide-y divide-line rounded-xl border border-line">
          {filled.map(([label, value]) => (
            <CopyRow key={label} label={label} value={value} />
          ))}
        </dl>
      )}

      {p.answers.length ? (
        <>
          <h3 className="mt-3 text-sm font-semibold">Prepared answers</h3>
          <dl className="flex flex-col divide-y divide-line rounded-xl border border-line">
            {p.answers.map((a, i) => (
              <CopyRow key={`${a.label}-${i}`} label={a.label} value={a.value} long />
            ))}
          </dl>
        </>
      ) : null}
    </section>
  )
}

function CopyRow({ label, value, long }: { label: string; value: string; long?: boolean }) {
  return (
    <div
      className={cn(
        'relative flex min-h-11 py-2.5 pr-12 pl-4',
        long ? 'flex-col justify-center gap-1' : 'items-center gap-4',
      )}
    >
      <dt className={cn('shrink-0 text-[13px] text-muted', !long && 'w-28')}>{label}</dt>
      <dd className="min-w-0 text-sm">
        <span className={cn('block', long ? 'break-words' : 'truncate')}>{value}</span>
        <span className="absolute top-1/2 right-1.5 -translate-y-1/2">
          <CopyButton value={value} label={label} />
        </span>
      </dd>
    </div>
  )
}

function Screenshot({ id }: { id: string }) {
  const [zoom, setZoom] = useState(false)
  return (
    <section className="flex flex-col gap-2">
      <h3 className="text-sm font-semibold">How the form looked</h3>
      <button
        type="button"
        onClick={() => setZoom(true)}
        className="group relative overflow-hidden rounded-xl border border-line"
      >
        <img
          src={screenshotUrl(id)}
          alt="The form as it was last filled"
          className="max-h-72 w-full object-cover object-top"
        />
        <span className="absolute right-3 bottom-3 inline-flex items-center gap-1.5 rounded-lg bg-overlay/90 px-2.5 py-1 text-xs opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100">
          <Maximize2 className="size-3.5" aria-hidden /> Full size
        </span>
      </button>
      <Dialog open={zoom} onOpenChange={setZoom}>
        <DialogContent title="Screenshot" description="The form as it was last filled." className="max-w-5xl">
          <div className="max-h-[75dvh] overflow-auto rounded-lg border border-line">
            <img src={screenshotUrl(id)} alt="Full screenshot of the form" className="w-full" />
          </div>
        </DialogContent>
      </Dialog>
    </section>
  )
}

function JobDescription({ text }: { text: string }) {
  const [open, setOpen] = useState(false)
  if (!text.trim()) return null
  return (
    <section className="flex flex-col gap-2">
      <h3 className="text-sm font-semibold">Job description</h3>
      <div className="relative">
        <div
          id="manual-jd"
          className={cn(
            'text-[13.5px] leading-relaxed whitespace-pre-line text-muted',
            !open && 'max-h-40 overflow-hidden',
          )}
        >
          {text}
        </div>
        {!open ? (
          <div className="pointer-events-none absolute inset-x-0 bottom-0 h-16 bg-gradient-to-t from-overlay to-transparent" />
        ) : null}
      </div>
      <Button
        variant="ghost"
        size="sm"
        className="self-start"
        aria-expanded={open}
        aria-controls="manual-jd"
        onClick={() => setOpen((o) => !o)}
      >
        <ChevronDown className={cn('transition-transform', open && 'rotate-180')} />
        {open ? 'Show less' : 'Show all'}
      </Button>
    </section>
  )
}

function Actions({ id, snoozed, onClose }: { id: string; snoozed: boolean; onClose: () => void }) {
  const applied = useMarkApplied()
  const skip = useSkip()
  const snooze = useSnooze()
  const fail = (e: unknown) => toast.error(errorMessage(e))

  return (
    <div className="fixed inset-x-0 bottom-0 flex flex-wrap items-center gap-2 border-t border-line bg-overlay/95 px-6 pt-4 pb-[max(16px,env(safe-area-inset-bottom))] backdrop-blur-xl sm:left-auto sm:w-full sm:max-w-[640px]">
      <Button
        variant="ghost"
        loading={skip.isPending}
        onClick={() =>
          skip.mutate(id, {
            onSuccess: () => {
              toast.success('Skipped', { description: 'It won’t come back.' })
              onClose()
            },
            onError: fail,
          })
        }
      >
        <Trash2 /> Skip
      </Button>
      {!snoozed ? (
        <Button
          variant="ghost"
          loading={snooze.isPending}
          onClick={() =>
            snooze.mutate(id, {
              onSuccess: () => {
                toast.success('Snoozed until tomorrow')
                onClose()
              },
              onError: fail,
            })
          }
        >
          <AlarmClock /> Tomorrow
        </Button>
      ) : null}
      <span className="flex-1" />
      <Button
        variant="primary"
        loading={applied.isPending}
        onClick={() =>
          applied.mutate(id, {
            onSuccess: () => {
              toast.success('Marked as applied', { description: 'It is in your history now.' })
              onClose()
            },
            onError: fail,
          })
        }
      >
        <Check /> I applied
      </Button>
    </div>
  )
}
