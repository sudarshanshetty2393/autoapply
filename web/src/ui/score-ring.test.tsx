import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { ScoreRing } from './score-ring'

describe('ScoreRing', () => {
  it('reads the score out for screen readers and clamps it', () => {
    render(<ScoreRing score={140} />)
    expect(screen.getByText('Match score 100 out of 100')).toBeInTheDocument()
  })
})
