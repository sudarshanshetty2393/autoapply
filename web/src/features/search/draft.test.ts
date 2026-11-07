import { describe, expect, it } from 'vitest'

import { blockedTitles, toDraft, toRequest, validateDraft } from './draft'
import { CATEGORY_GROUPS, categoryLabel, JOB_CATEGORIES, titleSuggestions } from './options'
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
  it('puts the chosen categories first, one title from each in turn, then every other title', () => {
    const list = titleSuggestions(['BACKEND', 'FINANCE'])
    expect(list.slice(0, 4)).toEqual(['Software Engineer', 'Accountant', 'Backend Engineer', 'Financial Analyst'])
    expect(list).toContain('Civil Engineer')
    expect(list.indexOf('Civil Engineer')).toBeGreaterThan(list.indexOf('Auditor'))
    expect(new Set(list).size).toBe(list.length)
  })

  it('suggests every title when no category is chosen', () => {
    const all = JOB_CATEGORIES.flatMap((c) => c.titles)
    expect(titleSuggestions([])).toHaveLength(new Set(all).size)
  })
})

describe('JOB_CATEGORIES', () => {
  it('has 43 categories in 7 groups, each with titles and a unique value', () => {
    expect(JOB_CATEGORIES).toHaveLength(43)
    expect(new Set(JOB_CATEGORIES.map((c) => c.value)).size).toBe(43)
    expect(CATEGORY_GROUPS).toHaveLength(7)
    for (const c of JOB_CATEGORIES) {
      expect(CATEGORY_GROUPS).toContain(c.group)
      expect(c.titles.length).toBeGreaterThanOrEqual(4)
    }
    expect(categoryLabel('FIELD_SERVICE')).toBe('Field service & technicians')
    expect(categoryLabel('SOME_NEW_ONE')).toBe('some new one')
  })
})

describe('blockedTitles', () => {
  it('finds titles a skip word blocks, as whole words in any case', () => {
    expect(blockedTitles(['Product Manager', 'QA Engineer', 'Software Engineer'], ['manager', 'QA'])).toEqual([
      { title: 'Product Manager', word: 'manager' },
      { title: 'QA Engineer', word: 'QA' },
    ])
    // a skip word inside a longer word doesn't block (Lead/Leader, Senior/Seniority)
    expect(blockedTitles(['Team Leader', 'Seniority Analyst'], ['Lead', 'Senior'])).toEqual([])
    expect(blockedTitles(['Accountant'], [])).toEqual([])
  })
})
