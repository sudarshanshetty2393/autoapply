import { expect, it } from 'vitest'

import { matchWords } from './match-words'

it('needs every word, and prefers word starts', () => {
  expect(matchWords('company Airbnb', 'air')).toBe(1)
  expect(matchWords('review Senior Staff Software Engineer Druva', 'air')).toBe(0)
  expect(matchWords('go Search profiles', 'search prof')).toBe(1)
  expect(matchWords('go Search profiles', 'earch')).toBe(0.5)
  expect(matchWords('go History', 'hist x')).toBe(0)
  expect(matchWords('company C++ Shop', 'c++')).toBe(1)
})
