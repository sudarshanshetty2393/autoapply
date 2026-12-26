import { describe, expect, it } from 'vitest'

import type { Doc } from './queries'
import { allSections, withoutExtra } from './sections'

describe('sections of a written resume', () => {
  it('keeps the order written, then the ones not there yet', () => {
    const extra = [{ title: 'Talks', text: [], items: [] }]
    const doc = { sections: ['skills', 'extra:0', 'gone'], extra } as unknown as Doc
    expect(allSections(doc).slice(0, 3)).toEqual(['skills', 'extra:0', 'summary'])
    expect(allSections(doc)).toHaveLength(8)
  })

  it('moves later own sections up when one is removed', () => {
    expect(withoutExtra(['extra:2', 'skills', 'extra:0', 'extra:1'], 1)).toEqual(['extra:1', 'skills', 'extra:0'])
  })
})
