import { describe, expect, it } from 'vitest'

import { formatLpa, formatNumber } from './format'

describe('format', () => {
  it('writes salaries in LPA', () => {
    expect(formatLpa(18)).toBe('18 LPA')
    expect(formatLpa(18.54)).toBe('18.5 LPA')
    expect(formatLpa(null)).toBe('—')
  })

  it('groups numbers the Indian way', () => {
    expect(formatNumber(1234567)).toBe('12,34,567')
  })
})
