export const ROLE_TAGS = ['Backend', 'Frontend', 'Full Stack', 'SDE-1', 'SDE-2', 'Platform', 'Data', 'DevOps', 'Mobile']

/** "18 h 20 min", "45 min", "under a minute" */
export function timeLeft(until: number, now: number) {
  const min = Math.ceil((until - now) / 60_000)
  if (min <= 1) return 'under a minute'
  const h = Math.floor(min / 60)
  const m = min % 60
  if (h === 0) return `${m} min`
  return m ? `${h} h ${m} min` : `${h} h`
}

export const fileSize = (bytes: number) =>
  bytes >= 1024 * 1024 ? `${(bytes / 1024 / 1024).toFixed(1)} MB` : `${Math.max(1, Math.round(bytes / 1024))} KB`

/** The verdict for a score: what it means for the user in a few words. */
export function atsVerdict(score: number) {
  if (score >= 85) return { label: 'Ready for ATS', tone: 'text-good' }
  if (score >= 70) return { label: 'Almost ready', tone: 'text-amber' }
  return { label: 'Needs work', tone: 'text-bad' }
}
