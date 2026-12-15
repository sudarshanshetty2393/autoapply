import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { usePickedSkills } from './use-picked-skills'

describe('usePickedSkills', () => {
  it('follows suggestions that arrive while the resume is read, until the user picks', () => {
    const { result, rerender } = renderHook(({ saved, suggested }) => usePickedSkills(saved, suggested), {
      initialProps: { saved: [] as string[], suggested: [] as string[] },
    })
    expect(result.current[0]).toEqual([])

    // the reading finishes after the form appeared: every suggestion is picked
    rerender({ saved: [], suggested: ['Go', 'Java', 'Kafka'] })
    expect(result.current[0]).toEqual(['Go', 'Java', 'Kafka'])

    // the user's own change sticks
    act(() => result.current[1](['Go']))
    rerender({ saved: [], suggested: ['Go', 'Java', 'Kafka', 'SQL'] })
    expect(result.current[0]).toEqual(['Go'])
  })

  it('starts from the saved skills when there are some', () => {
    const { result } = renderHook(() => usePickedSkills(['Java'], ['Go', 'Java']))
    expect(result.current[0]).toEqual(['Java'])
  })
})
