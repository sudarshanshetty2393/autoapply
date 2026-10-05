import type { Controls } from './queries'

/**
 * Why Start is not offered right now, or null. Outside the active hours the user changes the hours in
 * Settings first; the server refuses a start then too, this only explains it before the click.
 */
export function startBlocked(c: Pick<Controls, 'inActiveHours' | 'activeHoursStart' | 'activeHoursEnd'>) {
  if (c.inActiveHours) return null
  return `You can start only inside your active hours (${c.activeHoursStart}–${c.activeHoursEnd}). Change them in Settings to start now.`
}
