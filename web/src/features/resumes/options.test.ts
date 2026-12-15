import { describe, expect, it } from 'vitest'

import { atsVerdict, fileSize, timeLeft } from './options'

describe('timeLeft', () => {
  const now = Date.UTC(2026, 9, 3, 12)
  it('shows hours and minutes', () => expect(timeLeft(now + (18 * 60 + 20) * 60_000, now)).toBe('18 h 20 min'))
  it('drops zero minutes', () => expect(timeLeft(now + 2 * 3_600_000, now)).toBe('2 h'))
  it('shows minutes under an hour', () => expect(timeLeft(now + 45 * 60_000, now)).toBe('45 min'))
  it('rounds the last minute', () => expect(timeLeft(now + 20_000, now)).toBe('under a minute'))
})

describe('fileSize', () => {
  it('uses KB below a megabyte', () => expect(fileSize(120 * 1024)).toBe('120 KB'))
  it('uses MB above', () => expect(fileSize(1.5 * 1024 * 1024)).toBe('1.5 MB'))
})

describe('atsVerdict', () => {
  it('reads the score in plain words', () => {
    expect(atsVerdict('STRONG').label).toBe('Strong for ATS')
    expect(atsVerdict('ALMOST').label).toBe('Almost there')
    expect(atsVerdict('NEEDS_WORK').label).toBe('Needs work')
    expect(atsVerdict(undefined).label).toBe('Needs work')
  })
})
