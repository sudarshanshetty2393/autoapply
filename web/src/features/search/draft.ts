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
  locations: string[]
  workModes: string[]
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
  locations: p.locations,
  workModes: p.workModes,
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

const n = (s: string) => (s.trim() === '' ? NaN : Number(s))

export function validateDraft(d: Draft): Partial<Record<keyof Draft, string>> {
  const e: Partial<Record<keyof Draft, string>> = {}
  if (!d.name.trim()) e.name = 'Give this search a name'
  if (!d.jobCategories.length) e.jobCategories = 'Pick at least one category'
  if (!d.targetRoles.length) e.targetRoles = 'Add at least one job title'
  if (!d.workModes.length) e.workModes = 'Pick at least one'
  const lo = n(d.expMin)
  const hi = n(d.expMax)
  if (!(lo >= 0 && hi >= lo && hi <= 50)) e.expMin = 'Use a range like 0 to 3, the first no larger than the second'
  const minC = d.minCtc ? n(d.minCtc) : 0
  const maxC = d.maxCtc ? n(d.maxCtc) : Infinity
  if (!(minC >= 0 && minC <= 1000)) e.minCtc = 'Enter lakhs per year, 0 to 1000'
  else if (d.maxCtc && !(maxC > 0 && maxC <= 1000)) e.maxCtc = 'Enter lakhs per year, up to 1000'
  else if (maxC < minC) e.maxCtc = 'The maximum is below the minimum'
  if (total(d.weights) !== 100) e.weights = 'The weights must add up to 100'
  return e
}

export const toRequest = (d: Draft): SearchProfileRequest => ({
  name: d.name.trim(),
  jobCategories: d.jobCategories,
  targetRoles: d.targetRoles,
  excludedTitleWords: d.excludedTitleWords,
  requiredSkills: d.requiredSkills,
  excludedSkills: d.excludedSkills,
  locations: d.locations,
  workModes: d.workModes,
  experienceMinYears: Number(d.expMin),
  experienceMaxYears: Number(d.expMax),
  minCtcLpa: d.minCtc ? Number(d.minCtc) : 0,
  // 0 removes the maximum
  maxCtcLpa: d.maxCtc ? Number(d.maxCtc) : 0,
  unknownSalaryRule: d.unknownSalaryRule,
  companyTypes: d.companyTypes,
  tier1CompanyIds: d.tier1,
  tier2CompanyIds: d.tier2,
  tier3CompanyIds: d.tier3,
  blockedCompanyIds: d.blocked,
  freshnessDays: Number(d.freshnessDays),
  minMatchScore: d.minMatchScore,
  applyMode: d.applyMode,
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
