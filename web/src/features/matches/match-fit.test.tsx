import { cleanup, render, screen, within } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { mockApi, renderWithQuery } from '@/test/render'
import { TooltipProvider } from '@/ui/tooltip'

import { MatchDrawer } from './match-drawer'
import { MatchRow } from './match-row'
import type { Match, MatchDetail } from './queries'

// the row's Tailor link needs no router here: a plain link is enough
vi.mock('@tanstack/react-router', async (load) => ({
  ...(await load<typeof import('@tanstack/react-router')>()),
  Link: ({
    children,
    to,
    params: _params,
    search: _search,
    ...rest
  }: Record<string, unknown> & { children?: ReactNode; to?: string }) => (
    <a href={to} {...rest}>
      {children}
    </a>
  ),
}))

const match: Match = {
  id: 'm1',
  createdAt: '',
  ctcEstimateLpa: 24,
  ctcSource: 'LISTED',
  fit: { score: 88, verdict: 'STRONG', reasons: ['3 years of Go services'], gaps: ['No Kubernetes'] },
  job: { id: 'j1', title: 'Backend Engineer', company: 'Acme', locations: 'Singapore', applyUrl: '#', workMode: null },
  missingSkills: [],
  postedAt: null,
  reason: 'Strong on Go',
  resume: { id: 'r1', name: 'Main', pick: 'SCORE', reason: null, versionId: 'v1', versionNo: 1 },
  score: 82,
  searchProfileId: 'p1',
  status: 'REVIEW',
  statusReason: null,
  tier: 1,
}

const row = (m: Match) =>
  render(
    <TooltipProvider>
      <MatchRow
        match={m}
        focused={false}
        reviewing
        onOpen={vi.fn()}
        onApprove={vi.fn()}
        onReject={vi.fn()}
        onFocus={vi.fn()}
      />
    </TooltipProvider>,
  )

describe('MatchRow fit chip', () => {
  afterEach(cleanup)

  it('shows the verdict and the AI score', () => {
    row(match)
    expect(screen.getByText('Strong fit')).toHaveTextContent('Strong fit 88')
  })

  it('names each verdict', () => {
    row({ ...match, fit: { ...match.fit!, verdict: 'STRETCH', score: 55 } })
    expect(screen.getByText('Stretch')).toBeInTheDocument()
  })

  it('says the review is pending until the AI has read the match', () => {
    row({ ...match, fit: null })
    expect(screen.getByText('AI review pending')).toBeInTheDocument()
  })
})

describe('MatchDrawer fit review', () => {
  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  const detail = (patch: Partial<MatchDetail>): MatchDetail => ({
    ...match,
    abroad: true,
    sponsorship: 'NO',
    analysis: null,
    scoreBreakdown: {
      role: '0.80',
      mustHave: '0.70',
      niceToHave: '0.50',
      similarity: '0.60',
      quick: '76.00',
      fit: '88',
    },
    ...patch,
  })

  it('lists why it fits, the gaps, and the visa line for a job abroad', async () => {
    mockApi({
      GET: {
        '/api/v1/jobs/matched/{id}': detail({}),
        '/api/v1/jobs/{id}': { jdText: 'Build services' },
        '/api/v1/resumes': { resumes: [], limit: 3, used: 0 },
      },
    })
    renderWithQuery(<MatchDrawer id="m1" onClose={vi.fn()} />)

    const reasons = await screen.findByRole('list', { name: 'Why it fits' })
    expect(within(reasons).getByText('3 years of Go services')).toBeInTheDocument()
    expect(within(screen.getByRole('list', { name: 'Gaps' })).getByText('No Kubernetes')).toBeInTheDocument()
    expect(screen.getByText('Outside India')).toBeInTheDocument()
    expect(screen.getByText(/Visa sponsorship:/)).toHaveTextContent('Visa sponsorship: not offered')
    // the new breakdown parts show next to the old ones, on their own scale
    expect(screen.getByText('Quick score')).toBeInTheDocument()
    expect(screen.getByText('AI fit')).toBeInTheDocument()
    expect(screen.getByText('76%')).toBeInTheDocument()
    expect(screen.queryByText('Experience fit')).not.toBeInTheDocument()
  })

  it('has no visa line for a job in India', async () => {
    mockApi({
      GET: {
        '/api/v1/jobs/matched/{id}': detail({ abroad: false, sponsorship: '' }),
        '/api/v1/jobs/{id}': { jdText: '' },
        '/api/v1/resumes': { resumes: [], limit: 3, used: 0 },
      },
    })
    renderWithQuery(<MatchDrawer id="m1" onClose={vi.fn()} />)

    await screen.findByRole('list', { name: 'Why it fits' })
    expect(screen.queryByText(/Visa sponsorship/)).not.toBeInTheDocument()
    expect(screen.queryByText('Outside India')).not.toBeInTheDocument()
  })
})
