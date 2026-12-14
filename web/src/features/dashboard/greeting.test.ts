import { describe, expect, it } from 'vitest'

import { greeting, greetingName } from './greeting'

describe('greetingName', () => {
  it('uses the first word of the profile full name', () => {
    expect(greetingName('Sudarshan Shetty', 'shettysudarshan09')).toBe('Sudarshan')
  })

  it('ignores extra spaces in the profile name', () => {
    expect(greetingName('  Asha   Rao ', 'asha.rao')).toBe('Asha')
  })

  it('falls back to the account name when the profile has no name', () => {
    expect(greetingName(null, 'shettysudarshan09')).toBe('shettysudarshan09')
    expect(greetingName('   ', 'Ravi Kumar')).toBe('Ravi')
    expect(greetingName(undefined, undefined)).toBeUndefined()
  })
})

describe('greeting', () => {
  it('follows the time of day', () => {
    expect(greeting(3)).toBe('Working late')
    expect(greeting(9)).toBe('Good morning')
    expect(greeting(14)).toBe('Good afternoon')
    expect(greeting(20)).toBe('Good evening')
  })
})
