import { useQuery } from '@tanstack/react-query'
import { IndianRupee } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { formatInr } from '@/features/auth/plans'
import { formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Panel } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { type AdminPayment, allPaymentsQuery, useRefund } from './queries'
import { methodText, statusText, whatText } from './text'

/** Everyone's payments, those that need a look marked, with a refund for each paid one. */
export function AdminPayments() {
  const all = useQuery(allPaymentsQuery)
  const refund = useRefund()
  const [asking, setAsking] = useState<AdminPayment>()

  if (all.isPending) return <Skeleton className="h-64 rounded-panel" />
  if (all.isError)
    return (
      <Panel>
        <ErrorState message={errorMessage(all.error)} onRetry={() => void all.refetch()} />
      </Panel>
    )
  if (all.data.length === 0)
    return (
      <Panel>
        <EmptyState icon={IndianRupee} title="No payments yet" />
      </Panel>
    )

  return (
    <Panel className="overflow-hidden">
      <ul className="divide-y divide-line">
        {all.data.map((p) => {
          const s = statusText(p)
          return (
            <li key={p.id} className="flex flex-wrap items-center gap-x-4 gap-y-2 px-5 py-3.5">
              <div className="flex min-w-0 flex-1 basis-56 flex-col">
                <span className="truncate text-sm font-medium">{p.email || 'Deleted account'}</span>
                <span className="text-[13px] text-muted">
                  {whatText(p)} · {formatWhen(p.paidAt ?? p.createdAt)}
                  {p.paidAt ? ` · ${methodText(p.method)}` : ''} · {p.id}
                  {p.coupon ? ` · ${p.coupon}` : ''}
                  {p.test ? ' · test' : ''}
                </span>
                {p.problem ? <span className="text-[13px] text-amber">Look at this: {p.problem}</span> : null}
              </div>
              <span className="text-sm font-medium tabular-nums">{formatInr(p.amountInr)}</span>
              <Pill tone={p.problem ? 'amber' : s.tone}>{p.stuck ? 'Needs a look' : s.label}</Pill>
              {p.status === 'PAID' ? (
                <Button size="sm" variant="ghost" onClick={() => setAsking(p)}>
                  Refund
                </Button>
              ) : null}
            </li>
          )
        })}
      </ul>
      <Dialog open={!!asking} onOpenChange={(o) => !o && setAsking(undefined)}>
        {asking ? (
          <DialogContent
            title={`Refund ${formatInr(asking.amountInr)}?`}
            description={`${asking.email || 'The person'} gets the whole amount back${asking.stuck ? '.' : ', and loses what this payment gave.'} Purchases are final: refund only when someone was charged twice, or paid and got nothing.`}
          >
            <div className="flex justify-end gap-2">
              <Button variant="ghost" onClick={() => setAsking(undefined)}>
                Cancel
              </Button>
              <Button
                variant="danger"
                loading={refund.isPending}
                onClick={() =>
                  refund.mutate(asking.id, {
                    onSuccess: (r) =>
                      toast.success(r.status === 'REFUNDED' ? 'Refunded' : 'Refund started. The bank takes some days.'),
                    onError: (e) => toast.error(errorMessage(e)),
                    onSettled: () => setAsking(undefined),
                  })
                }
              >
                Refund {formatInr(asking.amountInr)}
              </Button>
            </div>
          </DialogContent>
        ) : null}
      </Dialog>
    </Panel>
  )
}
