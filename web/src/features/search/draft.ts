import { EXPERIENCE_BANDS, MAX_EXPERIENCE_YEARS } from './options'
import { INDIA, REMOTE_INDIA } from './places'
import type { SearchProfile, SearchProfileRequest } from './queries'
import { total, type Weights } from './weights'

/** The editor's state: numbers stay strings while typed. */
export interface Draft {
  name: string
  jobCategories: string[]
  targetRoles: string[]
  excludedTitleWords: string[]
  requiredSkills: string[]
  excludedSkills: string[]
  places: string[]
  workModes: string[]
  /** an experience band, or '' for a range set by hand (expMin to expMax) */
  band: string
  includeInternships: boolean
  expMin: string
  expMax: string
  minCtc: string
  maxCtc: string
  unknownSalaryRule: string
  companyTypes: string[]
  tier1: string[]
  tier2: string[]
  tier3: string[]
  blocked: string[]
  freshnessDays: string
  minMatchScore: number
  applyMode: string
  autoApplyMinScore: number
  weights: Weights
}

export const toDraft = (p: SearchProfile): Draft => ({
  name: p.name,
  jobCategories: p.jobCategories,
  targetRoles: p.targetRoles,
  excludedTitleWords: p.excludedTitleWords,
  requiredSkills: p.requiredSkills,
  excludedSkills: p.excludedSkills,
  places: p.places,
  workModes: p.workModes,
  band: p.experienceBand ?? '',
  includeInternships: p.includeInternships,
  expMin: String(p.experienceMinYears),
  expMax: String(p.experienceMaxYears),
  minCtc: p.minCtcLpa ? String(p.minCtcLpa) : '',
  maxCtc: p.maxCtcLpa ? String(p.maxCtcLpa) : '',
  unknownSalaryRule: p.unknownSalaryRule,
  companyTypes: p.companyTypes,
  tier1: p.tier1CompanyIds,
  tier2: p.tier2CompanyIds,
  tier3: p.tier3CompanyIds,
  blocked: p.blockedCompanyIds,
  freshnessDays: String(p.freshnessDays),
  minMatchScore: p.minMatchScore,
  applyMode: p.applyMode,
  autoApplyMinScore: p.autoApplyMinScore,
  weights: p.weights,
})

/** A search not saved yet, as the server would create it; its categories and places come from the server's defaults. */
export const newDraft = (
  band = 'FRESHER',
  defaults: { jobCategories: string[]; places: string[]; workModes: string[] } = {
    jobCategories: [],
    places: [INDIA, REMOTE_INDIA],
    workModes: ['ONSITE', 'HYBRID', 'REMOTE'],
  },
): Draft =>
  withBand(
    {
      name: 'My search',
      jobCategories: defaults.jobCategories,
      targetRoles: [],
      excludedTitleWords: [],
      requiredSkills: [],
      excludedSkills: [],
      places: defaults.places,
      workModes: defaults.workModes,
      band: '',
      includeInternships: false,
      expMin: '0',
      expMax: '1',
      minCtc: '',
      maxCtc: '',
      unknownSalaryRule: 'REVIEW',
      companyTypes: [],
      tier1: [],
      tier2: [],
      tier3: [],
      blocked: [],
      freshnessDays: '7',
      minMatchScore: 60,
      applyMode: 'REVIEW_FIRST',
      autoApplyMinScore: 80,
      weights: { role: 30, mustHave: 40, niceToHave: 15, similarity: 15 },
    },
    band,
  )

/** Picking a band fills in its years range. */
export function withBand(d: Draft, band: string): Draft {
  const b = EXPERIENCE_BANDS.find((x) => x.value === band)
  return b ? { ...d, band, expMin: String(b.min), expMax: String(b.max) } : d
}

/** Typing a years range by hand leaves the band. */
export const withYears = (d: Draft, expMin: string, expMax: string): Draft => ({ ...d, band: '', expMin, expMax })

const n = (s: string) => (s.trim() === '' ? NaN : Number(s))

export function validateDraft(d: Draft): Partial<Record<keyof Draft, string>> {
  const e: Partial<Record<keyof Draft, string>> = {}
  if (!d.name.trim()) e.name = 'Give this search a name'
  if (!d.jobCategories.length) e.jobCategories = 'Pick at least one category'
  if (!d.workModes.length) e.workModes = 'Pick at least one'
  const lo = n(d.expMin)
  const hi = n(d.expMax)
  if (!(Number.isInteger(lo) && Number.isInteger(hi) && lo >= 0 && hi >= lo && hi <= MAX_EXPERIENCE_YEARS))
    e.expMin = `Use whole years from 0 to ${MAX_EXPERIENCE_YEARS}, the first no larger than the second`
  const minC = d.minCtc ? n(d.minCtc) : 0
  const maxC = d.maxCtc ? n(d.maxCtc) : Infinity
  if (!(minC >= 0 && minC <= 1000)) e.minCtc = 'Enter lakhs per year, 0 to 1000'
  else if (d.maxCtc && !(maxC > 0 && maxC <= 1000)) e.maxCtc = 'Enter lakhs per year, up to 1000'
  else if (maxC < minC) e.maxCtc = 'The maximum is below the minimum'
  if (total(d.weights) !== 100) e.weights = 'The weights must add up to 100'
  return e
}

/** The fields onboarding asks about; a new search keeps the server's defaults for everything else. */
export const toStepRequest = (d: Draft): SearchProfileRequest => ({
  jobCategories: d.jobCategories,
  targetRoles: d.targetRoles,
  excludedTitleWords: d.excludedTitleWords,
  places: d.places,
  workModes: d.workModes,
  // a band sets the years on the server; "" with years keeps a range set by hand
  ...(d.band
    ? { experienceBand: d.band }
    : { experienceBand: '', experienceMinYears: Number(d.expMin), experienceMaxYears: Number(d.expMax) }),
  includeInternships: d.includeInternships,
  minCtcLpa: d.minCtc ? Number(d.minCtc) : 0,
  freshnessDays: Number(d.freshnessDays),
  unknownSalaryRule: d.unknownSalaryRule,
  applyMode: d.applyMode,
})

export const toRequest = (d: Draft): SearchProfileRequest => ({
  ...toStepRequest(d),
  name: d.name.trim(),
  requiredSkills: d.requiredSkills,
  excludedSkills: d.excludedSkills,
  // 0 removes the maximum
  maxCtcLpa: d.maxCtc ? Number(d.maxCtc) : 0,
  companyTypes: d.companyTypes,
  tier1CompanyIds: d.tier1,
  tier2CompanyIds: d.tier2,
  tier3CompanyIds: d.tier3,
  blockedCompanyIds: d.blocked,
  minMatchScore: d.minMatchScore,
  autoApplyMinScore: d.autoApplyMinScore,
  weights: d.weights,
})

const escapeRegExp = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

/**
 * Titles the search can never match because they contain one of its skip words, checked the way the server does
 * (whole word, any case): "Product Manager" with the skip word "Manager".
 */
export function blockedTitles(targetRoles: string[], skipWords: string[]): { title: string; word: string }[] {
  const out: { title: string; word: string }[] = []
  for (const title of targetRoles) {
    const word = skipWords.find(
      (w) => w.trim() && new RegExp(`(^|[^a-z0-9])${escapeRegExp(w.trim())}($|[^a-z0-9])`, 'i').test(title),
    )
    if (word) out.push({ title, word: word.trim() })
  }
  return out
}
