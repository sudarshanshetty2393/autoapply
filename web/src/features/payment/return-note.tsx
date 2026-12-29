import { useQuery, useQueryClient } from '@tanstack/react-query'
import { CircleAlert, CircleCheck, Loader2 } from 'lucide-react'
import { type ReactNode, useEffect } from 'react'

import { errorMessage } from '@/api/client'
import { formatInr } from '@/features/auth/plans'
import { cn } from '@/lib/cn'
import { formatDate } from '@/lib/format'
import { Button } from '@/ui/button'

import { checkQuery } from './queries'
import { PRODUCT } from './text'

const EVERY_MS = 4000
const TRIES = 45 // three minutes; the server goes on asking by itself after that

/** Back from Cashfree's page: whether the payment went through, asked again while the bank is still deciding. */
export function ReturnNote({ id, onClose }: { id: string; onClose: () => void }) {
  const qc = useQueryClient()
  const check = useQuery({
    ...checkQuery(id),
    refetchInterval: (q) => (q.state.data?.state === 'PENDING' && q.state.dataUpdateCount < TRIES ? EVERY_MS : false),
  })
  const state = check.data?.state
  useEffect(() => {
    // the plan changes what nearly every page shows
    if (state === 'PAID') void qc.invalidateQueries({ predicate: (q) => q.queryKey[1] !== 'check' })
  }, [state, qc])

  if (check.isError)
    return (
      <Note tone="amber" title="We couldn’t check your payment" onClose={onClose}>
        {errorMessage(check.error)}{' '}
        <button type="button" className="text-accent underline" onClick={() => void check.refetch()}>
          Check again
        </button>
      </Note>
    )
  if (!check.data)
    return (
      <Note tone="wait" title="Checking your payment…">
        This takes a few seconds.
      </Note>
    )
  const p = check.data.payment
  if (state === 'PENDING')
    return (
      <Note tone="wait" title="Waiting for your bank" onClose={onClose}>
        Your bank hasn’t confirmed the {formatInr(p.amountInr)} yet. You can close this page: once it does, you get what
        you paid for by itself. If you approved it, don’t pay again.
      </Note>
    )
  if (state === 'NOT_PAID')
    return (
      <Note tone="amber" title="The payment didn’t go through" onClose={onClose}>
        You didn’t get {PRODUCT[p.product]}. If your bank did take the money, it sends it back by itself. You can try
        again below.
      </Note>
    )
  if (p.stuck)
    return (
      <Note tone="amber" title="We got your payment, but couldn’t add what you bought" onClose={onClose}>
        We’ve been told and will fix it or return your {formatInr(p.amountInr)}. Write to support@jobstride.in with the
        payment number {p.id} if you don’t hear from us.
      </Note>
    )
  return (
    <Note
      tone="good"
      title={p.product === 'PACK' ? 'Your credits are added' : `You have ${PRODUCT[p.product]}`}
      onClose={onClose}
    >
      We received {formatInr(p.amountInr)}.{' '}
      {p.product === 'PACK' ? 'Use them before your plan ends on' : 'It lasts until'} {formatDate(p.planEndsAt)}. Your
      receipt is under Payments below.
    </Note>
  )
}

function Note({
  tone,
  title,
  children,
  onClose,
}: {
  tone: 'good' | 'amber' | 'wait'
  title: string
  children: ReactNode
  onClose?: () => void
}) {
  const Icon = tone === 'good' ? CircleCheck : tone === 'amber' ? CircleAlert : Loader2
  return (
    <section
      aria-live="polite"
      className={cn(
        'flex flex-wrap items-start gap-3 rounded-panel border p-5',
        tone === 'good' && 'border-good/40 bg-good-soft',
        tone === 'amber' && 'border-amber/40 bg-amber-soft',
        tone === 'wait' && 'border-line bg-surface',
      )}
    >
      <Icon
        aria-hidden
        className={cn(
          'mt-0.5 size-5 shrink-0',
          tone === 'good' && 'text-good',
          tone === 'amber' && 'text-amber',
          tone === 'wait' && 'animate-spin text-muted motion-reduce:animate-none',
        )}
      />
      <div className="flex min-w-0 flex-1 basis-56 flex-col gap-1">
        <h2 className="text-[17px] font-semibold">{title}</h2>
        <p className="max-w-[68ch] text-sm">{children}</p>
      </div>
      {onClose ? (
        <Button size="sm" onClick={onClose}>
          Close
        </Button>
      ) : null}
    </section>
  )
}
