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

/** While the bot is off there is no queue and no dry run: what you approved waits in Apply by hand. */
const TABS_BY_HAND: typeof TABS = [
  { key: 'review', label: 'Review', statuses: 'REVIEW' },
  { key: 'queued', label: 'Approved', statuses: 'QUEUED,APPLYING,BLOCKED,NEEDS_INPUT,DRY_RUN' },
  { key: 'applied', label: 'Applied', statuses: 'APPLIED' },
  { key: 'closed', label: 'Closed', statuses: 'REJECTED,EXPIRED,FAILED,CANCELLED' },
  { key: 'skipped', label: 'Skipped', statuses: '' },
]

export const matchTabs = (bot: boolean) => (bot ? TABS : TABS_BY_HAND)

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

const TO_APPLY: Match['status'][] = ['QUEUED', 'BLOCKED', 'NEEDS_INPUT', 'DRY_RUN']

export const matchStatus = (s: Match['status'], bot: boolean) =>
  !bot && TO_APPLY.includes(s) ? { label: 'Apply by hand', tone: 'amber' as const } : STATUS_LABEL[s]

export const SKIP_STAGES = [
  { value: '', label: 'All' },
  { value: 'TITLE', label: 'Title' },
  { value: 'LOCATION', label: 'Location' },
  { value: 'EXPERIENCE', label: 'Experience' },
  { value: 'CTC', label: 'Salary' },
  { value: 'CATEGORY', label: 'Category' },
  { value: 'SKILLS', label: 'Skills' },
  { value: 'SCORE', label: 'No resume' },
  { value: 'FRESHNESS', label: 'Age' },
  { value: 'COMPANY', label: 'Company' },
  { value: 'DEDUP', label: 'Duplicate' },
]

export const CTC_SOURCE: Record<string, string> = {
  LISTED: 'from the posting',
  BAND: "from the company's usual band",
  UNKNOWN: 'not known',
}

/** What a job abroad says about a work visa. */
export const SPONSORSHIP: Record<string, string> = {
  YES: 'mentioned',
  NO: 'not offered',
  UNKNOWN: 'not stated',
}
