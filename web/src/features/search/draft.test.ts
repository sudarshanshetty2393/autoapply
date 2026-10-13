import { describe, expect, it } from 'vitest'

import { toDraft, toRequest, validateDraft } from './draft'
import { titleSuggestions } from './options'
import type { SearchProfile } from './queries'

const profile: SearchProfile = {
  id: 'p1',
  name: 'My search',
  isEnabled: true,
  jobCategories: ['BACKEND'],
  targetRoles: ['Backend Engineer'],
  excludedTitleWords: ['Senior'],
  requiredSkills: [],
  excludedSkills: [],
  locations: ['Bengaluru'],
  workModes: ['HYBRID'],
  experienceMinYears: 0,
  experienceMaxYears: 3,
  minCtcLpa: 18,
  maxCtcLpa: null,
  unknownSalaryRule: 'REVIEW',
  companyTypes: [],
  tier1CompanyIds: ['c1'],
  tier2CompanyIds: [],
  tier3CompanyIds: [],
  blockedCompanyIds: ['c9'],
  freshnessDays: 7,
  minMatchScore: 60,
  applyMode: 'REVIEW_FIRST',
  autoApplyMinScore: 80,
  weights: { role: 30, mustHave: 40, niceToHave: 15, similarity: 15 },
  createdAt: '',
  updatedAt: '',
}

describe('search draft', () => {
  it('is valid straight from a saved profile', () => {
    expect(validateDraft(toDraft(profile))).toEqual({})
  })

  it('sends 0 to clear the maximum salary', () => {
    expect(toRequest(toDraft(profile)).maxCtcLpa).toBe(0)
    expect(toRequest({ ...toDraft(profile), maxCtc: '40' }).maxCtcLpa).toBe(40)
  })

  it('maps tiers and blocked companies to their id lists', () => {
    const r = toRequest(toDraft(profile))
    expect(r.tier1CompanyIds).toEqual(['c1'])
    expect(r.blockedCompanyIds).toEqual(['c9'])
  })

  it('catches the mistakes the server would reject', () => {
    const d = toDraft(profile)
    expect(validateDraft({ ...d, targetRoles: [] }).targetRoles).toBeDefined()
    expect(validateDraft({ ...d, jobCategories: [] }).jobCategories).toBeDefined()
    expect(validateDraft({ ...d, expMin: '5', expMax: '2' }).expMin).toBeDefined()
    expect(validateDraft({ ...d, maxCtc: '10' }).maxCtc).toBe('The maximum is below the minimum')
    expect(validateDraft({ ...d, weights: { ...d.weights, role: 31 } }).weights).toBeDefined()
  })
})

describe('titleSuggestions', () => {
  it('takes titles from each chosen category in turn', () => {
    expect(titleSuggestions(['BACKEND', 'FINANCE']).slice(0, 4)).toEqual([
      'Software Engineer',
      'Accountant',
      'Backend Engineer',
      'Financial Analyst',
    ])
    expect(titleSuggestions([])).toEqual([])
  })
})
