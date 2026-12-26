import { useQuery } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { ArrowRight, Search } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { JobRow } from '@/features/discover/job-row'
import { jobsQuery } from '@/features/discover/queries'
import { formatNumber } from '@/lib/format'
import { Button } from '@/ui/button'
import { ErrorState } from '@/ui/empty-state'
import { Input } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { Skeleton } from '@/ui/skeleton'

const SHOWN = 4

const QUICK = [
  { label: 'New today', search: { view: 'all', days: 1, sort: 'new' } },
  { label: 'Remote', search: { view: 'all', mode: 'REMOTE' } },
  { label: 'Freshers', search: { view: 'all', band: 'FRESHER' } },
  { label: 'Following', search: { view: 'following' } },
  { label: 'Saved', search: { view: 'saved' } },
] as const

/** Find jobs on the dashboard: search every open job, or start from the ones closest to the resume. */
export function FindJobsCard() {
  const navigate = useNavigate()
  const [q, setQ] = useState('')
  const list = useQuery(jobsQuery({ mine: true }))
  const jobs = list.data?.jobs.slice(0, SHOWN) ?? []

  return (
    <Panel className="flex flex-col">
      <PanelHeader
        title="Find jobs"
        description={
          list.data?.total
            ? `${formatNumber(list.data.total)} open jobs for your search, closest first`
            : 'Every open job we read from company career pages'
        }
        action={
          <Button asChild variant="ghost" size="sm">
            <Link to="/jobs">
              See all <ArrowRight />
            </Link>
          </Button>
        }
      />
      <div className="flex flex-col gap-3 px-5 pt-4 pb-3">
        <search>
          <form
            className="flex gap-2"
            onSubmit={(e) => {
              e.preventDefault()
              void navigate({ to: '/jobs', search: { view: 'all', q: q.trim() || undefined } })
            }}
          >
            <div className="relative min-w-0 flex-1">
              <Search
                className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint"
                aria-hidden
              />
              <Input
                type="search"
                aria-label="Search jobs by title or company"
                placeholder="Job title or company"
                className="pl-9"
                maxLength={100}
                value={q}
                onChange={(e) => setQ(e.target.value)}
              />
            </div>
            <Button type="submit" variant="primary">
              Search
            </Button>
          </form>
        </search>
        <ul aria-label="Quick searches" className="flex flex-wrap gap-1.5">
          {QUICK.map((x) => (
            <li key={x.label}>
              <Link
                to="/jobs"
                search={x.search}
                className="inline-flex h-7 items-center rounded-full border border-line px-3 text-[12.5px] text-muted transition-colors hover:border-line-strong hover:text-fg"
              >
                {x.label}
              </Link>
            </li>
          ))}
        </ul>
      </div>
      {list.isPending ? (
        <div className="flex flex-col gap-1 px-2 pb-2" aria-busy aria-label="Loading jobs">
          {Array.from({ length: SHOWN }, (_, i) => (
            <div key={i} className="flex items-start gap-4 px-4 py-4">
              <Skeleton className="size-11 rounded-full" />
              <div className="flex flex-1 flex-col gap-2">
                <Skeleton className="h-4 w-2/5" />
                <Skeleton className="h-3 w-3/5" />
                <Skeleton className="h-5 w-1/2" />
              </div>
            </div>
          ))}
        </div>
      ) : list.isError ? (
        <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
      ) : jobs.length ? (
        <ul aria-label="Jobs closest to your resume" className="flex flex-col divide-y divide-line px-2 pb-2">
          {jobs.map((j) => (
            <JobRow key={j.id} job={j} scored={!!list.data.resumeName} />
          ))}
        </ul>
      ) : (
        <p className="px-5 pt-1 pb-6 text-sm text-muted">
          Nothing open for your search right now.{' '}
          <Link to="/jobs" search={{ view: 'all' }} className="text-accent underline-offset-4 hover:underline">
            See all jobs
          </Link>
        </p>
      )}
    </Panel>
  )
}
