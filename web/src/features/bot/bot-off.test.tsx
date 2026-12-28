import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  type AnyRouter,
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { type Me, meQuery } from '@/features/auth/queries'
import { NeedsYouCard, Pipeline } from '@/features/dashboard/parts'
import type { Dashboard } from '@/features/dashboard/queries'
import { matchStatus, matchTabs } from '@/features/matches/status'

window.scrollTo = vi.fn() as typeof window.scrollTo

const data = {
  today: { matched: 4, applied: 1, dryRuns: 7 },
  waiting: { review: 3, queued: 5, queue: 2, questions: 18 },
  queue: [{ id: 'q1', title: 'Backend Engineer', company: 'Setu', at: '2026-12-20T10:00:00Z', reason: 'NO_HANDLER' }],
} as unknown as Dashboard

function show(botEnabled: boolean) {
  const client = new QueryClient()
  client.setQueryData(meQuery.queryKey, { botEnabled } as Me)
  const root = createRootRoute({
    component: () => (
      <>
        <Pipeline data={data} />
        <NeedsYouCard data={data} />
      </>
    ),
  })
  const router = createRouter({ routeTree: root, history: createMemoryHistory({ initialEntries: ['/'] }) })
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router as AnyRouter} />
    </QueryClientProvider>,
  )
}

describe('the bot switch', () => {
  afterEach(cleanup)

  it('off: no queue, dry runs or bot questions, only jobs to apply to by hand', async () => {
    show(false)
    expect(await screen.findByText('To apply by hand')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Apply by hand' })).toBeInTheDocument()
    expect(screen.getByText('Backend Engineer')).toBeInTheDocument()
    expect(document.body).not.toHaveTextContent(/dry run|apply queue|question|bot|Not automated/i)
  })

  it('on: everything of the bot is back', async () => {
    show(true)
    expect(await screen.findByText('In the apply queue')).toBeInTheDocument()
    expect(screen.getByText("7 of today's were dry runs")).toBeInTheDocument()
    expect(screen.getByText('18 questions to answer')).toBeInTheDocument()
    expect(screen.getByText('Not automated')).toBeInTheDocument()
  })

  it('off: every status has a tab, and approved jobs say where they are', () => {
    const statuses = (bot: boolean) =>
      matchTabs(bot)
        .flatMap((t) => t.statuses.split(','))
        .filter(Boolean)
        .sort()
    expect(statuses(false)).toEqual(statuses(true))
    expect(matchTabs(false).map((t) => t.label)).not.toContain('Dry runs')
    expect(matchStatus('BLOCKED', false).label).toBe('Apply by hand')
    expect(matchStatus('BLOCKED', true).label).toBe('Needs you')
  })
})
