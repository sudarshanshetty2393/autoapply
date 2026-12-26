import { act, cleanup, renderHook } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/api/client'

import * as queries from './queries'
import { useAutosave } from './use-autosave'

const draft = (source: string, name = 'Mine'): queries.Draft => ({
  name,
  template: 'LATEX',
  target: '',
  content: { source, doc: null, contact: null },
})

const client = new QueryClient()
const wrapper = ({ children }: { children: ReactNode }) => (
  <QueryClientProvider client={client}>{children}</QueryClientProvider>
)
const start = () => renderHook(({ d }) => useAutosave('w1', d, 1), { wrapper, initialProps: { d: draft('one') } })
const tick = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms))

describe('useAutosave', () => {
  let save: ReturnType<typeof vi.spyOn>
  beforeEach(() => {
    vi.useFakeTimers()
    let revision = 1
    save = vi.spyOn(queries, 'saveWritten').mockImplementation(async () => {
      await new Promise((r) => setTimeout(r, 300))
      return { revision: ++revision, score: 70, updatedAt: '' }
    })
  })
  afterEach(() => {
    cleanup()
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('saves once after a pause, and text typed during a save goes in the next one', async () => {
    const h = start()
    h.rerender({ d: draft('two') })
    h.rerender({ d: draft('three') })
    await tick(1100)
    expect(save).toHaveBeenCalledTimes(1)
    h.rerender({ d: draft('four') }) // the first save is still on its way
    await tick(300)
    expect(h.result.current.state.is).toBe('unsaved')
    await tick(1500)
    expect(save.mock.calls.map((c: unknown[]) => c[2])).toEqual([1, 2])
    expect(h.result.current.state.is).toBe('saved')
  })

  it('stops when another tab saved, and tries again after a lost connection', async () => {
    save.mockRejectedValueOnce(new ApiError(0, 'offline', 'NETWORK'))
    const h = start()
    h.rerender({ d: draft('two') })
    await tick(1100)
    expect(h.result.current.state).toEqual({ is: 'failed', message: 'offline' })
    await tick(5400)
    expect(h.result.current.state.is).toBe('saved')

    save.mockRejectedValueOnce(new ApiError(409, 'changed', 'CONFLICT'))
    h.rerender({ d: draft('three') })
    await tick(1100)
    expect(h.result.current.state.is).toBe('outdated')
    await tick(20_000)
    expect(save).toHaveBeenCalledTimes(3)
  })

  it('numbers each save of this editor, so one whose answer got lost can be sent again', async () => {
    save.mockRejectedValueOnce(new ApiError(0, 'offline', 'NETWORK'))
    const h = start()
    h.rerender({ d: draft('two') })
    await tick(1100)
    h.rerender({ d: draft('three') })
    await tick(5400)
    const tags = save.mock.calls.map((c: unknown[]) => c[3] as queries.SaveTag)
    expect(tags.map((t: queries.SaveTag) => t.save)).toEqual([1, 2])
    expect(tags[0].editor).toBe(tags[1].editor)
    expect(tags[0].editor).toHaveLength(32)
  })

  it('sends what is left when the page closes, and never an empty name', async () => {
    const h = start()
    h.rerender({ d: draft('two', ' ') })
    await tick(3000)
    expect(save).not.toHaveBeenCalled()
    h.rerender({ d: draft('two') })
    h.unmount()
    await tick(500)
    expect(save).toHaveBeenCalledTimes(1)
    expect(save.mock.calls[0]![1]).toMatchObject({ name: 'Mine', content: { source: 'two' } })
  })
})
