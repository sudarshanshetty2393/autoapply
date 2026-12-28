import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, expect, it, vi } from 'vitest'

import { JobRow } from '@/features/discover/job-row'
import type { JobCard } from '@/features/discover/queries'
import { MatchRow } from '@/features/matches/match-row'
import type { Match } from '@/features/matches/queries'
import { TooltipProvider } from '@/ui/tooltip'

import { LeftToOpen, LockedNote } from './locked'
import { CompareTable, MyPlanPanel, PlanCards } from './plans-view'
import { type MyPlan, type PlanFeature, planQuery } from './queries'
import { daysLeftText, lockedTitle, nextPlanText, withLeft } from './text'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children }: { children?: ReactNode }) => <a href="#x">{children}</a>,
  useNavigate: () => () => undefined,
}))

const feature = (f: Partial<PlanFeature>): PlanFeature => ({
  feature: 'JOB_VIEWS',
  limit: 50,
  used: 12,
  left: 38,
  nextPlan: 'PRO',
  nextLimit: -1,
  limits: [50, -1, -1],
  ...f,
})

const myPlan = (p: Partial<MyPlan>): MyPlan => ({
  plan: 'FREE',
  everything: false,
  endsAt: null,
  refillsAt: '2027-01-01T00:00:00+05:30',
  tailorTries: 2,
  messageTries: 3,
  features: [],
  ...p,
})

function show(ui: ReactNode, ...features: PlanFeature[]) {
  const client = new QueryClient({ defaultOptions: { queries: { staleTime: Infinity } } })
  client.setQueryData(planQuery.queryKey, myPlan({ features }))
  render(
    <QueryClientProvider client={client}>
      <TooltipProvider>{ui}</TooltipProvider>
    </QueryClientProvider>,
  )
}
afterEach(cleanup)

it('says what the next plan gives', () => {
  expect(nextPlanText(feature({}))).toBe('Pro (₹499 for 30 days) has no limit.')
  expect(nextPlanText(feature({ feature: 'TAILORING', nextLimit: 30 }))).toBe(
    'Pro (₹499 for 30 days) gives 30 a month.',
  )
  expect(nextPlanText(feature({ feature: 'RESUMES', nextLimit: 5 }))).toBe('Pro (₹499 for 30 days) has room for 5.')
  expect(nextPlanText(feature({ feature: 'EXTENSION', nextLimit: 1 }))).toBe('Pro (₹499 for 30 days) includes it.')
  expect(nextPlanText(feature({ nextPlan: '' }))).toBe('')
  expect(lockedTitle('BACKEND')).toMatch(/backend.* job$/i)
  expect(lockedTitle('')).toBe('Job')
  expect([withLeft('Reword', -1, 'None'), withLeft('Reword', 2, 'None'), withLeft('Reword', 0, 'None')]).toEqual([
    'Reword',
    'Reword (2 left)',
    'None',
  ])
})

const job = {
  id: 'j1',
  locked: true,
  kind: 'BACKEND',
  cities: ['Bengaluru'],
  workMode: 'HYBRID',
  fit: 82,
  fitLabel: 'STRONG',
  postedAt: '2026-12-20T00:00:00Z',
} as unknown as JobCard

it('offers to open a locked job until the views run out', () => {
  show(<JobRow job={job} scored />, feature({}))
  expect(screen.getByText(/Bengaluru/)).toBeTruthy()
  expect(screen.getByRole<HTMLButtonElement>('button', { name: /uses 1 of 38 left/ }).disabled).toBe(false)
  cleanup()
  show(<JobRow job={job} scored />, feature({ used: 50, left: 0 }))
  expect(screen.getByRole<HTMLButtonElement>('button', { name: /none left/ }).disabled).toBe(true)
})

it('a locked match can be opened or rejected, not approved', () => {
  const match = {
    id: 'm1',
    locked: true,
    kind: 'BACKEND',
    cities: ['Pune'],
    status: 'REVIEW',
    missingSkills: [],
    job: { company: '', title: '', locations: '', workMode: null },
    resume: { name: '' },
  } as unknown as Match
  const noop = () => undefined
  show(
    <MatchRow match={match} focused={false} reviewing onOpen={noop} onApprove={noop} onReject={noop} onFocus={noop} />,
    feature({ feature: 'MATCH_VIEWS', limit: 10, left: 7 }),
  )
  expect(screen.getByRole('button', { name: /uses 1 of 7 left/ })).toBeTruthy()
  expect(screen.getByRole('button', { name: /^Reject/ })).toBeTruthy()
  expect(screen.queryByRole('button', { name: /^Approve/ })).toBeNull()
  expect(screen.queryByText('Tailor')).toBeNull()
})

it('counts what is left, and says nothing without a limit', () => {
  show(<LeftToOpen feature="JOB_VIEWS" noun="jobs" />, feature({}))
  expect(screen.getByText('38 of 50')).toBeTruthy()
  cleanup()
  show(<LeftToOpen feature="JOB_VIEWS" noun="jobs" />, feature({ limit: -1, left: -1 }))
  expect(screen.queryByText(/left to open/)).toBeNull()
})

it('a locked feature names the plan that has it and links to the plans', () => {
  show(
    <LockedNote feature="EXTENSION">It fills forms.</LockedNote>,
    feature({ feature: 'EXTENSION', limit: 0, used: 0, left: 0, nextLimit: 1 }),
  )
  expect(screen.getByText(/Pro \(₹499 for 30 days\) includes it/)).toBeTruthy()
  expect(screen.getByRole('link', { name: 'See plans' })).toBeTruthy()
})

it('the Plans page marks the plan, counts what is used and takes every limit from the server', () => {
  const features = [
    feature({}),
    feature({ feature: 'MESSAGES', limit: 0, used: 0, left: 0, limits: [0, 11, 30] }),
    feature({ feature: 'EXTENSION', limit: 0, used: 0, left: 0, limits: [0, 1, 1] }),
  ]
  const plan = myPlan({ features })
  show(
    <>
      <MyPlanPanel plan={plan} />
      <PlanCards plan={plan} />
      <CompareTable plan={plan} wanted="EXTENSION" />
    </>,
  )
  expect(screen.getByText('You are on Free')).toBeTruthy()
  expect(screen.getByText('12 of 50 used')).toBeTruthy()
  expect(screen.getAllByText('Your plan')).toHaveLength(1)
  expect(screen.getByText('11 a month')).toBeTruthy()
  const row = screen.getByRole('rowheader', { name: /Browser extension/ }).closest('tr')!
  expect(row.textContent).toContain('Not includedIncludedIncluded')
  const buy = screen.getAllByRole<HTMLButtonElement>('button', { name: /not on sale yet/ })
  expect(buy).toHaveLength(2)
  expect(buy.every((b) => b.disabled)).toBe(true)
})

it('counts the days a plan has left', () => {
  const now = Date.parse('2026-12-28T10:00:00Z')
  expect(daysLeftText('2027-01-09T09:00:00Z', now)).toBe('12 days left')
  expect(daysLeftText('2026-12-28T20:00:00Z', now)).toBe('Last day')
})
