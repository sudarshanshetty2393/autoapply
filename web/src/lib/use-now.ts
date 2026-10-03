import { useEffect, useState } from 'react'

/** The current time, updated every `ms` (for countdowns). */
export function useNow(ms = 1000) {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), ms)
    return () => clearInterval(t)
  }, [ms])
  return now
}

/** "in 2 min 05 s", "in 45 s", "now" */
export function countdown(target: number, now: number) {
  const s = Math.round((target - now) / 1000)
  if (s <= 0) return 'now'
  const m = Math.floor(s / 60)
  const rest = String(s % 60).padStart(2, '0')
  return m > 0 ? `in ${m} min ${rest} s` : `in ${s} s`
}
