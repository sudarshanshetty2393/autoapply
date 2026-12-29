import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, expect, it, vi } from 'vitest'

import { PlanBadge } from './plan-badge'
import { type MyPlan, planQuery } from './queries'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, 'aria-label': label }: { children?: ReactNode; 'aria-label'?: string }) => (
    <a href="#x" aria-label={label}>
      {children}
    </a>
  ),
}))

afterEach(cleanup)

const show = (plan: MyPlan['plan'], everything = false) => {
  const qc = new QueryClient()
  qc.setQueryData(planQuery.queryKey, { plan, everything, features: [] } as unknown as MyPlan)
  render(
    <QueryClientProvider client={qc}>
      <PlanBadge />
    </QueryClientProvider>,
  )
}

it('names a paid plan beside the logo', () => {
  show('PRO')
  expect(screen.getByRole('link', { name: 'Your plan: Pro' })).toHaveTextContent('Pro')
  cleanup()
  show('PRO_PLUS')
  expect(screen.getByRole('link', { name: 'Your plan: Pro+' })).toHaveTextContent('Pro+')
})

it('shows nothing on Free or an open admin account', () => {
  show('FREE')
  expect(screen.queryByRole('link')).toBeNull()
  cleanup()
  show('PRO_PLUS', true)
  expect(screen.queryByRole('link')).toBeNull()
})
