import { renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useGlobalKeys } from './go-keys'

const press = (key: string, init: KeyboardEventInit = {}, target: EventTarget = window) =>
  target.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...init }))

describe('useGlobalKeys', () => {
  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('opens the palette with ⌘K and Ctrl+K', () => {
    const onPalette = vi.fn()
    renderHook(() => useGlobalKeys({ onPalette, onGo: vi.fn() }))
    press('k', { metaKey: true })
    press('k', { ctrlKey: true })
    expect(onPalette).toHaveBeenCalledTimes(2)
  })

  it('navigates on "g" then a page letter', () => {
    const onGo = vi.fn()
    renderHook(() => useGlobalKeys({ onPalette: vi.fn(), onGo }))
    press('g')
    press('h')
    expect(onGo).toHaveBeenCalledWith('/history')
  })

  it('ignores a page letter without "g" first, and an unknown letter', () => {
    const onGo = vi.fn()
    renderHook(() => useGlobalKeys({ onPalette: vi.fn(), onGo }))
    press('h')
    press('g')
    press('z')
    press('h')
    expect(onGo).not.toHaveBeenCalled()
  })

  it('ignores keys typed into a field', () => {
    const onGo = vi.fn()
    renderHook(() => useGlobalKeys({ onPalette: vi.fn(), onGo }))
    const input = document.body.appendChild(document.createElement('input'))
    press('g', {}, input)
    press('m', {}, input)
    expect(onGo).not.toHaveBeenCalled()
  })

  it('stays out of the way while a dialog is open, except for ⌘K', () => {
    const onGo = vi.fn()
    const onPalette = vi.fn()
    renderHook(() => useGlobalKeys({ onPalette, onGo }))
    document.body.appendChild(document.createElement('div')).setAttribute('role', 'dialog')
    press('g')
    press('m')
    press('k', { metaKey: true })
    expect(onGo).not.toHaveBeenCalled()
    expect(onPalette).toHaveBeenCalledOnce()
  })
})
