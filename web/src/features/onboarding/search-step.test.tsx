import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { mockApi, renderWithQuery } from '@/test/render'

import { SearchStep } from './search-step'

const options = {
  cities: [
    { key: 'bengaluru', name: 'Bengaluru', state: 'Karnataka' },
    { key: 'pune', name: 'Pune', state: 'Maharashtra' },
  ],
  countries: [
    { code: 'IN', name: 'India' },
    { code: 'SG', name: 'Singapore' },
  ],
  bands: [],
}

const resumes = {
  limit: 3,
  used: 1,
  resumes: [{ id: 'r1', isDefault: true, currentVersion: { focus: { experienceYears: 2.5 } }, draftVersion: null }],
}

describe('SearchStep', () => {
  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  it('creates the first search only when saved, with the band from the resume', async () => {
    const user = userEvent.setup()
    const onDone = vi.fn()
    const calls = mockApi({
      GET: { '/api/v1/search-profiles': [], '/api/v1/resumes': resumes, '/api/v1/search-options': options },
      POST: { '/api/v1/search-profiles': { id: 'p1' } },
    })
    renderWithQuery(<SearchStep onDone={onDone} />)

    expect(await screen.findByText('From your resume: 2.5 years')).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: '1–3 yrs' })).toHaveAttribute('data-state', 'on')
    expect(screen.getByRole('checkbox', { name: 'Anywhere in India' })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Remote jobs open to India' })).toBeChecked()
    // opening the step saves nothing
    expect(calls.POST).not.toHaveBeenCalled()

    // a category is required
    await user.click(screen.getByRole('button', { name: /save and continue/i }))
    expect(screen.getByText('Pick at least one category')).toBeInTheDocument()
    expect(calls.POST).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Backend' }))
    await user.click(screen.getByRole('checkbox', { name: 'Include internships' }))
    await user.click(screen.getByRole('button', { name: /save and continue/i }))

    await waitFor(() => expect(onDone).toHaveBeenCalled())
    expect(calls.POST).toHaveBeenCalledTimes(1)
    const [path, init] = calls.POST.mock.calls[0] as unknown as [string, { body: Record<string, unknown> }]
    expect(path).toBe('/api/v1/search-profiles')
    expect(init.body).toMatchObject({
      name: 'My search',
      jobCategories: ['BACKEND'],
      places: ['INDIA', 'REMOTE_INDIA'],
      experienceBand: 'JUNIOR',
      includeInternships: true,
    })
  })

  it('updates an existing search instead of creating another', async () => {
    const user = userEvent.setup()
    const saved = {
      id: 'p9',
      name: 'Mine',
      jobCategories: ['BACKEND'],
      targetRoles: [],
      excludedTitleWords: [],
      requiredSkills: [],
      excludedSkills: [],
      places: ['INDIA'],
      workModes: ['REMOTE'],
      experienceBand: 'MID',
      experienceMinYears: 3,
      experienceMaxYears: 6,
      includeInternships: false,
      minCtcLpa: 0,
      maxCtcLpa: null,
      unknownSalaryRule: 'REVIEW',
      companyTypes: [],
      tier1CompanyIds: [],
      tier2CompanyIds: [],
      tier3CompanyIds: [],
      blockedCompanyIds: [],
      freshnessDays: 7,
      minMatchScore: 60,
      applyMode: 'REVIEW_FIRST',
      autoApplyMinScore: 80,
      weights: { role: 30, mustHave: 40, niceToHave: 15, similarity: 15 },
    }
    const calls = mockApi({
      GET: { '/api/v1/search-profiles': [saved], '/api/v1/resumes': resumes, '/api/v1/search-options': options },
      POST: { '/api/v1/search-profiles/{id}': saved },
    })
    renderWithQuery(<SearchStep onDone={vi.fn()} />)

    // the saved band wins over the resume's
    expect(await screen.findByRole('radio', { name: '3–6 yrs' })).toHaveAttribute('data-state', 'on')
    await user.click(screen.getByRole('button', { name: /save and continue/i }))

    await waitFor(() => expect(calls.POST).toHaveBeenCalledTimes(1))
    expect(calls.POST.mock.calls[0]![0]).toBe('/api/v1/search-profiles/{id}')
  })

  it('picking a city turns off anywhere in India, and turning it back on clears the cities', async () => {
    const user = userEvent.setup()
    mockApi({
      GET: { '/api/v1/search-profiles': [], '/api/v1/resumes': resumes, '/api/v1/search-options': options },
    })
    renderWithQuery(<SearchStep onDone={vi.fn()} />)

    const india = await screen.findByRole('checkbox', { name: 'Anywhere in India' })
    await user.click(screen.getByRole('checkbox', { name: 'Only these Indian cities' }))
    expect(india).not.toBeChecked()

    await user.type(screen.getByRole('textbox', { name: 'Indian cities' }), 'pun{Enter}')
    expect(screen.getByRole('button', { name: 'Remove Pune' })).toBeInTheDocument()

    await user.click(india)
    expect(india).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Only these Indian cities' })).not.toBeChecked()
    expect(screen.queryByRole('button', { name: 'Remove Pune' })).not.toBeInTheDocument()

    // India isn't offered as a country abroad
    await user.click(screen.getByRole('checkbox', { name: 'Outside India' }))
    expect(screen.getByRole('button', { name: /Singapore/ })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /^India$/ })).not.toBeInTheDocument()
  })
})
