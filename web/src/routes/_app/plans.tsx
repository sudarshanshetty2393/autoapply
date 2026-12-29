import { useQuery } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'

import { PaymentHistory } from '@/features/payment/history'
import { offersQuery } from '@/features/payment/queries'
import { ReturnNote } from '@/features/payment/return-note'
import { CameFor, CompareTable, CreditPack, GoodToKnow, MyPlanPanel, PlanCards } from '@/features/plan/plans-view'
import { type FeatureName, planQuery } from '@/features/plan/queries'
import { ErrorState } from '@/ui/empty-state'
import { Page, PageHeader } from '@/ui/page'
import { Skeleton } from '@/ui/skeleton'

export const Route = createFileRoute('/_app/plans')({
  // the locked feature the user came from; one that doesn't exist points at nothing (checking it here would put the
  // whole page into the first load)
  validateSearch: (s: Record<string, unknown>): { for?: FeatureName; payment?: string } => ({
    for: typeof s.for === 'string' ? (s.for as FeatureName) : undefined,
    // back from paying
    payment: typeof s.payment === 'string' && /^\w{6,40}$/.test(s.payment) ? s.payment : undefined,
  }),
  component: PlansPage,
})

function PlansPage() {
  const { for: wanted, payment } = Route.useSearch()
  const navigate = useNavigate({ from: '/plans' })
  const offers = useQuery(offersQuery).data
  const plan = useQuery(planQuery)
  const cameFor = plan.data?.features.find((f) => f.feature === wanted)

  return (
    <Page className="max-w-[1080px]">
      <PageHeader
        title="Plans"
        description={`What you have, what you’ve used, and what each plan gives.${offers && !offers.enabled ? ' Paid plans aren’t on sale yet.' : ''}`}
      />
      {payment ? (
        <ReturnNote id={payment} onClose={() => void navigate({ search: { for: wanted }, replace: true })} />
      ) : null}
      {plan.data ? (
        <>
          {cameFor ? <CameFor feature={cameFor} /> : null}
          <MyPlanPanel plan={plan.data} />
          <PlanCards plan={plan.data} />
          <CreditPack />
          <PaymentHistory />
          <section className="flex flex-col gap-4">
            <h2 className="text-lg font-semibold">Compare the plans</h2>
            <CompareTable plan={plan.data} wanted={wanted} />
            <GoodToKnow plan={plan.data} />
          </section>
        </>
      ) : plan.isError ? (
        <ErrorState message={plan.error.message} onRetry={() => void plan.refetch()} />
      ) : (
        <>
          <Skeleton className="h-52 rounded-panel" />
          <div className="grid gap-4 lg:grid-cols-3">
            {[0, 1, 2].map((i) => (
              <Skeleton key={i} className="h-72 rounded-panel" />
            ))}
          </div>
        </>
      )}
    </Page>
  )
}
