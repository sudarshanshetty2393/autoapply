import { describe, expect, it } from 'vitest'

import { gmailLink, placeLabel, salaryLabel, yearsLabel } from './labels'

describe('job labels', () => {
  it('reads years', () => {
    expect(yearsLabel(1, 3)).toBe('1–3 yrs')
    expect(yearsLabel(3, null)).toBe('3+ yrs')
    expect(yearsLabel(0, 0)).toBe('0 yrs')
    expect(yearsLabel(null, 2)).toBeNull()
  })

  it('shows salaries only when the posting lists them', () => {
    const none = { salaryMin: null, salaryMax: null, salaryCurrency: null, salaryPeriod: null }
    expect(salaryLabel(none)).toBeNull()
    expect(salaryLabel({ ...none, salaryMin: 1_800_000, salaryMax: 2_500_000, salaryCurrency: 'INR' })).toBe(
      '₹18–25 LPA',
    )
    expect(salaryLabel({ salaryMin: 90_000, salaryMax: 90_000, salaryCurrency: 'USD', salaryPeriod: 'YEAR' })).toBe(
      'USD 90,000 / year',
    )
  })

  it('shortens places and keeps line breaks in mail', () => {
    expect(placeLabel(['Pune', 'Mumbai', 'Delhi'])).toBe('Pune +2')
    expect(placeLabel([])).toBe('')
    expect(new URL(gmailLink('A & B', 'Hi,\n\nYou')).searchParams.get('body')).toBe('Hi,\n\nYou')
  })
})
