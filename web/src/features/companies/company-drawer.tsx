import { useQuery } from '@tanstack/react-query'
import { Bot, ExternalLink, Hand, RefreshCw } from 'lucide-react'

import { errorMessage } from '@/api/client'
import { useBot } from '@/features/bot/use-bot'
import { meQuery } from '@/features/auth/queries'
import { FollowButton } from '@/features/discover/follow-button'
import { LockedNote } from '@/features/plan/locked'
import { formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { SheetContent } from '@/ui/dialog'
import { ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Pill } from '@/ui/pill'
import { Segmented } from '@/ui/segmented'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { Switch } from '@/ui/switch'
import { toast } from '@/ui/toaster'

import {
  APPLY_MODE_REASON,
  appliesByHand,
  ATS_LABEL,
  COMPANY_TYPES,
  type Company,
  companyQuery,
  CRAWL,
  useCrawlCompany,
  useSetMyApplyMode,
  useUpdateCompany,
} from './queries'

export function CompanyDrawer({ id }: { id: string }) {
  const company = useQuery(companyQuery(id))
  const me = useQuery(meQuery)
  const bot = useBot()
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
            <FollowButton companyId={c.id} name={c.name} />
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

          {c.detectStatus === 'PENDING' ? (
            <p className="flex items-center gap-2 rounded-xl bg-raised px-4 py-3 text-sm text-muted" aria-live="polite">
              <span className="size-3.5 animate-spin rounded-full border-2 border-line border-t-accent" aria-hidden />
              Finding its job board. This takes a few seconds.
            </p>
          ) : (
            bot && <ApplyingSection c={c} />
          )}

          {me.data?.role === 'ADMIN' ? <AdminControls c={c} /> : null}

          <section className="flex flex-col gap-3">
            <h3 className="text-sm font-semibold">Open jobs</h3>
            {c.jobsLocked ? (
              <LockedNote feature="JOB_VIEWS">
                {c.jobs.length
                  ? 'Only the jobs you opened are listed here.'
                  : 'Jobs you open in Find jobs are listed here.'}
              </LockedNote>
            ) : null}
            {c.jobs.length === 0 && c.jobsLocked ? null : c.jobs.length === 0 ? (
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

const MY_MODES = [
  { value: 'DEFAULT', label: 'Company default' },
  { value: 'AUTO', label: 'Bot applies' },
  { value: 'MANUAL', label: 'I apply by hand' },
]

function ApplyingSection({ c }: { c: Company }) {
  const set = useSetMyApplyMode()
  const byHand = appliesByHand(c)
  const companyByHand = c.applyMode === 'MANUAL'

  return (
    <section className="flex flex-col gap-3">
      <h3 className="text-sm font-semibold">Applying</h3>
      <div className="flex gap-3 rounded-xl border border-line p-4 text-sm">
        {byHand ? (
          <Hand className="mt-0.5 size-4 shrink-0 text-amber" aria-hidden />
        ) : (
          <Bot className="mt-0.5 size-4 shrink-0 text-good" aria-hidden />
        )}
        <div className="flex flex-col gap-1">
          <p className="font-medium">{byHand ? 'You apply here by hand' : 'The bot applies here'}</p>
          <p className="text-[13px] text-muted">
            {c.myApplyMode
              ? 'Your own choice for this company.'
              : companyByHand
                ? (APPLY_MODE_REASON[c.applyModeReason ?? ''] ?? 'This company is set to apply by hand.')
                : 'Its matched jobs are filled in by the bot.'}{' '}
            {byHand ? 'Its jobs are still found and matched, and go to your Apply by hand list.' : ''}
          </p>
        </div>
      </div>
      <Segmented
        label="Your choice for this company"
        value={c.myApplyMode ?? 'DEFAULT'}
        onChange={(v) =>
          set.mutate(
            { id: c.id, applyMode: v === 'DEFAULT' ? '' : (v as 'AUTO' | 'MANUAL') },
            {
              onSuccess: () => toast.success('Saved for your applications'),
              onError: (e) => toast.error(errorMessage(e)),
            },
          )
        }
        options={MY_MODES}
        className="self-start"
      />
      {c.myApplyMode === 'AUTO' && companyByHand && c.applyModeReason === 'NO_HANDLER' ? (
        <p className="text-[13px] text-muted">
          The bot can’t fill this job board yet, so its jobs still come to you until it can.
        </p>
      ) : null}
    </section>
  )
}

function AdminControls({ c }: { c: Company }) {
  const bot = useBot()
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
        {bot ? (
          <Field id="co-mode" label="Apply mode for everyone">
            <Select
              id="co-mode"
              value={c.applyMode}
              onChange={(v) =>
                update.mutate(
                  { id: c.id, applyMode: v as 'AUTO' },
                  done(v === 'MANUAL' ? 'Everyone applies by hand' : 'The bot applies'),
                )
              }
              options={[
                { value: 'AUTO', label: 'Bot applies' },
                { value: 'MANUAL', label: 'Apply by hand' },
              ]}
            />
          </Field>
        ) : null}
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
