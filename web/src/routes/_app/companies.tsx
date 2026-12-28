import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { Bot, Building2, CheckCircle2, Hand, Link2, Plus, Search } from 'lucide-react'
import { useEffect, useState } from 'react'

import { errorMessage } from '@/api/client'
import { useBot } from '@/features/bot/use-bot'
import { CompanyDrawer } from '@/features/companies/company-drawer'
import {
  appliesByHand,
  ATS_LABEL,
  COMPANY_TYPES,
  type Company,
  companiesQuery,
  CRAWL,
  useAddCompany,
} from '@/features/companies/queries'
import { LockedNote } from '@/features/plan/locked'
import { isLocked, useFeature } from '@/features/plan/queries'
import { cn } from '@/lib/cn'
import { formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Page, PageHeader } from '@/ui/page'
import { Pager } from '@/ui/pager'
import { Panel } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'
import { Monogram } from '@/ui/monogram'

const PAGE_SIZE = 30
const ANY = 'ANY'
const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined)

interface Search {
  q?: string
  ats?: string
  type?: string
  page?: number
  id?: string
}

export const Route = createFileRoute('/_app/companies')({
  validateSearch: (s: Record<string, unknown>): Search => ({
    q: str(s.q),
    ats: str(s.ats),
    type: str(s.type),
    page: typeof s.page === 'number' && s.page > 1 ? s.page : undefined,
    id: str(s.id),
  }),
  component: CompaniesPage,
})

function CompaniesPage() {
  const search = Route.useSearch()
  const navigate = useNavigate({ from: '/companies' })
  const set = (next: Partial<Search>) => void navigate({ search: (prev) => ({ ...prev, ...next }), replace: true })
  const [adding, setAdding] = useState(false)
  const [q, setQ] = useState(search.q ?? '')
  const page = search.page ?? 1
  const canAdd = !isLocked(useFeature('ADD_COMPANY'))
  const list = useQuery({
    ...companiesQuery({ q: search.q, ats: search.ats, type: search.type, page, pageSize: PAGE_SIZE }),
    placeholderData: keepPreviousData,
  })

  useEffect(() => {
    if ((search.q ?? '') === q.trim()) return
    const t = setTimeout(() => set({ q: q.trim() || undefined, page: undefined }), 300)
    return () => clearTimeout(t)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [q])

  return (
    <Page>
      <PageHeader
        title="Companies"
        description="The companies whose job boards are checked for openings. Everyone shares this list; add any company by its careers page."
        actions={
          <Button variant="primary" disabled={!canAdd} onClick={() => setAdding(true)}>
            <Plus /> Add company
          </Button>
        }
      />
      {canAdd ? null : <LockedNote feature="ADD_COMPANY">Add any company by its careers page.</LockedNote>}

      <div className="flex flex-wrap items-center gap-2">
        <div className="relative min-w-[220px] flex-1 sm:max-w-xs">
          <Search
            className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint"
            aria-hidden
          />
          <Input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Search companies"
            aria-label="Search companies"
            className="pl-9"
          />
        </div>
        <Select
          value={search.type ?? ANY}
          onChange={(v) => set({ type: v === ANY ? undefined : v, page: undefined })}
          options={[{ value: ANY, label: 'Any kind' }, ...COMPANY_TYPES]}
          className="w-36"
          aria-label="Kind of company"
        />
        <Select
          value={search.ats ?? ANY}
          onChange={(v) => set({ ats: v === ANY ? undefined : v, page: undefined })}
          options={[
            { value: ANY, label: 'Any job board' },
            ...[
              'GREENHOUSE',
              'LEVER',
              'ASHBY',
              'WORKDAY',
              'KEKA',
              'EIGHTFOLD',
              'ORACLE_HCM',
              'PHENOM',
              'CAREERS_SITE',
              'JOB_FEED',
              'AMAZON',
              'SMARTRECRUITERS',
            ].map((a) => ({
              value: a,
              label: ATS_LABEL[a] ?? a,
            })),
          ]}
          className="w-44"
          aria-label="Job board"
        />
      </div>

      {list.isPending ? (
        <Panel className="flex flex-col divide-y divide-line">
          {Array.from({ length: 8 }, (_, i) => (
            <div key={i} className="flex items-center gap-4 px-5 py-4">
              <Skeleton className="size-9 rounded-lg" />
              <Skeleton className="h-4 w-40" />
              <span className="flex-1" />
              <Skeleton className="h-5 w-16 rounded-full" />
            </div>
          ))}
        </Panel>
      ) : list.isError ? (
        <Panel>
          <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
        </Panel>
      ) : list.data.companies.length === 0 ? (
        <Panel>
          <EmptyState
            icon={Building2}
            title={search.q || search.ats || search.type ? 'No companies match' : 'No companies yet'}
            description="Add one by pasting the link to its careers page."
            action={
              <Button variant="secondary" onClick={() => setAdding(true)}>
                <Plus /> Add company
              </Button>
            }
          />
        </Panel>
      ) : (
        <div className={cn('flex flex-col gap-3 transition-opacity', list.isPlaceholderData && 'opacity-60')}>
          <Panel className="overflow-hidden">
            <ul className="divide-y divide-line">
              {list.data.companies.map((c) => (
                <CompanyRow key={c.id} c={c} onOpen={() => set({ id: c.id })} />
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

      <Dialog open={!!search.id} onOpenChange={(o) => !o && set({ id: undefined })}>
        {search.id ? <CompanyDrawer id={search.id} /> : null}
      </Dialog>
      <AddDialog open={adding} onOpenChange={setAdding} onOpen={(id) => set({ id })} />
    </Page>
  )
}

function CompanyRow({ c, onOpen }: { c: Company; onOpen: () => void }) {
  const bot = useBot()
  const crawl = CRAWL[c.crawlStatus]
  const type = COMPANY_TYPES.find((t) => t.value === c.companyType)?.label
  return (
    <li>
      <button
        type="button"
        onClick={onOpen}
        className={cn(
          'flex w-full items-center gap-4 px-5 py-3.5 text-left transition-colors hover:bg-raised/50',
          !c.isActive && 'opacity-60',
        )}
      >
        <Monogram name={c.name} />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate font-medium">{c.name}</span>
          <span className="truncate text-[13px] text-muted">
            {[ATS_LABEL[c.ats] ?? c.ats, type, c.isActive ? null : 'paused'].filter(Boolean).join(' · ')}
          </span>
        </span>
        <span className="hidden w-32 justify-end sm:flex">
          {c.detectStatus === 'PENDING' ? (
            <Pill>Finding job board…</Pill>
          ) : c.detectStatus === 'FAILED' ? (
            <Pill tone="bad">Couldn’t open</Pill>
          ) : !bot ? null : appliesByHand(c) ? (
            <Pill tone="amber">
              <Hand className="size-3" aria-hidden /> By hand
            </Pill>
          ) : (
            <Pill tone="good">
              <Bot className="size-3" aria-hidden /> Bot applies
            </Pill>
          )}
        </span>
        <span className="hidden w-24 text-right text-[13px] tabular-nums sm:block">
          {c.openJobs} <span className="text-muted">open</span>
        </span>
        <span className="hidden w-44 justify-end md:flex">
          {c.crawlStatus === 'OK' && c.lastSuccessAt ? (
            <span className="text-xs text-faint">checked {formatWhen(c.lastSuccessAt)}</span>
          ) : (
            <Pill tone={crawl.tone}>{crawl.label}</Pill>
          )}
        </span>
      </button>
    </li>
  )
}

function AddDialog({
  open,
  onOpenChange,
  onOpen,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  onOpen: (id: string) => void
}) {
  const add = useAddCompany()
  const [url, setUrl] = useState('')
  const [name, setName] = useState('')
  const [type, setType] = useState<string | undefined>()
  const result = add.data
  const validUrl = /^https?:\/\/\S+\.\S+/.test(url.trim())

  const close = (o: boolean) => {
    if (!o) {
      setUrl('')
      setName('')
      setType(undefined)
      add.reset()
    }
    onOpenChange(o)
  }

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent
        title="Add a company"
        description="Paste its careers page. The job board is detected from the link, and its jobs are collected right away."
      >
        {result ? (
          <div className="flex flex-col gap-5">
            <div className="flex gap-3 rounded-xl border border-good/30 bg-good-soft/50 p-4">
              <CheckCircle2 className="mt-0.5 size-5 shrink-0 text-good" aria-hidden />
              <div className="flex flex-col gap-1 text-sm">
                <p className="font-medium">
                  {result.created ? `${result.company.name} added` : `${result.company.name} is already in the list`}
                </p>
                <p className="text-[13px] text-muted">
                  {result.message}
                  {result.company.detectStatus === 'DONE' && !result.company.crawlable
                    ? ' Jobs from this job board aren’t collected yet, but it is saved.'
                    : ''}
                </p>
              </div>
            </div>
            <div className="flex justify-end gap-2">
              <Button variant="ghost" onClick={() => add.reset()}>
                Add another
              </Button>
              <Button
                variant="primary"
                onClick={() => {
                  const id = result.company.id
                  close(false)
                  onOpen(id)
                }}
              >
                Open {result.company.name}
              </Button>
            </div>
          </div>
        ) : (
          <form
            className="flex flex-col gap-5"
            onSubmit={(e) => {
              e.preventDefault()
              add.mutate(
                { careersUrl: url.trim(), name: name.trim() || undefined, companyType: type as 'PRODUCT' | undefined },
                { onError: (err) => toast.error(errorMessage(err)) },
              )
            }}
          >
            <Field
              id="co-url"
              label="Careers page link"
              hint="For example https://boards.greenhouse.io/acme or https://jobs.lever.co/acme"
            >
              <div className="relative">
                <Link2
                  className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint"
                  aria-hidden
                />
                <Input
                  id="co-url"
                  type="url"
                  value={url}
                  onChange={(e) => setUrl(e.target.value)}
                  placeholder="https://"
                  className="pl-9"
                />
              </div>
            </Field>
            <div className="grid gap-4 sm:grid-cols-2">
              <Field id="co-name" label="Name" optional hint="Found from the page if empty.">
                <Input id="co-name" value={name} onChange={(e) => setName(e.target.value)} />
              </Field>
              <Field id="co-kind" label="Kind of company" optional>
                <Select id="co-kind" value={type} onChange={setType} options={COMPANY_TYPES} placeholder="Not sure" />
              </Field>
            </div>
            <div className="flex justify-end gap-2">
              <Button variant="ghost" onClick={() => close(false)}>
                Cancel
              </Button>
              <Button type="submit" variant="primary" disabled={!validUrl} loading={add.isPending}>
                Add company
              </Button>
            </div>
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}
