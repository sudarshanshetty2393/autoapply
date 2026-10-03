import { differenceInMinutes, format, formatDistanceToNowStrict, isToday, isYesterday } from 'date-fns'

const inr = new Intl.NumberFormat('en-IN')

export const formatNumber = (n: number) => inr.format(n)

/** "18 LPA", "18.5 LPA" */
export const formatLpa = (lpa: number | null | undefined) => (lpa == null ? '—' : `${Number(lpa.toFixed(1))} LPA`)

/** "just now", "5 min ago", "Today 14:05", "Yesterday 09:12", "3 Oct 14:05" */
export function formatWhen(iso: string | null | undefined): string {
  if (!iso) return '—'
  const d = new Date(iso)
  const mins = differenceInMinutes(new Date(), d)
  if (mins >= 0 && mins < 1) return 'just now'
  if (mins >= 0 && mins < 60) return `${mins} min ago`
  if (isToday(d)) return `Today ${format(d, 'HH:mm')}`
  if (isYesterday(d)) return `Yesterday ${format(d, 'HH:mm')}`
  return format(d, 'd MMM HH:mm')
}

export const formatDate = (iso: string | null | undefined) => (iso ? format(new Date(iso), 'd MMM yyyy') : '—')

/** "in 2 min", "5 hours ago" */
export const fromNow = (iso: string) => formatDistanceToNowStrict(new Date(iso), { addSuffix: true })
