import { useQuery } from '@tanstack/react-query'
import { ExternalLink, RefreshCw } from 'lucide-react'

import { errorMessage } from '@/api/client'
import { meQuery } from '@/features/auth/queries'
import { formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { SheetContent } from '@/ui/dialog'
import { ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Pill } from '@/ui/pill'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { Switch } from '@/ui/switch'
import { toast } from '@/ui/toaster'

import {
  ATS_LABEL,
  COMPANY_TYPES,
  type Company,
  companyQuery,
  CRAWL,
  useCrawlCompany,
  useUpdateCompany,
} from './queries'

export function CompanyDrawer({ id }: { id: string }) {
  const company = useQuery(companyQuery(id))
  const me = useQuery(meQuery)
  const c = company.data

  return (
    <SheetContent
      title={c?.name ?? 'Company'}
      description={
        c ? `${ATS_LABEL[c.ats] ?? c.ats} · ${c.openJobs} open job${c.openJobs === 1 ? '' : 's'}` : undefined
      }
    >
      {company.isPending ? (
        <Skeleton className="h-96 w-full" />
      ) : company.isError ? (
        <ErrorState message={errorMessage(company.error)} onRetry={() => void company.refetch()} />
      ) : c ? (
        <div className="flex flex-col gap-7">
          <div className="flex flex-wrap items-center gap-2">
            <Pill tone={CRAWL[c.crawlStatus].tone}>{CRAWL[c.crawlStatus].label}</Pill>
            {c.lastCheckedAt ? <span className="text-xs text-faint">{formatWhen(c.lastCheckedAt)}</span> : null}
            <span className="flex-1" />
            <Button asChild variant="secondary" size="sm">
              <a href={c.careersUrl} target="_blank" rel="noreferrer">
                Careers page <ExternalLink />
              </a>
            </Button>
          </div>
          {c.lastError ? (
            <p className="rounded-xl border border-bad/30 bg-bad-soft/50 px-4 py-3 text-[13px] break-words">
              {c.lastError}
            </p>
          ) : null}

          {me.data?.role === 'ADMIN' ? <AdminControls c={c} /> : null}

          <section className="flex flex-col gap-3">
            <h3 className="text-sm font-semibold">Open jobs</h3>
            {c.jobs.length === 0 ? (
              <p className="text-sm text-muted">
                {c.crawlable ? 'No open jobs right now.' : 'Jobs from this job board aren’t collected yet.'}
              </p>
            ) : (
              <ul className="flex flex-col divide-y divide-line rounded-xl border border-line">
                {c.jobs.map((j) => (
                  <li key={j.id}>
                    <a
                      href={j.applyUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="flex items-center gap-3 px-4 py-3 transition-colors hover:bg-raised/50"
                    >
                      <div className="flex min-w-0 flex-1 flex-col">
                        <span className="truncate text-sm">{j.title}</span>
                        <span className="truncate text-xs text-muted">
                          {[j.locations.join(', '), j.workMode?.toLowerCase()].filter(Boolean).join(' · ')}
                        </span>
                      </div>
                      {j.postedAt ? (
                        <span className="shrink-0 text-xs text-faint">{formatWhen(j.postedAt)}</span>
                      ) : null}
                      <ExternalLink className="size-3.5 shrink-0 text-faint" aria-hidden />
                    </a>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </div>
      ) : null}
    </SheetContent>
  )
}

function AdminControls({ c }: { c: Company }) {
  const update = useUpdateCompany()
  const crawl = useCrawlCompany()
  const done = (msg: string) => ({
    onSuccess: () => toast.success(msg),
    onError: (e: unknown) => toast.error(errorMessage(e)),
  })

  return (
    <section className="flex flex-col gap-4 rounded-xl border border-line bg-raised/30 p-4">
      <h3 className="text-xs font-medium tracking-wide text-faint uppercase">Admin</h3>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field id="co-type" label="Kind of company">
          <Select
            id="co-type"
            value={c.companyType ?? undefined}
            placeholder="Not set"
            onChange={(v) => update.mutate({ id: c.id, companyType: v as 'PRODUCT' }, done('Saved'))}
            options={COMPANY_TYPES}
          />
        </Field>
        <div className="flex flex-col gap-2">
          <label htmlFor="co-active" className="text-sm font-medium">
            Collect jobs
          </label>
          <Switch
            id="co-active"
            checked={c.isActive}
            onCheckedChange={(on) =>
              update.mutate({ id: c.id, isActive: on }, done(on ? 'Collecting jobs again' : 'Stopped collecting'))
            }
          />
        </div>
      </div>
      <Button
        variant="secondary"
        size="sm"
        className="self-start"
        disabled={!c.crawlable}
        loading={crawl.isPending}
        onClick={() => crawl.mutate(c.id, done('Check queued'))}
      >
        <RefreshCw /> Check for jobs now
      </Button>
    </section>
  )
}
