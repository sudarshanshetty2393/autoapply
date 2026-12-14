import type { Match } from './queries'

export type MatchTab = 'review' | 'queued' | 'dryrun' | 'applied' | 'closed' | 'skipped'

export const TABS: { key: MatchTab; label: string; statuses: string }[] = [
  { key: 'review', label: 'Review', statuses: 'REVIEW' },
  { key: 'queued', label: 'Queued', statuses: 'QUEUED,APPLYING' },
  { key: 'dryrun', label: 'Dry runs', statuses: 'DRY_RUN' },
  { key: 'applied', label: 'Applied', statuses: 'APPLIED' },
  { key: 'closed', label: 'Closed', statuses: 'REJECTED,EXPIRED,FAILED,CANCELLED,BLOCKED,NEEDS_INPUT' },
  { key: 'skipped', label: 'Skipped', statuses: '' },
]

export const STATUS_LABEL: Record<
  Match['status'],
  { label: string; tone: 'neutral' | 'accent' | 'amber' | 'good' | 'bad' }
> = {
  REVIEW: { label: 'To review', tone: 'accent' },
  QUEUED: { label: 'Queued', tone: 'amber' },
  APPLYING: { label: 'Applying now', tone: 'amber' },
  APPLIED: { label: 'Applied', tone: 'good' },
  DRY_RUN: { label: 'Dry run', tone: 'accent' },
  NEEDS_INPUT: { label: 'Needs answers', tone: 'amber' },
  BLOCKED: { label: 'Needs you', tone: 'amber' },
  FAILED: { label: 'Failed', tone: 'bad' },
  EXPIRED: { label: 'Closed', tone: 'neutral' },
  REJECTED: { label: 'Rejected', tone: 'neutral' },
  CANCELLED: { label: 'Cancelled', tone: 'neutral' },
}

export const SKIP_STAGES = [
  { value: '', label: 'All' },
  { value: 'TITLE', label: 'Title' },
  { value: 'LOCATION', label: 'Location' },
  { value: 'EXPERIENCE', label: 'Experience' },
  { value: 'CTC', label: 'Salary' },
  { value: 'CATEGORY', label: 'Category' },
  { value: 'SKILLS', label: 'Skills' },
  { value: 'SCORE', label: 'Score' },
  { value: 'FRESHNESS', label: 'Age' },
  { value: 'COMPANY', label: 'Company' },
  { value: 'DEDUP', label: 'Duplicate' },
]

export const CTC_SOURCE: Record<string, string> = {
  LISTED: 'from the posting',
  BAND: "from the company's usual band",
  UNKNOWN: 'not known',
}

/** The AI's verdict after reading the resume and the job together. */
export const FIT_VERDICT: Record<string, { label: string; tone: 'good' | 'amber' | 'bad' }> = {
  STRONG: { label: 'Strong fit', tone: 'good' },
  GOOD: { label: 'Good fit', tone: 'good' },
  STRETCH: { label: 'Stretch', tone: 'amber' },
  WEAK: { label: 'Weak fit', tone: 'bad' },
}

/** What a job abroad says about a work visa. */
export const SPONSORSHIP: Record<string, string> = {
  YES: 'mentioned',
  NO: 'not offered',
  UNKNOWN: 'not stated',
}
