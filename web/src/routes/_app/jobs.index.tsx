import { useQuery } from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { Bell, Bookmark, Link2, Search as SearchIcon, SearchX, X } from 'lucide-react'
import { useEffect, useState } from 'react'

import { errorMessage } from '@/api/client'
import { CheckDialog } from '@/features/discover/check-dialog'
import { JobRow } from '@/features/discover/job-row'
import { type JobSearch, jobsQuery } from '@/features/discover/queries'
import { LeftToOpen, LockedNote } from '@/features/plan/locked'
import { isLocked, useFeature } from '@/features/plan/queries'
import { EXPERIENCE_BANDS, FRESHNESS, JOB_CATEGORIES, WORK_MODES } from '@/features/search/options'
import { searchOptionsQuery } from '@/features/search/queries'
import { cn } from '@/lib/cn'
import { formatNumber } from '@/lib/format'
import { Button } from '@/ui/button'
import { Checkbox } from '@/ui/checkbox'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Input } from '@/ui/input'
import { Page, PageHeader } from '@/ui/page'
import { Pager } from '@/ui/pager'
import { Panel } from '@/ui/panel'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/ui/tabs'

type View = 'all' | 'following' | 'saved'
interface Search {
  view?: View
  q?: string
  kind?: string
  city?: string
  mode?: string
  band?: string
  days?: number
  abroad?: boolean
  companyId?: string
  sort?: 'new'
  page?: number
  /** the Check a job dialog is open */
  check?: boolean
}

const text = (v: unknown) => (typeof v === 'string' && v ? v : typeof v === 'number' ? String(v) : undefined)
const count = (v: unknown, from: number) => (typeof v === 'number' && v >= from ? v : undefined)

export const Route = createFileRoute('/_app/jobs/')({
  validateSearch: (s: Record<string, unknown>): Search => ({
    view: s.view === 'all' || s.view === 'following' || s.view === 'saved' ? s.view : undefined,
    q: text(s.q),
    kind: text(s.kind),
    city: text(s.city),
    mode: text(s.mode),
    band: text(s.band),
    days: count(s.days, 1),
    abroad: s.abroad === true || undefined,
    companyId: text(s.companyId),
    sort: s.sort === 'new' ? 'new' : undefined,
    page: count(s.page, 2),
    check: s.check === true || undefined,
  }),
  component: JobsPage,
})

const ANY = 'any'
const withAny = (label: string, options: { value: string; label: string }[]) => [{ value: ANY, label }, ...options]

function JobsPage() {
  const search = Route.useSearch()
  const navigate = useNavigate({ from: '/jobs/' })
  const options = useQuery(searchOptionsQuery)
  const tab = search.view ?? 'mine'
  const page = search.page ?? 1

  const set = (next: Partial<Search>) =>
    void navigate({ search: (prev) => ({ ...prev, page: undefined, ...next }), replace: true })

  const check = (open: boolean) =>
    void navigate({ search: (prev) => ({ ...prev, check: open || undefined }), replace: true })

  const params: JobSearch = {
    q: search.q,
    mine: tab === 'mine' || undefined,
    saved: tab === 'saved' || undefined,
    followed: tab === 'following' || undefined,
    kinds: search.kind,
    cities: search.city,
    modes: search.mode,
    band: search.band,
    days: search.days,
    abroad: search.abroad,
    companyId: search.companyId,
    sort: search.sort,
    page: search.page,
  }
  const list = useQuery(jobsQuery(params))
  const follows = useFeature('FOLLOWS')
  const filtered = !!(
    search.q ||
    search.kind ||
    search.city ||
    search.mode ||
    search.band ||
    search.days ||
    search.abroad ||
    search.companyId
  )
  const clear = () => void navigate({ search: { view: search.view, sort: search.sort }, replace: true })
  const pick = (key: 'kind' | 'city' | 'mode' | 'band') => (v: string) => set({ [key]: v === ANY ? undefined : v })

  return (
    <Page>
      <PageHeader
        title="Find jobs"
        description="Every open job we read from company career pages, scored against your resume."
        actions={
          <Button size="sm" onClick={() => check(true)}>
            <Link2 /> Check a job you found
          </Button>
        }
      />

      <Tabs
        className="flex flex-col gap-5"
        value={tab}
        onValueChange={(v) => set({ view: v === 'mine' ? undefined : (v as View) })}
      >
        <TabsList>
          <TabsTrigger value="mine">For you</TabsTrigger>
          <TabsTrigger value="all">All jobs</TabsTrigger>
          <TabsTrigger value="following">Following</TabsTrigger>
          <TabsTrigger value="saved">Saved</TabsTrigger>
        </TabsList>

        <TabsContent value={tab} className="flex flex-col gap-4 outline-none">
          <div className="flex flex-col gap-2.5">
            <SearchBox value={search.q ?? ''} onSearch={(q) => set({ q: q || undefined })} />
            <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-3 lg:grid-cols-5">
              <Select
                aria-label="Kind of work"
                value={search.kind ?? ANY}
                onChange={pick('kind')}
                options={withAny(
                  tab === 'mine' ? 'Work: from my search' : 'Any kind of work',
                  JOB_CATEGORIES.map((c) => ({ value: c.value, label: c.label })),
                )}
              />
              <Select
                aria-label="City"
                value={search.city ?? ANY}
                onChange={pick('city')}
                options={withAny(
                  tab === 'mine' ? 'City: from my search' : 'Any city',
                  (options.data?.cities ?? []).map((c) => ({ value: c.key, label: c.name })),
                )}
              />
              <Select
                aria-label="Experience"
                value={search.band ?? ANY}
                onChange={pick('band')}
                options={withAny(tab === 'mine' ? 'Years: from my search' : 'Any experience', EXPERIENCE_BANDS)}
              />
              <Select
                aria-label="Work mode"
                value={search.mode ?? ANY}
                onChange={pick('mode')}
                options={withAny('Onsite or remote', WORK_MODES)}
              />
              <Select
                aria-label="Posted"
                value={search.days ? String(search.days) : ANY}
                onChange={(v) => set({ days: v === ANY ? undefined : Number(v) })}
                options={withAny(
                  'Last 30 days',
                  FRESHNESS.filter((f) => f.value !== '30'),
                )}
                className={cn(tab === 'saved' && 'hidden')}
              />
            </div>
            <div className="flex flex-wrap items-center gap-x-5 gap-y-2 text-[13px]">
              {tab !== 'saved' ? (
                <div className="flex items-center gap-2 text-muted">
                  <Checkbox
                    id="jobs-abroad"
                    checked={!!search.abroad}
                    onCheckedChange={(v) => set({ abroad: v === true || undefined })}
                  />
                  <label htmlFor="jobs-abroad" className="cursor-pointer">
                    Also outside India
                  </label>
                </div>
              ) : null}
              {filtered ? (
                <button
                  type="button"
                  onClick={clear}
                  className="inline-flex items-center gap-1 text-accent hover:underline"
                >
                  <X className="size-3.5" aria-hidden /> Clear filters
                </button>
              ) : null}
              <span className="flex-1" />
              <Select
                aria-label="Order"
                className="h-8 w-auto text-[13px]"
                value={search.sort ?? 'fit'}
                onChange={(v) => set({ sort: v === 'new' ? 'new' : undefined })}
                options={[
                  { value: 'fit', label: 'Best fit first' },
                  { value: 'new', label: 'Newest first' },
                ]}
              />
            </div>
          </div>

          {list.isPending ? (
            <ListSkeleton />
          ) : list.isError ? (
            <Panel>
              <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
            </Panel>
          ) : (
            <>
              {!list.data.resumeName ? (
                <Panel className="flex flex-wrap items-center justify-between gap-3 px-5 py-4 text-sm">
                  <span>Add a resume and confirm its skills to see how well each job fits you.</span>
                  <Button asChild size="sm" variant="primary">
                    <Link to="/resumes">Add a resume</Link>
                  </Button>
                </Panel>
              ) : list.data.total > 0 ? (
                <p className="text-[13px] text-muted" aria-live="polite">
                  <span className="font-medium text-fg">{formatNumber(list.data.total)}</span> jobs for{' '}
                  {list.data.resumeName}: {formatNumber(list.data.strong)} strong, {formatNumber(list.data.good)} good
                  and {formatNumber(list.data.fair)} fair fits
                </p>
              ) : null}
              <LeftToOpen feature="JOB_VIEWS" noun="jobs" />
              {tab === 'following' && isLocked(follows) ? (
                <LockedNote feature="FOLLOWS">Follow companies and hear when they post a job that fits you.</LockedNote>
              ) : null}
              {list.data.jobs.length === 0 ? (
                <Panel>
                  <NoJobs tab={tab} filtered={filtered} onClear={clear} onAll={() => set({ view: 'all' })} />
                </Panel>
              ) : (
                <Panel className={cn('p-1.5 transition-opacity', list.isPlaceholderData && 'opacity-60')}>
                  <ul aria-label="Jobs" className="flex flex-col divide-y divide-line">
                    {list.data.jobs.map((j) => (
                      <JobRow key={j.id} job={j} scored={!!list.data.resumeName} />
                    ))}
                  </ul>
                </Panel>
              )}
              {list.data.total > 0 ? (
                <Pager
                  page={page}
                  pages={Math.max(1, Math.ceil(list.data.total / list.data.pageSize))}
                  total={list.data.total}
                  onPage={(p) => {
                    set({ page: p > 1 ? p : undefined })
                    window.scrollTo({ top: 0 })
                  }}
                />
              ) : null}
            </>
          )}
        </TabsContent>
      </Tabs>
      <CheckDialog open={!!search.check} onOpenChange={check} />
    </Page>
  )
}

/** Searches a moment after typing stops, and at once on Enter. */
function SearchBox({ value, onSearch }: { value: string; onSearch: (q: string) => void }) {
  const [draft, setDraft] = useState(value)
  const [shown, setShown] = useState(value)
  if (value !== shown) {
    // changed from outside (Clear filters, the back button), not by typing here
    setShown(value)
    if (value !== draft.trim()) setDraft(value)
  }
  useEffect(() => {
    if (draft.trim() === value) return
    const t = setTimeout(() => onSearch(draft.trim()), 500)
    return () => clearTimeout(t)
  }, [draft, value, onSearch])
  return (
    <search className="relative">
      <form
        onSubmit={(e) => {
          e.preventDefault()
          onSearch(draft.trim())
        }}
      >
        <SearchIcon
          className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint"
          aria-hidden
        />
        <Input
          type="search"
          aria-label="Search by title or company"
          placeholder="Search by title or company"
          className="pl-9"
          maxLength={100}
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
        />
      </form>
    </search>
  )
}

function NoJobs({
  tab,
  filtered,
  onClear,
  onAll,
}: {
  tab: string
  filtered: boolean
  onClear: () => void
  onAll: () => void
}) {
  if (filtered) {
    return (
      <EmptyState
        icon={SearchX}
        title="No jobs with these filters"
        description="Take a filter off, or look further back."
        action={
          <Button size="sm" onClick={onClear}>
            Clear filters
          </Button>
        }
      />
    )
  }
  if (tab === 'following') {
    return (
      <EmptyState
        icon={Bell}
        title="No recent jobs at companies you follow"
        description="Press Follow on a job or a company. New jobs there that fit you can also come to your Telegram."
        action={
          <Button asChild size="sm">
            <Link to="/companies">Choose companies</Link>
          </Button>
        }
      />
    )
  }
  if (tab === 'saved') {
    return (
      <EmptyState
        icon={Bookmark}
        title="No saved jobs"
        description="Use the bookmark on any job to keep it here until it closes."
      />
    )
  }
  return (
    <EmptyState
      icon={SearchX}
      title="Nothing for your search right now"
      description="No open job has the kind of work, place and years your search asks for."
      action={
        tab === 'mine' ? (
          <Button size="sm" onClick={onAll}>
            See all jobs
          </Button>
        ) : null
      }
    />
  )
}

function ListSkeleton() {
  return (
    <Panel className="flex flex-col gap-1 p-1.5" aria-busy aria-label="Loading">
      {Array.from({ length: 6 }, (_, i) => (
        <div key={i} className="flex items-start gap-4 px-4 py-4">
          <Skeleton className="size-11 rounded-full" />
          <div className="flex flex-1 flex-col gap-2">
            <Skeleton className="h-4 w-2/5" />
            <Skeleton className="h-3 w-3/5" />
            <Skeleton className="h-5 w-1/2" />
          </div>
        </div>
      ))}
    </Panel>
  )
}
