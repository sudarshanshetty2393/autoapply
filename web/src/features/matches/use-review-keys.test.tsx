import { renderHook } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import { useReviewKeys } from './use-review-keys'

describe('useReviewKeys', () => {
  it('moves with j/k and acts on the current row', async () => {
    const setIndex = vi.fn()
    const onApprove = vi.fn()
    const onReject = vi.fn()
    const onOpen = vi.fn()
    renderHook(() =>
      useReviewKeys({ count: 3, index: 1, setIndex, onApprove, onReject, onOpen, onHelp: vi.fn(), enabled: true }),
    )

    await userEvent.keyboard('jka')
    expect(setIndex).toHaveBeenNthCalledWith(1, 2)
    expect(setIndex).toHaveBeenNthCalledWith(2, 0)
    expect(onApprove).toHaveBeenCalledWith(1)

    await userEvent.keyboard('r{Enter}')
    expect(onReject).toHaveBeenCalledWith(1)
    expect(onOpen).toHaveBeenCalledWith(1)
  })

  it('ignores keys typed into a text box', async () => {
    const onApprove = vi.fn()
    renderHook(() =>
      useReviewKeys({
        count: 3,
        index: 0,
        setIndex: vi.fn(),
        onApprove,
        onOpen: vi.fn(),
        onHelp: vi.fn(),
        enabled: true,
      }),
    )
    const input = document.createElement('input')
    document.body.appendChild(input)
    input.focus()
    await userEvent.keyboard('a')
    expect(onApprove).not.toHaveBeenCalled()
  })
})
