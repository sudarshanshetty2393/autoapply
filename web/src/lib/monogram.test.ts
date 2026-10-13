import { describe, expect, it } from 'vitest'

import { hueOf, initials } from '@/lib/monogram'

describe('monogram', () => {
  it('takes two letters from a name', () => {
    expect(initials('Analog Devices')).toBe('AD')
    expect(initials('Zscaler')).toBe('ZS')
    expect(initials('Eka.care')).toBe('EC')
    expect(initials('  ')).toBe('?')
  })

  it('gives a name the same hue every time', () => {
    expect(hueOf('Razorpay')).toBe(hueOf('razorpay'))
    expect(hueOf('Razorpay')).toBeGreaterThanOrEqual(1)
    expect(hueOf('Razorpay')).toBeLessThanOrEqual(6)
  })
})
