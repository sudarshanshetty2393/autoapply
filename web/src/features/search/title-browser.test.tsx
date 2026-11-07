import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { TitleBrowser } from './title-browser'

describe('TitleBrowser', () => {
  afterEach(cleanup)

  it('adds the picked titles in one go, skipping ones already in the search', async () => {
    const user = userEvent.setup()
    const onChange = vi.fn()
    render(<TitleBrowser categories={['CIVIL']} value={['Civil Engineer']} onChange={onChange} />)

    await user.click(screen.getByRole('button', { name: /browse titles/i }))
    expect(screen.getByRole('button', { name: /civil engineer/i })).toBeDisabled()

    await user.click(screen.getByRole('button', { name: 'Site Engineer' }))
    await user.click(screen.getByRole('button', { name: 'Structural Engineer' }))
    await user.click(screen.getByRole('button', { name: 'Add 2 titles' }))

    expect(onChange).toHaveBeenCalledWith(['Civil Engineer', 'Site Engineer', 'Structural Engineer'])
  })

  it('searches titles from every category', async () => {
    const user = userEvent.setup()
    render(<TitleBrowser categories={['BACKEND']} value={[]} onChange={vi.fn()} />)

    await user.click(screen.getByRole('button', { name: /browse titles/i }))
    expect(screen.queryByRole('button', { name: 'Staff Nurse' })).not.toBeInTheDocument()

    await user.type(screen.getByRole('textbox', { name: 'Search job titles' }), 'nurse')
    expect(screen.getByRole('button', { name: 'Staff Nurse' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Backend Engineer' })).not.toBeInTheDocument()
  })

  it('stops at the per-search limit', async () => {
    const user = userEvent.setup()
    render(<TitleBrowser categories={['CIVIL']} value={['A', 'B']} onChange={vi.fn()} max={3} />)

    await user.click(screen.getByRole('button', { name: /browse titles/i }))
    await user.click(screen.getByRole('button', { name: 'Civil Engineer' }))
    expect(screen.getByRole('button', { name: 'Site Engineer' })).toBeDisabled()
    expect(screen.getByText(/the most that fits/)).toBeInTheDocument()
  })
})
