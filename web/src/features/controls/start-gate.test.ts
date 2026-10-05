import { expect, it } from 'vitest'

import { startBlocked } from './start-gate'

it('blocks Start outside the active hours, with the hours in the message', () => {
  expect(startBlocked({ inActiveHours: true, activeHoursStart: '09:00', activeHoursEnd: '21:00' })).toBeNull()
  expect(startBlocked({ inActiveHours: false, activeHoursStart: '09:00', activeHoursEnd: '21:00' })).toContain(
    '(09:00–21:00)',
  )
})
