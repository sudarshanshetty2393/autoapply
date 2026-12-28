import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { Download, History, Search, X } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Bar, BarChart, ResponsiveContainer, Tooltip, XAxis } from 'recharts'

import { errorMessage } from '@/api/client'
import { useBot } from '@/features/bot/use-bot'
import {
  type Application,
  applicationsQuery,
  exportUrl,
  type HistoryFilters,
  statsQuery,
} from '@/features/history/queries'
import { APP_STATUS, APP_STATUSES } from '@/features/history/status'
import { resumesQuery } from '@/features/resumes/queries'
import { cn } from '@/lib/cn'
import { formatDate, formatWhen } from '@/lib/format'
import { useNow } from '@/lib/use-now'
import { Button } from '@/ui/button'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Input } from '@/ui/input'
import { Page, PageHeader } from '@/ui/page'
import { Pager } from '@/ui/pager'
import { Panel } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { Segmented } from '@/ui/segmented'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { Monogram } from '@/ui/monogram'

const PAGE_SIZE = 25
const ANY = 'ANY'
const STATS_DAYS = [
  { value: '30', label: '30 days' },
  { value: '90', label: '90 days' },
  { value: '365', label: 'A year' },
]
const isDate = (v: unknown): v is string => typeof v === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(v)
const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined)

interface Search extends HistoryFilters {
  page?: number
  days?: string
}

export const Route = createFileRoute('/_app/history/')({
  validateSearch: (s: Record<string, unknown>): Search => ({
    dryRun: s.dryRun === 'true' ? 'true' : undefined,
    company: str(s.company),
    status: APP_STATUSES.includes(s.status as Application['status']) ? (s.status as string) : undefined,
    resumeId: str(s.resumeId),
    from: isDate(s.from) ? s.from : undefined,
    to: isDate(s.to) ? s.to : undefined,
    page: typeof s.page === 'number' && s.page > 1 ? s.page : undefined,
    days: STATS_DAYS.some((d) => d.value === s.days) ? (s.days as string) : undefined,
  }),
  component: HistoryPage,
})

function HistoryPage() {
  const search = Route.useSearch()
  const navigate = useNavigate({ from: '/history/' })
  const set = (next: Partial<Search>) =>
    void navigate({ search: (prev) => ({ ...prev, page: undefined, ...next }), replace: true })

  const bot = useBot()
  // no dry runs to look at while the bot is off
  const dryRun = (bot && search.dryRun) || 'false'
  const filters: HistoryFilters = {
    dryRun,
    company: search.company,
    status: search.status,
    resumeId: search.resumeId,
    from: search.from,
    to: search.to,
  }
  const filtered = !!(search.company || search.status || search.resumeId || search.from || search.to)

  return (
    <Page>
      <PageHeader
        title="History"
        description="Every application, what was sent, and what happened next. Update the status when a company replies; the response rates below come from that."
        actions={
          <Button asChild variant="secondary" size="sm">
            <a href={exportUrl(filters)} download>
              <Download /> Export CSV
            </a>
          </Button>
        }
      />

      {bot ? (
        <Segmented
          label="Show"
          value={dryRun}
          onChange={(v) => set({ dryRun: v === 'true' ? 'true' : undefined, status: undefined })}
          options={[
            { value: 'false', label: 'Sent applications' },
            { value: 'true', label: 'Dry runs' },
          ]}
          className="self-start"
        />
      ) : null}

      <StatsPanel dryRun={dryRun} days={Number(search.days ?? 30)} onDays={(d) => set({ days: d })} />

      <Filters search={search} dryRun={dryRun} filtered={filtered} set={set} />

      <ApplicationsList
        filters={filters}
        filtered={filtered}
        page={search.page ?? 1}
        onPage={(page) => void navigate({ search: (prev) => ({ ...prev, page }), replace: true })}
        onSeeDryRuns={() => set({ dryRun: 'true' })}
      />
    </Page>
  )
}

function StatsPanel({ dryRun, days, onDays }: { dryRun: 'true' | 'false'; days: number; onDays: (d: string) => void }) {
  const stats = useQuery({ ...statsQuery({ days, dryRun }), placeholderData: keepPreviousData })
  const s = stats.data
  const sent = dryRun === 'false'
  const now = useNow(60_000)

  const rows = (() => {
    if (!s) return []
    const byDate = new Map(s.perDay.map((d) => [d.date, d.count]))
    return Array.from({ length: days }, (_, i) => {
      const d = new Date(now)
      d.setDate(d.getDate() - (days - 1 - i))
      const key = d.toLocaleDateString('en-CA')
      return { key, label: formatDate(d.toISOString()), count: byDate.get(key) ?? 0 }
    })
  })()

  if (stats.isError && !s)
    return (
      <Panel>
        <ErrorState message={errorMessage(stats.error)} onRetry={() => void stats.refetch()} />
      </Panel>
    )

  return (
    <Panel className="grid gap-0 overflow-hidden lg:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)]">
      <div className="flex flex-col gap-4 p-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="flex flex-wrap gap-x-8 gap-y-3">
            <Stat label={sent ? 'Sent' : 'Dry runs'} value={s?.total} />
            {sent ? (
              <>
                <Stat label="Heard back" value={s?.responded} />
                <Stat label="Response rate" value={s?.responseRate} suffix="%" accent />
              </>
            ) : null}
          </div>
          <Segmented label="Period" value={String(days)} onChange={onDays} options={STATS_DAYS} />
        </div>
        <div className="h-36" aria-hidden>
          {s ? (
            <ResponsiveContainer width="100%" height="100%">
              <BarChart
                data={rows}
                margin={{ top: 4, right: 0, bottom: 0, left: 0 }}
                barCategoryGap="18%"
                accessibilityLayer={false}
              >
                <XAxis dataKey="label" hide />
                <Tooltip
                  cursor={{ fill: 'var(--raised)', opacity: 0.6 }}
                  formatter={(v) => [v, sent ? 'Sent' : 'Dry runs']}
                  contentStyle={{
                    background: 'var(--overlay)',
                    border: '1px solid var(--line)',
                    borderRadius: 10,
                    fontSize: 12,
                    color: 'var(--fg)',
                  }}
                  labelStyle={{ color: 'var(--muted)' }}
                />
                <Bar dataKey="count" fill="var(--accent)" radius={[3, 3, 0, 0]} minPointSize={2} />
              </BarChart>
            </ResponsiveContainer>
          ) : (
            <Skeleton className="size-full" />
          )}
        </div>
      </div>

      <div className="flex flex-col gap-5 border-t border-line bg-raised/40 p-5 lg:border-t-0 lg:border-l">
        <RateList title="By resume" rows={s?.perResume} sent={sent} />
        <RateList title="By company tier" rows={s?.perTier} sent={sent} />
      </div>
    </Panel>
  )
}

function Stat({ label, value, suffix, accent }: { label: string; value?: number; suffix?: string; accent?: boolean }) {
  return (
    <div className="flex flex-col gap-0.5">
      <span className="text-xs text-muted">{label}</span>
      {value == null ? (
        <Skeleton className="h-8 w-14" />
      ) : (
        <span className={cn('font-display text-[28px] leading-none font-bold tabular-nums', accent && 'text-accent')}>
          {Number(value.toFixed(1))}
          {suffix ? <span className="ml-0.5 text-lg text-muted">{suffix}</span> : null}
        </span>
      )}
    </div>
  )
}

function RateList({
  title,
  rows,
  sent,
}: {
  title: string
  rows?: { key: string; name: string; total: number; responseRate: number }[]
  sent: boolean
}) {
  const max = Math.max(1, ...(rows ?? []).map((r) => r.total))
  return (
    <section className="flex flex-col gap-2.5">
      <h3 className="text-xs font-medium tracking-wide text-faint uppercase">{title}</h3>
      {!rows ? (
        <Skeleton className="h-10" />
      ) : rows.length === 0 ? (
        <p className="text-[13px] text-faint">Nothing in this period.</p>
      ) : (
        <ul className="flex flex-col gap-2">
          {rows.map((r) => (
            <li key={r.key} className="flex flex-col gap-1">
              <div className="flex items-baseline justify-between gap-3 text-[13px]">
                <span className="truncate">{r.name}</span>
                <span className="shrink-0 text-muted tabular-nums">
                  {r.total}
                  {sent ? ` · ${Number(r.responseRate.toFixed(1))}% replied` : ''}
                </span>
              </div>
              <div className="h-1.5 overflow-hidden rounded-full bg-raised">
                <div
                  className="h-full rounded-full bg-accent/70"
                  style={{ width: `${Math.max(4, (r.total / max) * 100)}%` }}
                />
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

function Filters({
  search,
  dryRun,
  filtered,
  set,
}: {
  search: Search
  dryRun: 'true' | 'false'
  filtered: boolean
  set: (next: Partial<Search>) => void
}) {
  const resumes = useQuery(resumesQuery)
  const [company, setCompany] = useState(search.company ?? '')

  // the URL follows the box 300ms after typing stops
  useEffect(() => {
    if ((search.company ?? '') === company.trim()) return
    const t = setTimeout(() => set({ company: company.trim() || undefined }), 300)
    return () => clearTimeout(t)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [company])

  return (
    <div className="flex flex-wrap items-center gap-2">
      <div className="relative min-w-[220px] flex-1 sm:max-w-xs">
        <Search
          className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint"
          aria-hidden
        />
        <Input
          value={company}
          onChange={(e) => setCompany(e.target.value)}
          placeholder="Company"
          aria-label="Company"
          className="pl-9"
        />
      </div>
      {dryRun === 'false' ? (
        <Select
          value={search.status ?? ANY}
          onChange={(v) => set({ status: v === ANY ? undefined : v })}
          options={[
            { value: ANY, label: 'Any status' },
            ...APP_STATUSES.map((s) => ({ value: s, label: APP_STATUS[s].label })),
          ]}
          className="w-40"
          aria-label="Status"
        />
      ) : null}
      <Select
        value={search.resumeId ?? ANY}
        onChange={(v) => set({ resumeId: v === ANY ? undefined : v })}
        options={[
          { value: ANY, label: 'Any resume' },
          ...(resumes.data?.resumes ?? []).map((r) => ({ value: r.id, label: r.name })),
        ]}
        className="w-44"
        aria-label="Resume"
      />
      <div className="flex items-center gap-1.5">
        <Input
          type="date"
          aria-label="From"
          value={search.from ?? ''}
          max={search.to}
          onChange={(e) => set({ from: e.target.value || undefined })}
          className="w-[150px]"
        />
        <span className="text-faint">–</span>
        <Input
          type="date"
          aria-label="To"
          value={search.to ?? ''}
          min={search.from}
          onChange={(e) => set({ to: e.target.value || undefined })}
          className="w-[150px]"
        />
      </div>
      {filtered ? (
        <Button
          variant="ghost"
          size="sm"
          onClick={() => {
            setCompany('')
            set({ company: undefined, status: undefined, resumeId: undefined, from: undefined, to: undefined })
          }}
        >
          <X /> Clear
        </Button>
      ) : null}
    </div>
  )
}

function ApplicationsList({
  filters,
  filtered,
  page,
  onPage,
  onSeeDryRuns,
}: {
  filters: HistoryFilters
  filtered: boolean
  page: number
  onPage: (p: number) => void
  onSeeDryRuns: () => void
}) {
  const bot = useBot()
  const list = useQuery({
    ...applicationsQuery({ ...filters, page, pageSize: PAGE_SIZE }),
    placeholderData: keepPreviousData,
  })

  if (list.isPending)
    return (
      <Panel className="flex flex-col divide-y divide-line">
        {Array.from({ length: 6 }, (_, i) => (
          <div key={i} className="flex items-center gap-4 px-5 py-4">
            <Skeleton className="size-9 rounded-full" />
            <div className="flex flex-1 flex-col gap-2">
              <Skeleton className="h-4 w-1/3" />
              <Skeleton className="h-3 w-1/5" />
            </div>
            <Skeleton className="h-6 w-20 rounded-full" />
          </div>
        ))}
      </Panel>
    )

  if (list.isError)
    return (
      <Panel>
        <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
      </Panel>
    )

  const { applications, total } = list.data
  if (applications.length === 0)
    return (
      <Panel>
        <EmptyState
          icon={History}
          title={
            filtered
              ? 'Nothing matches these filters'
              : filters.dryRun === 'true'
                ? 'No dry runs yet'
                : 'No applications sent yet'
          }
          description={
            filtered
              ? 'Try a wider date range or clear the filters.'
              : filters.dryRun === 'true'
                ? 'Dry runs fill every form without pressing submit. They show up here once the bot starts applying.'
                : !bot
                  ? 'Mark a job applied in Apply by hand, or submit it with the extension open, and it shows up here.'
                  : 'Dry run is on, so nothing has been submitted. Turn it off in Settings when the dry runs look right.'
          }
          action={
            bot && !filtered && filters.dryRun !== 'true' ? (
              <Button variant="secondary" onClick={onSeeDryRuns}>
                See dry runs
              </Button>
            ) : undefined
          }
        />
      </Panel>
    )

  return (
    <div className={cn('flex flex-col gap-3 transition-opacity', list.isPlaceholderData && 'opacity-60')}>
      <Panel className="overflow-hidden">
        <table className="w-full text-sm">
          <thead className="hidden border-b border-line text-left text-xs text-faint md:table-header-group">
            <tr>
              <th className="py-3 pr-3 pl-5 font-medium">Role</th>
              <th className="px-3 py-3 font-medium">Status</th>
              <th className="px-3 py-3 font-medium">Resume</th>
              <th className="py-3 pr-5 pl-3 text-right font-medium">Applied</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-line">
            {applications.map((a) => (
              <Row key={a.id} a={a} />
            ))}
          </tbody>
        </table>
      </Panel>
      <Pager page={page} pages={Math.max(1, Math.ceil(total / PAGE_SIZE))} total={total} onPage={onPage} />
    </div>
  )
}

function Row({ a }: { a: Application }) {
  const st = APP_STATUS[a.status]
  return (
    <tr className="group relative grid grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-3 px-4 py-3.5 transition-colors hover:bg-raised/50 md:table-row md:p-0">
      <td className="row-span-2 md:py-3.5 md:pr-3 md:pl-5">
        <div className="flex items-center gap-3">
          <Monogram name={a.company} />
          <div className="hidden min-w-0 flex-col md:flex">
            <RoleLink a={a} />
          </div>
        </div>
      </td>
      <td className="min-w-0 md:hidden">
        <RoleLink a={a} />
      </td>
      <td className="md:px-3 md:py-3.5">
        {a.isDryRun ? <Pill tone="accent">Dry run</Pill> : <Pill tone={st.tone}>{st.label}</Pill>}
      </td>
      <td className="col-start-2 truncate text-[13px] text-muted md:px-3 md:py-3.5">
        {a.resume.name} <span className="text-faint">v{a.resume.versionNo}</span>
        {a.resume.tailored ? <span className="text-faint"> · tailored</span> : null}
      </td>
      <td className="text-right text-[13px] whitespace-nowrap text-muted tabular-nums md:py-3.5 md:pr-5 md:pl-3">
        <span title={formatDate(a.appliedAt)}>{formatWhen(a.appliedAt)}</span>
      </td>
    </tr>
  )
}

function RoleLink({ a }: { a: Application }) {
  return (
    <Link
      to="/history/$id"
      params={{ id: a.id }}
      className="flex min-w-0 flex-col outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-accent/50"
    >
      <span className="truncate font-medium">{a.jobTitle}</span>
      <span className="truncate text-[13px] text-muted">
        {a.company}
        {a.locations ? ` · ${a.locations}` : ''}
      </span>
    </Link>
  )
}
