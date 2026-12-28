import { useQuery } from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { ArrowLeft, Wand2 } from 'lucide-react'

import { errorMessage } from '@/api/client'
import { CompareSkills, CompareSummary } from '@/features/discover/compare-view'
import { Checks } from '@/features/discover/parts'
import { compareQuery, type JobCompare, type JobDetail, jobDetailQuery } from '@/features/discover/queries'
import { useTailor } from '@/features/discover/use-tailor'
import { LockedNote } from '@/features/plan/locked'
import { isLocked, useFeature } from '@/features/plan/queries'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { ErrorState } from '@/ui/empty-state'
import { Page, PageHeader } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { Skeleton } from '@/ui/skeleton'

export const Route = createFileRoute('/_app/jobs/$id_/compare')({
  validateSearch: (s: Record<string, unknown>): { resume?: string } => ({
    resume: typeof s.resume === 'string' && s.resume ? s.resume : undefined,
  }),
  component: ComparePage,
})

function ComparePage() {
  const { id } = Route.useParams()
  const { resume } = Route.useSearch()
  const feature = useFeature('JOB_COMPARE')
  const locked = isLocked(feature)
  const compare = useQuery({ ...compareQuery(id, resume), enabled: !!feature && !locked })
  const job = useQuery({ ...jobDetailQuery(id), enabled: !locked })
  const c = compare.data

  return (
    <Page className="max-w-[1080px]">
      <Link
        to="/jobs/$id"
        params={{ id }}
        className="inline-flex items-center gap-1.5 self-start text-[13px] text-muted hover:text-fg"
      >
        <ArrowLeft className="size-4" aria-hidden /> Back to the job
      </Link>
      <PageHeader
        title="Compare side by side"
        description={
          c ? `${c.title} at ${c.company}, beside ${c.resumeName}` : 'A job beside your resume, skill by skill.'
        }
        actions={job.data && c ? <TailorButton job={job.data} /> : undefined}
      />
      {locked ? (
        <LockedNote feature="JOB_COMPARE">
          Each skill a job asks for, beside the line of your resume that shows it.
        </LockedNote>
      ) : c ? (
        <>
          <Resumes compare={c} id={id} />
          <CompareSummary skills={c.skills} />
          <Panel className="p-5">
            <Checks checks={c.checks} />
          </Panel>
          <CompareSkills compare={c} />
          <p className="text-[13px] text-muted">
            Both sides are quoted word for word; nothing here is written by AI. A skill you know by another name can be
            missed.
          </p>
        </>
      ) : compare.isError ? (
        <Panel>
          <ErrorState message={errorMessage(compare.error)} onRetry={() => void compare.refetch()} />
        </Panel>
      ) : (
        <div className="flex flex-col gap-6" aria-busy aria-label="Loading">
          <Skeleton className="h-20 w-full" />
          <Skeleton className="h-96 w-full" />
        </div>
      )}
    </Page>
  )
}

function TailorButton({ job }: { job: JobDetail }) {
  const { canTailor, pick, tailor } = useTailor(job)
  return canTailor ? (
    <Button variant="primary" loading={pick.isPending} onClick={tailor}>
      <Wand2 /> Tailor my resume
    </Button>
  ) : null
}

/** The user's resumes with how many of the job's skills each has; picking one compares it. */
function Resumes({ compare: c, id }: { compare: JobCompare; id: string }) {
  const navigate = useNavigate()
  if (c.resumes.length < 2) return null
  return (
    <fieldset className="flex flex-wrap gap-2">
      <legend className="sr-only">Resume to compare</legend>
      {c.resumes.map((r) => (
        <button
          key={r.id}
          type="button"
          aria-pressed={r.id === c.resumeId}
          onClick={() =>
            void navigate({ to: '/jobs/$id/compare', params: { id }, search: { resume: r.id }, replace: true })
          }
          className={cn(
            'flex max-w-full flex-col items-start rounded-xl border px-4 py-2.5 text-left transition-colors',
            r.id === c.resumeId ? 'border-accent bg-accent-soft' : 'border-line bg-surface hover:border-line-strong',
          )}
        >
          <span className="max-w-full truncate text-sm font-medium">{r.name}</span>
          <span className="text-[12.5px] text-muted tabular-nums">
            has {r.has} of {r.total} skills
          </span>
        </button>
      ))}
    </fieldset>
  )
}
