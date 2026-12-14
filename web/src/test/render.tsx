import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import type { ReactElement } from 'react'
import { vi } from 'vitest'

import { api } from '@/api/client'

/** Renders with a fresh query client that never retries, so a failed call shows at once. */
export function renderWithQuery(ui: ReactElement) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  return render(<QueryClientProvider client={client}>{ui}</QueryClientProvider>)
}

type Answer = unknown | ((init: unknown) => unknown)

/**
 * Answers the typed API client's GET and POST calls from a map of path → body (or a function of the request).
 * Returns the spies so a test can check what was sent; a path not in the map answers 404.
 */
export function mockApi(routes: { GET?: Record<string, Answer>; POST?: Record<string, Answer> }) {
  const answer = (table: Record<string, Answer> | undefined) => (path: string, init?: unknown) => {
    if (!table || !(path in table)) {
      return Promise.resolve({
        error: { message: `no mock for ${path}` },
        response: new Response(null, { status: 404 }),
      })
    }
    const a = table[path]
    const data = typeof a === 'function' ? (a as (i: unknown) => unknown)(init) : a
    return Promise.resolve({ data, response: new Response(null, { status: 200 }) })
  }
  return {
    GET: vi.spyOn(api, 'GET').mockImplementation(answer(routes.GET) as never),
    POST: vi.spyOn(api, 'POST').mockImplementation(answer(routes.POST) as never),
  }
}
