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

/**
 * When a job was posted. Many boards give only a date, stored as midnight UTC; showing that as a time
 * ("05:30" in India) would be made up, so those read "Today", "Yesterday" or "7 Oct".
 */
export function formatPosted(iso: string | null | undefined): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (d.getUTCHours() !== 0 || d.getUTCMinutes() !== 0 || d.getUTCSeconds() !== 0) return formatWhen(iso)
  const day = new Date(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate())
  if (isToday(day)) return 'Today'
  if (isYesterday(day)) return 'Yesterday'
  return format(day, 'd MMM')
}

/** The same inside a sentence: "posted today", "posted 17 Dec". */
export const formatPostedInline = (iso: string | null | undefined) =>
  formatPosted(iso).replace(/^(Today|Yesterday|Just)/, (w) => w.toLowerCase())

/** A resume's starting name from its file: "asha-rao_backend.pdf" → "Asha Rao Backend" (typed capitals are kept). */
export function resumeNameFromFile(fileName: string): string {
  const base = fileName
    .replace(/\.pdf$/i, '')
    .replace(/[_-]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
  const named = /[A-Z]/.test(base) ? base : base.replace(/\b\p{L}/gu, (c) => c.toUpperCase())
  return named.slice(0, 60)
}
