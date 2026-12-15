import { cleanup, fireEvent, screen } from '@testing-library/react'
import { useState } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { mockApi, renderWithQuery } from '@/test/render'

import { SkillPicker } from './skill-picker'

function Picker({ start = [] as string[] }) {
  const [picked, setPicked] = useState(start)
  return (
    <>
      <SkillPicker suggested={['Go', 'Java']} picked={picked} onChange={setPicked} />
      <output data-testid="picked">{picked.join(',')}</output>
    </>
  )
}

describe('SkillPicker', () => {
  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  it('adds a skill that is not in our list, as typed', () => {
    mockApi({ GET: { '/api/v1/skills': [] } })
    renderWithQuery(<Picker />)
    const box = screen.getByRole('textbox', { name: 'Add a skill' })

    fireEvent.change(box, { target: { value: '  Tally Prime ' } })
    fireEvent.click(screen.getByRole('button', { name: 'Add “Tally Prime”' }))
    expect(screen.getByTestId('picked').textContent).toBe('Tally Prime')

    // Enter adds too; a skill already picked isn't offered again
    fireEvent.change(box, { target: { value: 'GST filing' } })
    fireEvent.keyDown(box, { key: 'Enter' })
    fireEvent.change(box, { target: { value: 'tally prime' } })
    expect(screen.queryByRole('button', { name: /Add “tally prime”/ })).toBeNull()
    expect(screen.getByTestId('picked').textContent).toBe('Tally Prime,GST filing')
  })

  it('selects every found skill at once', () => {
    renderWithQuery(<Picker />)
    fireEvent.click(screen.getByRole('button', { name: 'Select all 2 found' }))
    expect(screen.getByTestId('picked').textContent).toBe('Go,Java')
  })
})
