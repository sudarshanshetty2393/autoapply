import { describe, expect, it } from 'vitest'

import { rebalance, total } from './weights'

const base = { role: 30, mustHave: 40, niceToHave: 15, similarity: 15 }

describe('rebalance', () => {
  it('keeps the total at 100', () => {
    for (const v of [0, 1, 17, 33, 50, 99, 100]) {
      expect(total(rebalance(base, 'role', v))).toBe(100)
      expect(total(rebalance(base, 'similarity', v))).toBe(100)
    }
  })

  it('takes the difference from the others in proportion', () => {
    expect(rebalance(base, 'role', 51)).toEqual({ role: 51, mustHave: 28, niceToHave: 11, similarity: 10 })
  })

  it('spreads equally when the others are all zero', () => {
    expect(rebalance({ role: 100, mustHave: 0, niceToHave: 0, similarity: 0 }, 'role', 70)).toEqual({
      role: 70,
      mustHave: 10,
      niceToHave: 10,
      similarity: 10,
    })
  })

  it('clamps out-of-range values', () => {
    expect(rebalance(base, 'mustHave', 140).mustHave).toBe(100)
    expect(rebalance(base, 'mustHave', -5).mustHave).toBe(0)
  })
})
