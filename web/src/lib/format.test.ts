import { describe, expect, it } from 'vitest'

import { formatLpa, formatNumber, formatPosted, resumeNameFromFile } from './format'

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

describe('formatPosted', () => {
  it('shows a date-only posting without a made-up time', () => {
    expect(formatPosted('2026-10-07T00:00:00Z')).toBe('7 Oct')
    expect(formatPosted(null)).toBe('—')
  })
})

describe('resumeNameFromFile', () => {
  it('turns a file name into a readable resume name', () => {
    expect(resumeNameFromFile('asha-rao_backend.pdf')).toBe('Asha Rao Backend')
    expect(resumeNameFromFile('Asha_Rao-SDE2.PDF')).toBe('Asha Rao SDE2')
  })
})
