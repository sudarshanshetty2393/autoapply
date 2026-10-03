import { useQuery } from '@tanstack/react-query'
import { createFileRoute, Link } from '@tanstack/react-router'
import { format } from 'date-fns'
import { ArrowRight, Sparkles } from 'lucide-react'

import { errorMessage } from '@/api/client'
import { ActivityChart, NeedsYouCard, Pipeline, RecentCard, ReviewCard, SwitchPanel } from '@/features/dashboard/parts'
import { dashboardQuery } from '@/features/dashboard/queries'
import { onboardingQuery } from '@/features/onboarding/queries'
import { useNow } from '@/lib/use-now'
import { Button } from '@/ui/button'
import { ErrorState } from '@/ui/empty-state'
import { Page, PageHeader } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { Skeleton } from '@/ui/skeleton'

export const Route = createFileRoute('/_app/')({
  component: DashboardPage,
})

function greeting(hour: number) {
  if (hour < 5) return 'Working late'
  if (hour < 12) return 'Good morning'
  if (hour < 17) return 'Good afternoon'
  return 'Good evening'
}

function DashboardPage() {
  const { me } = Route.useRouteContext()
  const dashboard = useQuery(dashboardQuery)
  const setup = useQuery(onboardingQuery)
  const now = new Date(useNow(60_000))
  const first = me.name?.split(' ')[0]

  return (
    <Page>
      <PageHeader
        title={`${greeting(now.getHours())}${first ? `, ${first}` : ''}`}
        description={format(now, 'EEEE, d MMMM')}
      />

      {setup.data && !setup.data.complete ? (
        <Panel className="flex flex-wrap items-center gap-4 border-accent/30 bg-accent-soft/40 p-4">
          <Sparkles className="size-5 text-accent" aria-hidden />
          <p className="flex-1 text-sm">
            <span className="font-medium">Finish setting up</span>
            <span className="text-muted"> — add your resume and what to look for, and matching starts.</span>
          </p>
          <Button asChild variant="primary" size="sm">
            <Link to="/welcome">
              Continue setup <ArrowRight />
            </Link>
          </Button>
        </Panel>
      ) : null}

      {dashboard.isPending ? (
        <DashboardSkeleton />
      ) : dashboard.isError ? (
        <Panel>
          <ErrorState message={errorMessage(dashboard.error)} onRetry={() => void dashboard.refetch()} />
        </Panel>
      ) : (
        <div className="flex flex-col gap-5">
          <SwitchPanel data={dashboard.data} />
          <Pipeline data={dashboard.data} />
          <div className="grid gap-5 xl:grid-cols-2">
            <ReviewCard data={dashboard.data} />
            <NeedsYouCard data={dashboard.data} />
          </div>
          <div className="grid gap-5 xl:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)]">
            <ActivityChart data={dashboard.data} />
            <RecentCard data={dashboard.data} />
          </div>
        </div>
      )}
    </Page>
  )
}

function DashboardSkeleton() {
  return (
    <div className="flex flex-col gap-5" aria-busy aria-label="Loading the dashboard">
      <Skeleton className="h-[210px] rounded-panel" />
      <Skeleton className="h-[150px] rounded-panel" />
      <div className="grid gap-5 xl:grid-cols-2">
        <Skeleton className="h-[300px] rounded-panel" />
        <Skeleton className="h-[300px] rounded-panel" />
      </div>
    </div>
  )
}
