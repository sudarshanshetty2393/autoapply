import { useQuery } from '@tanstack/react-query'
import { createFileRoute, Link } from '@tanstack/react-router'
import { Printer } from 'lucide-react'

import { errorMessage } from '@/api/client'
import { Logo } from '@/app/shell/logo'
import { requireMe } from '@/features/auth/guard'
import { formatInr } from '@/features/auth/plans'
import { ADDRESS, SUPPORT_EMAIL } from '@/features/legal/business'
import { paymentsQuery } from '@/features/payment/queries'
import { methodText, statusText, whatText } from '@/features/payment/text'
import { formatDate } from '@/lib/format'
import { Button } from '@/ui/button'
import { ErrorState } from '@/ui/empty-state'
import { Skeleton } from '@/ui/skeleton'

// outside the app's layout, so it prints as a plain page
export const Route = createFileRoute('/receipt/$id')({
  beforeLoad: async ({ context, location }) => ({ me: await requireMe(context.queryClient, location.href) }),
  component: Receipt,
})

function Receipt() {
  const { id } = Route.useParams()
  const { me } = Route.useRouteContext()
  const mine = useQuery(paymentsQuery)
  const p = mine.data?.find((x) => x.id === id)
  const rows: [string, string][] = p
    ? [
        ['Payment number', p.id],
        ['Paid on', formatDate(p.paidAt)],
        ['Paid by', me.name ? `${me.name}, ${me.email}` : me.email],
        ['Paid with', methodText(p.method)],
        ['For', whatText(p)],
        ...(p.planEndsAt ? [['Valid until', formatDate(p.planEndsAt)] as [string, string]] : []),
        ...(p.coupon
          ? ([
              ['Price', formatInr(p.fullInr)],
              [`Coupon ${p.coupon}`, `−${formatInr(p.fullInr - p.amountInr)}`],
            ] as [string, string][])
          : []),
        ['Status', p.refundedAt ? `Refunded on ${formatDate(p.refundedAt)}` : statusText(p).label],
      ]
    : []

  return (
    <main className="mx-auto flex min-h-dvh max-w-[640px] flex-col gap-8 px-5 py-10 sm:px-8 print:py-0">
      <div className="flex flex-wrap items-center justify-between gap-3 print:hidden">
        <Button asChild variant="ghost" size="sm">
          <Link to="/plans">Back to Plans</Link>
        </Button>
        {p ? (
          <Button size="sm" onClick={() => window.print()}>
            <Printer /> Print or save as PDF
          </Button>
        ) : null}
      </div>
      {p ? (
        <>
          <header className="flex flex-col gap-3">
            <Logo />
            <h1 className="text-[28px] font-bold">Receipt</h1>
            <p className="text-sm text-muted">
              JobStride, {ADDRESS}
              <br />
              {SUPPORT_EMAIL}
            </p>
            {p.test ? <p className="text-sm font-medium text-amber">Test payment: no money moved.</p> : null}
          </header>
          <dl className="flex flex-col divide-y divide-line border-y border-line text-sm">
            {rows.map(([k, v]) => (
              <div key={k} className="flex justify-between gap-6 py-3">
                <dt className="shrink-0 text-muted">{k}</dt>
                <dd className="min-w-0 text-right break-words">{v}</dd>
              </div>
            ))}
            <div className="flex items-baseline justify-between gap-6 py-4">
              <dt className="font-medium">Total paid</dt>
              <dd className="font-display text-2xl font-bold tabular-nums">{formatInr(p.amountInr)}</dd>
            </div>
          </dl>
          <p className="text-[13px] text-muted">This is a payment receipt, not a GST invoice.</p>
        </>
      ) : mine.isPending ? (
        <Skeleton className="h-96 rounded-panel" />
      ) : (
        <ErrorState
          message={mine.isError ? errorMessage(mine.error) : 'You have no payment with this number.'}
          onRetry={() => void mine.refetch()}
        />
      )}
    </main>
  )
}
