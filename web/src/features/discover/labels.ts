import type { PillProps } from '@/ui/pill'

import type { JobCard } from './queries'

export const FIT: Record<string, { label: string; tone: PillProps['tone'] }> = {
  STRONG: { label: 'Strong fit', tone: 'accent' },
  GOOD: { label: 'Good fit', tone: 'good' },
  FAIR: { label: 'Fair fit', tone: 'amber' },
  LOW: { label: 'Low fit', tone: 'neutral' },
}

/** The AI's verdict after reading the resume and the job together. */
export const FIT_VERDICT: Record<string, { label: string; tone: PillProps['tone'] }> = {
  STRONG: { label: 'Strong fit', tone: 'good' },
  GOOD: { label: 'Good fit', tone: 'good' },
  STRETCH: { label: 'Stretch', tone: 'amber' },
  WEAK: { label: 'Weak fit', tone: 'bad' },
}

export const CHECKS: Record<string, string> = {
  TITLE: 'Kind of work',
  SKILLS: 'Skills',
  EXPERIENCE: 'Experience',
}

const MODES: Record<string, string> = { REMOTE: 'Remote', HYBRID: 'Hybrid', ONSITE: 'Onsite' }
export const modeLabel = (mode: string | null | undefined) => (mode ? (MODES[mode] ?? null) : null)

/** "1–3 yrs", "3+ yrs", or null when the posting doesn't say. */
export function yearsLabel(min: number | null | undefined, max: number | null | undefined): string | null {
  if (min == null) return null
  return max == null ? `${min}+ yrs` : min === max ? `${min} yrs` : `${min}–${max} yrs`
}

/** "Bengaluru, India" or "Bengaluru, India +2" */
export function placeLabel(locations: string[]): string {
  const [first, ...rest] = locations
  return first ? (rest.length ? `${first} +${rest.length}` : first) : ''
}

/** "₹18–25 LPA" for yearly rupee salaries, else the posted numbers; null when none is listed. */
export function salaryLabel(
  j: Pick<JobCard, 'salaryMin' | 'salaryMax' | 'salaryCurrency' | 'salaryPeriod'>,
): string | null {
  const values = [j.salaryMin, j.salaryMax].filter((v): v is number => v != null && v > 0)
  if (!values.length || !j.salaryCurrency) return null
  const yearly = !j.salaryPeriod || /year|annual/i.test(j.salaryPeriod)
  const range = (f: (n: number) => string) => [...new Set(values.map(f))].join('–')
  if (j.salaryCurrency === 'INR' && yearly && Math.max(...values) >= 100_000) {
    return `₹${range((n) => String(Number((n / 100_000).toFixed(1))))} LPA`
  }
  const amount = range((n) => n.toLocaleString('en-IN', { maximumFractionDigits: 0 }))
  return `${j.salaryCurrency} ${amount}${j.salaryPeriod ? ` / ${j.salaryPeriod.toLowerCase()}` : ''}`
}

/** A Gmail window with the message filled in; the user picks who it goes to and sends it themselves. */
export const gmailLink = (subject: string, body: string) =>
  `https://mail.google.com/mail/?${new URLSearchParams({ view: 'cm', fs: '1', su: subject, body })}`
