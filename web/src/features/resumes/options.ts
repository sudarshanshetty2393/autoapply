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

/** The server's verdict on an ATS score, in a few plain words with its colour. */
export function atsVerdict(verdict: string | undefined) {
  if (verdict === 'STRONG') return { label: 'Strong for ATS', tone: 'text-good', pill: 'good' } as const
  if (verdict === 'ALMOST') return { label: 'Almost there', tone: 'text-amber', pill: 'amber' } as const
  return { label: 'Needs work', tone: 'text-bad', pill: 'bad' } as const
}

/** Why the score never reaches 100, shown under every score. */
export const atsScoreNote = (max: number | undefined) =>
  `No ATS publishes a score. We top out at ${max ?? 86} because no check can be certain; this measures what's known to trip ATS up, using your real jobs' keywords.`
