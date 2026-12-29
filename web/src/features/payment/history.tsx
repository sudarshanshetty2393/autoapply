import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { ReceiptText } from 'lucide-react'

import { formatInr } from '@/features/auth/plans'
import { formatDate } from '@/lib/format'
import { Button } from '@/ui/button'
import { Panel, PanelHeader } from '@/ui/panel'
import { Pill } from '@/ui/pill'

import { paymentsQuery } from './queries'
import { methodText, statusText, whatText } from './text'

/** What the user has paid, with receipts. Nothing for someone who never bought anything. */
export function PaymentHistory() {
  const mine = useQuery(paymentsQuery).data
  if (!mine?.length) return null
  return (
    <Panel>
      <PanelHeader title="Payments" />
      <ul className="mt-3 divide-y divide-line border-t border-line">
        {mine.map((p) => {
          const s = statusText(p)
          return (
            <li key={p.id} className="flex flex-wrap items-center gap-x-4 gap-y-2 px-5 py-3.5">
              <div className="flex min-w-0 flex-1 basis-44 flex-col">
                <span className="text-sm font-medium">{whatText(p)}</span>
                <span className="text-[13px] text-muted">
                  {formatDate(p.paidAt)} · {methodText(p.method)}
                  {p.coupon ? ` · ${p.coupon}` : ''}
                  {p.test ? ' · test' : ''}
                </span>
              </div>
              <span className="text-sm font-medium tabular-nums">{formatInr(p.amountInr)}</span>
              <Pill tone={s.tone}>{s.label}</Pill>
              <Button asChild size="sm" variant="ghost">
                <Link to="/receipt/$id" params={{ id: p.id }} aria-label={`Receipt for ${whatText(p)}`}>
                  <ReceiptText aria-hidden /> Receipt
                </Link>
              </Button>
            </li>
          )
        })}
      </ul>
    </Panel>
  )
}
