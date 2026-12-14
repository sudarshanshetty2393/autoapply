import { describe, expect, it } from 'vitest'

import { blockedTitles, newDraft, toDraft, toRequest, toStepRequest, validateDraft, withBand, withYears } from './draft'
import { bandForYears, CATEGORY_GROUPS, categoryLabel, JOB_CATEGORIES, titleSuggestions } from './options'
import { cityKeys, countryCodes, withCities, withCountries, withIndia, withRemote } from './places'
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
  places: ['CITY:bengaluru', 'REMOTE_INDIA', 'COUNTRY:SG'],
  workModes: ['HYBRID'],
  experienceBand: 'JUNIOR',
  experienceMinYears: 1,
  experienceMaxYears: 3,
  includeInternships: true,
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
    // extra titles are optional now: the categories cover their usual titles
    expect(validateDraft({ ...d, targetRoles: [] })).toEqual({})
    expect(validateDraft({ ...d, jobCategories: [] }).jobCategories).toBeDefined()
    expect(validateDraft({ ...d, expMin: '5', expMax: '2' }).expMin).toBeDefined()
    // the server allows at most 40 years, and whole years only
    expect(validateDraft({ ...d, expMin: '0', expMax: '41' }).expMin).toBeDefined()
    expect(validateDraft({ ...d, expMin: '0', expMax: '40' }).expMin).toBeUndefined()
    expect(validateDraft({ ...d, expMin: '1.5', expMax: '3' }).expMin).toBeDefined()
    expect(validateDraft({ ...d, maxCtc: '10' }).maxCtc).toBe('The maximum is below the minimum')
    expect(validateDraft({ ...d, weights: { ...d.weights, role: 31 } }).weights).toBeDefined()
  })
})

describe('places and experience in the request', () => {
  it('round-trips places, the band and internships', () => {
    const r = toRequest(toDraft(profile))
    expect(r.places).toEqual(['CITY:bengaluru', 'REMOTE_INDIA', 'COUNTRY:SG'])
    expect(r.experienceBand).toBe('JUNIOR')
    // a band sets the years on the server, so they aren't sent (they would clear the band)
    expect(r).not.toHaveProperty('experienceMinYears')
    expect(r.includeInternships).toBe(true)
    expect(toDraft({ ...profile, ...r, experienceBand: r.experienceBand ?? null } as typeof profile)).toEqual(
      toDraft(profile),
    )
  })

  it('sends a range typed by hand with an empty band', () => {
    const r = toRequest(withYears(toDraft(profile), '2', '5'))
    expect(r.experienceBand).toBe('')
    expect(r.experienceMinYears).toBe(2)
    expect(r.experienceMaxYears).toBe(5)
  })

  it('a band fills in its years, typing years leaves the band', () => {
    const d = withBand(toDraft(profile), 'SENIOR')
    expect([d.band, d.expMin, d.expMax]).toEqual(['SENIOR', '6', '40'])
    const custom = withYears(d, '4', '40')
    expect(custom.band).toBe('')
    expect(withBand(custom, 'FRESHER')).toMatchObject({ band: 'FRESHER', expMin: '0', expMax: '1' })
  })

  it('reads the band from resume years', () => {
    expect([0, 0.5, 1, 2.5, 3, 5.9, 6, 12].map(bandForYears)).toEqual([
      'FRESHER',
      'FRESHER',
      'JUNIOR',
      'JUNIOR',
      'MID',
      'MID',
      'SENIOR',
      'SENIOR',
    ])
  })

  it('starts a new search anywhere in India plus remote, and onboarding sends only what it asks', () => {
    const d = newDraft('MID')
    expect(d.places).toEqual(['INDIA', 'REMOTE_INDIA'])
    expect(d.band).toBe('MID')
    const r = toStepRequest({ ...d, jobCategories: ['BACKEND'] })
    expect(r).toMatchObject({ places: ['INDIA', 'REMOTE_INDIA'], experienceBand: 'MID', jobCategories: ['BACKEND'] })
    expect(r).not.toHaveProperty('weights')
  })
})

describe('places', () => {
  it('keeps anywhere in India and a city list from both being on', () => {
    const withCity = withCities(['INDIA', 'REMOTE_INDIA'], ['pune', 'bengaluru'])
    expect(withCity).toEqual(['REMOTE_INDIA', 'CITY:pune', 'CITY:bengaluru'])
    expect(cityKeys(withCity)).toEqual(['pune', 'bengaluru'])
    expect(withIndia(withCity, true)).toEqual(['INDIA', 'REMOTE_INDIA'])
    // emptying the city list doesn't turn anywhere in India back on by itself
    expect(withCities(withCity, [])).toEqual(['REMOTE_INDIA'])
  })

  it('adds and removes remote and countries without touching the rest', () => {
    const p = withCountries(withRemote(['INDIA'], false), ['SG', 'AE'])
    expect(p).toEqual(['INDIA', 'COUNTRY:SG', 'COUNTRY:AE'])
    expect(countryCodes(p)).toEqual(['SG', 'AE'])
    expect(withRemote(p, true)).toContain('REMOTE_INDIA')
    expect(withCountries(p, [])).toEqual(['INDIA'])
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
