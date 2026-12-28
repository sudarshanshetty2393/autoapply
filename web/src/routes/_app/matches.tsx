import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { Keyboard, Radar, SearchX, SlidersHorizontal } from 'lucide-react'
import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'

import { api, errorMessage, unwrap } from '@/api/client'
import { approveLabel, useApprovedToast, useBot } from '@/features/bot/use-bot'
import { dashboardQuery } from '@/features/dashboard/queries'
import { MatchDrawer } from '@/features/matches/match-drawer'
import { MatchRow } from '@/features/matches/match-row'
import { type Match, matchesQuery, skippedQuery } from '@/features/matches/queries'
import { type MatchTab, matchTabs, SKIP_STAGES, TABS } from '@/features/matches/status'
import { useReviewKeys } from '@/features/matches/use-review-keys'
import { LeftToOpen, LockedNote } from '@/features/plan/locked'
import { SetupGapState } from '@/features/onboarding/setup-gap'
import { useSetupGap } from '@/features/onboarding/use-setup-gap'
import { formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Kbd } from '@/ui/kbd'
import { Page, PageHeader } from '@/ui/page'
import { Pager } from '@/ui/pager'
import { Panel } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { Segmented } from '@/ui/segmented'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/ui/tabs'
import { toast } from '@/ui/toaster'

const PAGE_SIZE = 25
const isTab = (v: unknown): v is MatchTab => TABS.some((t) => t.key === v)

interface Search {
  tab?: MatchTab
  page?: number
  id?: string
  stage?: string
  sort?: 'new'
}

export const Route = createFileRoute('/_app/matches')({
  validateSearch: (s: Record<string, unknown>): Search => ({
    tab: isTab(s.tab) ? s.tab : undefined,
    page: typeof s.page === 'number' && s.page > 1 ? s.page : undefined,
    id: typeof s.id === 'string' ? s.id : undefined,
    stage: typeof s.stage === 'string' && s.stage ? s.stage : undefined,
    sort: s.sort === 'new' ? 'new' : undefined,
  }),
  component: MatchesPage,
})

function MatchesPage() {
  const search = Route.useSearch()
  const navigate = useNavigate({ from: '/matches' })
  const bot = useBot()
  const tabs = matchTabs(bot)
  const tab = tabs.find((t) => t.key === search.tab)?.key ?? 'review'
  const dashboard = useQuery(dashboardQuery)
  const [help, setHelp] = useState(false)

  const set = (next: Partial<Search>) => void navigate({ search: (prev) => ({ ...prev, ...next }), replace: true })
  const counts: Partial<Record<MatchTab, number>> = {
    review: dashboard.data?.waiting.review,
    queued: bot ? dashboard.data?.waiting.queued : undefined,
  }

  return (
    <Page>
      <PageHeader
        title="Matches"
        description={`Every open job that passes your filters, even a loose fit. You decide which ones ${bot ? 'go to the apply queue' : 'to apply to'}.`}
        actions={
          <>
            <Button variant="ghost" size="sm" className="hidden sm:inline-flex" onClick={() => setHelp(true)}>
              <Keyboard /> Shortcuts
            </Button>
            <Button asChild variant="secondary" size="sm">
              <Link to="/search">
                <SlidersHorizontal /> Search settings
              </Link>
            </Button>
          </>
        }
      />

      <Tabs
        className="flex flex-col gap-6"
        value={tab}
        onValueChange={(v) => set({ tab: v as MatchTab, page: undefined, stage: undefined })}
      >
        <TabsList>
          {tabs.map((t) => (
            <TabsTrigger key={t.key} value={t.key} count={counts[t.key]}>
              {t.label}
            </TabsTrigger>
          ))}
        </TabsList>
        <TabsContent value={tab} className="flex flex-col gap-6 outline-none">
          {tab === 'skipped' ? (
            <SkippedList
              stage={search.stage}
              page={search.page ?? 1}
              onStage={(stage) => set({ stage: stage || undefined, page: undefined })}
              onPage={(page) => set({ page })}
            />
          ) : (
            <MatchList
              key={tab}
              tab={tab}
              page={search.page ?? 1}
              sort={search.sort}
              onSort={(sort) => set({ sort, page: undefined })}
              onPage={(page) => set({ page })}
              onOpen={(id) => set({ id })}
              onHelp={() => setHelp(true)}
              drawerOpen={!!search.id}
            />
          )}
        </TabsContent>
      </Tabs>

      <MatchDrawer id={search.id} onClose={() => set({ id: undefined })} />
      <ShortcutsDialog open={help} onOpenChange={setHelp} />
    </Page>
  )
}

/** Approve or reject from the list: the row leaves at once and comes back if the server refuses. */
function useDecide(listKey: readonly unknown[]) {
  const qc = useQueryClient()
  const approved = useApprovedToast()
  return useMutation({
    mutationFn: ({ id, approve }: { id: string; approve: boolean }) =>
      approve
        ? unwrap(api.POST('/api/v1/jobs/matched/{id}/approve', { params: { path: { id } }, body: {} }))
        : unwrap(api.POST('/api/v1/jobs/matched/{id}/reject', { params: { path: { id } } })),
    onMutate: async ({ id }) => {
      await qc.cancelQueries({ queryKey: listKey })
      const before = qc.getQueryData<{ matches: Match[]; total: number }>(listKey)
      if (before) {
        qc.setQueryData(listKey, {
          ...before,
          matches: before.matches.filter((m) => m.id !== id),
          total: before.total - 1,
        })
      }
      return { before }
    },
    onError: (err, _v, ctx) => {
      if (ctx?.before) qc.setQueryData(listKey, ctx.before)
      toast.error(errorMessage(err))
    },
    onSuccess: (_d, { approve }) => (approve ? approved() : toast.success('Rejected')),
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: ['matches'] })
      void qc.invalidateQueries({ queryKey: ['dashboard'] })
      void qc.invalidateQueries({ queryKey: ['manual'] })
    },
  })
}

function MatchList({
  tab,
  page,
  sort,
  onSort,
  onPage,
  onOpen,
  onHelp,
  drawerOpen,
}: {
  tab: Exclude<MatchTab, 'skipped'>
  page: number
  sort?: 'new'
  onSort: (s: 'new' | undefined) => void
  onPage: (p: number) => void
  onOpen: (id: string) => void
  onHelp: () => void
  drawerOpen: boolean
}) {
  const statuses = matchTabs(useBot()).find((t) => t.key === tab)!.statuses
  const q = matchesQuery({ status: statuses, sort, page, pageSize: PAGE_SIZE })
  const list = useQuery({ ...q, placeholderData: keepPreviousData })
  const decide = useDecide(q.queryKey)
  const reviewing = tab === 'review'
  const setupGap = useSetupGap()
  const reduce = useReducedMotion()
  const [index, setIndex] = useState(0)
  const rows = useRef<(HTMLDivElement | null)[]>([])
  const matches = useMemo(() => list.data?.matches ?? [], [list.data])

  // keep the keyboard cursor on the list after rows leave
  const cursor = Math.min(index, Math.max(0, matches.length - 1))
  useEffect(() => {
    rows.current[cursor]?.scrollIntoView({ block: 'nearest' })
  }, [cursor])

  const at = useCallback((i: number) => matches[Math.min(i, matches.length - 1)], [matches])
  useReviewKeys({
    count: matches.length,
    index: cursor,
    setIndex,
    enabled: !drawerOpen,
    onOpen: (i) => at(i) && onOpen(at(i)!.id),
    onApprove: reviewing
      ? (i) => {
          const m = at(i)
          if (m?.locked)
            onOpen(m.id) // open it first
          else if (m) decide.mutate({ id: m.id, approve: true })
        }
      : undefined,
    onReject: reviewing ? (i) => at(i) && decide.mutate({ id: at(i)!.id, approve: false }) : undefined,
    onHelp,
  })

  if (list.isPending) return <ListSkeleton />
  if (list.isError)
    return (
      <Panel>
        <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
      </Panel>
    )

  if (matches.length === 0) {
    return (
      <Panel>
        {setupGap && reviewing ? (
          <SetupGapState />
        ) : (
          <EmptyState
            icon={Radar}
            title={reviewing ? 'You are all caught up' : 'Nothing here yet'}
            description={
              reviewing
                ? 'New matches arrive after each crawl. If nothing ever shows up, your filters may be too strict.'
                : 'Matches move here as they are approved and applied to.'
            }
            action={
              reviewing ? (
                <Button asChild variant="secondary" size="sm">
                  <Link to="/matches" search={{ tab: 'skipped' }}>
                    See what was skipped and why
                  </Link>
                </Button>
              ) : null
            }
          />
        )}
      </Panel>
    )
  }

  const total = list.data!.total
  const pages = Math.max(1, Math.ceil(total / PAGE_SIZE))

  return (
    <div className="flex flex-col gap-3">
      {reviewing ? <LeftToOpen feature="MATCH_VIEWS" noun="matches" /> : null}
      <div className="flex items-center justify-between gap-4">
        <p className="hidden items-center gap-1.5 text-[13px] text-faint sm:flex">
          {reviewing ? (
            <>
              <Kbd>j</Kbd>
              <Kbd>k</Kbd> to move, <Kbd>a</Kbd> to approve, <Kbd>r</Kbd> to reject, <Kbd>↵</Kbd> to open
            </>
          ) : null}
        </p>
        <Select
          aria-label="Order"
          className="h-8 w-auto text-[13px]"
          value={sort ?? 'close'}
          onChange={(v) => onSort(v === 'new' ? 'new' : undefined)}
          options={[
            { value: 'close', label: 'Closest to my resume first' },
            { value: 'new', label: 'Newest first' },
          ]}
        />
      </div>
      <Panel className="p-1.5">
        <ul aria-label="Matches" className="flex flex-col">
          <AnimatePresence initial={false}>
            {matches.map((m, i) => (
              <motion.li
                key={m.id}
                layout={!reduce}
                exit={reduce ? undefined : { opacity: 0, height: 0, transition: { duration: 0.2 } }}
              >
                <MatchRow
                  ref={(el) => {
                    rows.current[i] = el
                  }}
                  match={m}
                  focused={i === cursor}
                  reviewing={reviewing}
                  onFocus={() => setIndex(i)}
                  onOpen={() => onOpen(m.id)}
                  onApprove={() => decide.mutate({ id: m.id, approve: true })}
                  onReject={() => decide.mutate({ id: m.id, approve: false })}
                />
              </motion.li>
            ))}
          </AnimatePresence>
        </ul>
      </Panel>
      <Pager page={page} pages={pages} total={total} onPage={onPage} />
    </div>
  )
}

/** TitleCounts: most jobs are skipped for their title; they are counted per reason, and only the newest listed. */
function TitleCounts({ counts }: { counts: { reason: string; jobs: number }[] }) {
  const total = counts.reduce((n, c) => n + c.jobs, 0)
  return (
    <Panel className="flex flex-col gap-2 px-5 py-4">
      <p className="text-sm">
        <span className="font-medium tabular-nums">{total.toLocaleString('en-IN')}</span> jobs skipped for their title
        in the last 30 days
      </p>
      <ul className="flex flex-col gap-1 text-[13px] text-muted">
        {counts.slice(0, 8).map((c) => (
          <li key={c.reason} className="flex justify-between gap-4">
            <span className="min-w-0 truncate">{c.reason}</span>
            <span className="shrink-0 tabular-nums">{c.jobs.toLocaleString('en-IN')}</span>
          </li>
        ))}
      </ul>
      <p className="text-[12.5px] text-faint">Only the newest title skips are listed below as examples.</p>
    </Panel>
  )
}

function SkippedList({
  stage,
  page,
  onStage,
  onPage,
}: {
  stage?: string
  page: number
  onStage: (s: string) => void
  onPage: (p: number) => void
}) {
  const list = useQuery({ ...skippedQuery({ stage, page, pageSize: PAGE_SIZE }), placeholderData: keepPreviousData })
  const label = (v: string) => SKIP_STAGES.find((s) => s.value === v)?.label ?? v

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-2">
        <p className="text-sm text-muted">
          Jobs your filters left out, with the reason. Useful when you expect more matches.
        </p>
        <Segmented
          label="Skipped at"
          value={stage ?? ''}
          onChange={onStage}
          options={SKIP_STAGES}
          className="self-start"
        />
      </div>
      {list.data?.titleCounts.length && (!stage || stage === 'TITLE') ? (
        <TitleCounts counts={list.data.titleCounts} />
      ) : null}
      {list.isPending ? (
        <ListSkeleton />
      ) : list.isError ? (
        <Panel>
          <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
        </Panel>
      ) : list.data.locked ? (
        <LockedNote feature="SKIPPED_JOBS">
          {list.data.total.toLocaleString('en-IN')} jobs were left out. See each one, with the reason.
        </LockedNote>
      ) : list.data.skipped.length === 0 ? (
        <Panel>
          <EmptyState
            icon={SearchX}
            title="Nothing skipped here"
            description="Jobs your filters leave out are listed here with the reason."
          />
        </Panel>
      ) : (
        <>
          <Panel className="divide-y divide-line">
            {list.data.skipped.map((s) => (
              <div
                key={`${s.jobId}-${s.searchProfileId}`}
                className="flex flex-wrap items-start gap-x-4 gap-y-1.5 px-5 py-3.5"
              >
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">{s.jobTitle}</p>
                  <p className="text-[13px] text-muted">{s.reason}</p>
                </div>
                <div className="flex items-center gap-2 text-[12.5px] text-faint">
                  <span>{s.company}</span>
                  <Pill>{label(s.stage)}</Pill>
                  <span className="hidden sm:inline">{formatWhen(s.updatedAt)}</span>
                </div>
              </div>
            ))}
          </Panel>
          <Pager
            page={page}
            pages={Math.max(1, Math.ceil(list.data.total / PAGE_SIZE))}
            total={list.data.total}
            onPage={onPage}
          />
        </>
      )}
    </div>
  )
}

function ListSkeleton() {
  return (
    <Panel className="flex flex-col gap-1 p-1.5" aria-busy aria-label="Loading">
      {Array.from({ length: 6 }, (_, i) => (
        <div key={i} className="flex items-center gap-4 px-4 py-3.5">
          <Skeleton className="size-11 rounded-xl" />
          <div className="flex flex-1 flex-col gap-2">
            <Skeleton className="h-4 w-2/5" />
            <Skeleton className="h-3 w-3/5" />
          </div>
          <Skeleton className="h-8 w-20" />
        </div>
      ))}
    </Panel>
  )
}

function ShortcutsDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (o: boolean) => void }) {
  const bot = useBot()
  const rows: [string[], string][] = [
    [['j', '↓'], 'Next match'],
    [['k', '↑'], 'Previous match'],
    [['a'], approveLabel(bot)],
    [['r'], 'Reject'],
    [['↵', 'o'], 'Open the details'],
    [['?'], 'Show these shortcuts'],
  ]
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent title="Keyboard shortcuts" description="Review a long list without touching the mouse.">
        <dl className="flex flex-col divide-y divide-line">
          {rows.map(([keys, what]) => (
            <div key={what} className="flex items-center justify-between py-2.5 text-sm">
              <dt className="text-muted">{what}</dt>
              <dd className="flex gap-1">
                {keys.map((k) => (
                  <Kbd key={k}>{k}</Kbd>
                ))}
              </dd>
            </div>
          ))}
        </dl>
      </DialogContent>
    </Dialog>
  )
}
