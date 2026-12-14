import { describe, expect, it } from 'vitest'

import { parseDate } from '../src/workday/fill'
import { normalize, pickOption } from '../src/workday/match'

describe('pickOption', () => {
  const sources = ['Company Website', 'Job Board > LinkedIn', 'Job Board > Naukri', 'Referral', 'Other']

  it('prefers the same words, then a prefix, then containing words', () => {
    expect(pickOption(sources, 'company website')).toBe('Company Website')
    expect(pickOption(sources, 'LinkedIn')).toBe('Job Board > LinkedIn')
    expect(pickOption(['India (+91)', 'Indonesia (+62)'], 'India')).toBe('India (+91)')
    expect(pickOption(['Yes', 'No'], 'no')).toBe('No')
    expect(pickOption(['B.Tech', 'M.Tech'], 'B.E.')).toBeNull()
    expect(pickOption(sources, '')).toBeNull()
  })

  it('normalizes like the server', () => {
    expect(normalize('  C++ / C#, Go! ')).toBe('c++ c# go')
  })
})

describe('parseDate', () => {
  it('reads the formats JobStride sends', () => {
    expect(parseDate('12/08/2026')).toEqual({ month: '12', day: '08', year: '2026' })
    expect(parseDate('6/2025')).toEqual({ month: '06', year: '2025' })
    expect(parseDate('2025-06-30')).toEqual({ month: '06', day: '30', year: '2025' })
    expect(parseDate('2025')).toEqual({ year: '2025' })
    expect(parseDate('soon')).toBeNull()
  })
})
