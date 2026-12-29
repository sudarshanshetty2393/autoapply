import { formatDate } from '@/lib/format'

import type { Offer, Payment } from './queries'

export const PRODUCT: Record<Payment['product'], string> = { PRO: 'Pro', PRO_PLUS: 'Pro+', PACK: 'Credit pack' }

/** What a purchase was: "Pro for 30 days", "Upgrade to Pro+", "Credit pack". */
export function whatText(p: Pick<Payment, 'product' | 'kind'> & { days?: number }): string {
  const name = PRODUCT[p.product]
  if (p.kind === 'CREDITS') return name
  if (p.kind === 'UPGRADE') return `Upgrade to ${name}`
  return p.kind === 'RENEW' ? `${name}, 30 more days` : `${name} for 30 days`
}

/** What pressing Pay does, before paying. */
export function offerText(o: Offer, pack: { tailoring: number; referrals: number }): string {
  const end = formatDate(o.endsAt)
  switch (o.kind) {
    case 'NEW':
      return `Starts now and lasts until ${end}. It doesn’t renew by itself.`
    case 'RENEW':
      return `${o.days} days are added to the end of your plan, which then lasts until ${end}.`
    case 'UPGRADE':
      return `You pay only the difference for the ${o.days === 1 ? 'last day' : `${o.days} days`} left. Your plan still ends on ${end}.`
    default:
      return `${pack.tailoring} tailored resumes and ${pack.referrals} referral requests are added now. Use them before your plan ends on ${end}.`
  }
}

export function statusText(p: Payment): { label: string; tone: 'good' | 'amber' | 'neutral' } {
  if (p.stuck) return { label: 'We’re looking into it', tone: 'amber' }
  if (p.status === 'REFUNDED') return { label: 'Refunded', tone: 'neutral' }
  if (p.status === 'REFUND_PENDING') return { label: 'Refund on its way', tone: 'amber' }
  if (p.status === 'PAID') return { label: 'Paid', tone: 'good' }
  return p.status === 'EXPIRED' ? { label: 'Not paid', tone: 'neutral' } : { label: 'Started', tone: 'neutral' }
}

const METHODS: Record<string, string> = {
  upi: 'UPI',
  credit_card: 'Credit card',
  debit_card: 'Debit card',
  net_banking: 'Net banking',
  wallet: 'Wallet',
}
export const methodText = (m: string) => METHODS[m] ?? (m ? m.replaceAll('_', ' ') : '—')

/** The 10 digits of an Indian mobile number, or '' */
export function mobileOf(raw: string): string {
  const digits = raw.replace(/\D/g, '').replace(/^(?:91|0)(?=[6-9]\d{9}$)/, '')
  return /^[6-9]\d{9}$/.test(digits) ? digits : ''
}
