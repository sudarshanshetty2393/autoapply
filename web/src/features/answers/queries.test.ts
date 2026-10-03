import { expect, it } from 'vitest'

import { answerKey } from './queries'

it('answerKey makes a safe key from a question', () => {
  expect(answerKey('Notice period, in days?')).toBe('notice_period_in_days')
  expect(answerKey('  Why do you want to join?? ')).toBe('why_do_you_want_to_join')
  expect(answerKey('x'.repeat(80))).toHaveLength(50)
  expect(answerKey('??')).toMatch(/^q_[a-z0-9]+$/)
})
