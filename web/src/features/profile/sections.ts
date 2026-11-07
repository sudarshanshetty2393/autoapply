import type { Profile } from './queries'

export type SectionKey = Exclude<keyof Profile, 'updatedAt'>

export type FieldKind =
  'text' | 'email' | 'url' | 'number' | 'bool' | 'select' | 'date' | 'chips' | 'phone' | 'experience'

export interface FieldDef {
  key: string
  label: string
  kind: FieldKind
  hint?: string
  placeholder?: string
  options?: { value: string; label: string }[]
  min?: number
  max?: number
  /** spans both columns */
  wide?: boolean
}

export interface SectionDef {
  key: SectionKey
  title: string
  description: string
  fields: FieldDef[]
}

// the server stores "prefer not to say" as PREFER_NOT_TO_SAY and the bot picks the form's decline option for it
const PREFER_NOT = 'PREFER_NOT_TO_SAY'
const DECLINE = [
  { value: PREFER_NOT, label: 'Prefer not to say' },
  { value: 'Yes', label: 'Yes' },
  { value: 'No', label: 'No' },
]
const ETHNICITY = [
  { value: PREFER_NOT, label: 'Prefer not to say' },
  { value: 'Asian', label: 'Asian' },
  { value: 'White', label: 'White' },
  { value: 'Black or African American', label: 'Black or African American' },
  { value: 'Hispanic or Latino', label: 'Hispanic or Latino' },
  { value: 'Native Hawaiian or Other Pacific Islander', label: 'Native Hawaiian or Pacific Islander' },
  { value: 'American Indian or Alaska Native', label: 'American Indian or Alaska Native' },
  { value: 'Two or More Races', label: 'Two or more races' },
]
// an older version of this page saved this text instead
const LEGACY_DECLINE = 'Decline to self identify'

/** Every profile section, in the order the page shows them. Labels match what application forms ask. */
export const SECTIONS: SectionDef[] = [
  {
    key: 'personal',
    title: 'Personal',
    description: 'Name and contact details, as companies will see them.',
    fields: [
      { key: 'fullName', label: 'Full name', kind: 'text', wide: true },
      { key: 'email', label: 'Email for applications', kind: 'email', hint: 'Companies reply here.' },
      { key: 'phone', label: 'Phone', kind: 'phone' },
      { key: 'dateOfBirth', label: 'Date of birth', kind: 'date' },
      {
        key: 'gender',
        label: 'Gender',
        kind: 'select',
        options: [
          { value: 'MALE', label: 'Male' },
          { value: 'FEMALE', label: 'Female' },
          { value: 'NON_BINARY', label: 'Non-binary' },
          { value: 'OTHER', label: 'Other' },
          { value: 'PREFER_NOT_TO_SAY', label: 'Prefer not to say' },
        ],
      },
    ],
  },
  {
    key: 'location',
    title: 'Location',
    description: 'Where you are, and where you would move for the right job.',
    fields: [
      { key: 'currentCity', label: 'Current city', kind: 'text', placeholder: 'Bengaluru' },
      { key: 'willingToRelocate', label: 'Willing to relocate', kind: 'bool' },
      { key: 'preferredCities', label: 'Preferred cities', kind: 'chips', placeholder: 'Add a city', wide: true },
      { key: 'address', label: 'Address', kind: 'text', hint: 'Only for forms that insist on one.', wide: true },
    ],
  },
  {
    key: 'links',
    title: 'Links',
    description: 'Profiles that forms ask for. Full links, starting with https://.',
    fields: [
      { key: 'linkedin', label: 'LinkedIn', kind: 'url', placeholder: 'https://www.linkedin.com/in/…' },
      { key: 'github', label: 'GitHub', kind: 'url', placeholder: 'https://github.com/…' },
      { key: 'portfolio', label: 'Portfolio or website', kind: 'url' },
      { key: 'leetcode', label: 'LeetCode', kind: 'url' },
      { key: 'otherProfiles', label: 'Other links', kind: 'chips', placeholder: 'Paste a link', wide: true },
    ],
  },
  {
    key: 'workAuthorization',
    title: 'Work authorization',
    description: 'Answers to the visa questions almost every form asks.',
    fields: [
      { key: 'citizenship', label: 'Citizenship', kind: 'text', placeholder: 'Indian' },
      { key: 'workPermitStatus', label: 'Work permit', kind: 'text', placeholder: 'Citizen, no permit needed' },
      { key: 'needsSponsorship', label: 'Needs visa sponsorship', kind: 'bool' },
    ],
  },
  {
    key: 'employment',
    title: 'Current job',
    description: 'Used for “current company” and experience questions.',
    fields: [
      { key: 'currentCompany', label: 'Current company', kind: 'text' },
      { key: 'currentTitle', label: 'Current title', kind: 'text' },
      { key: 'totalExperience', label: 'Total experience', kind: 'experience' },
      { key: 'relevantExperience', label: 'Relevant experience', kind: 'experience' },
    ],
  },
  {
    key: 'compensation',
    title: 'Pay and notice',
    description: 'Filled in only where a form asks. In lakhs per year (LPA).',
    fields: [
      { key: 'currentCtcLpa', label: 'Current CTC (LPA)', kind: 'number', min: 0, max: 1000 },
      { key: 'expectedCtcLpa', label: 'Expected CTC (LPA)', kind: 'number', min: 0, max: 1000 },
      { key: 'noticePeriodDays', label: 'Notice period (days)', kind: 'number', min: 0, max: 365 },
      { key: 'canJoinImmediately', label: 'Can join immediately', kind: 'bool' },
      { key: 'lastWorkingDay', label: 'Last working day', kind: 'date', hint: 'If you are serving notice.' },
    ],
  },
  {
    key: 'education',
    title: 'Education',
    description: 'Your highest degree. Scores are kept as you write them (8.4 CGPA, 92%).',
    fields: [
      { key: 'degree', label: 'Degree', kind: 'text', placeholder: 'B.Tech' },
      { key: 'branch', label: 'Branch', kind: 'text', placeholder: 'Computer Science' },
      { key: 'college', label: 'College', kind: 'text', wide: true, placeholder: 'B.M.S. Institute of Technology' },
      {
        key: 'university',
        label: 'University',
        kind: 'text',
        wide: true,
        hint: 'The university your college is affiliated to, if any.',
        placeholder: 'Visvesvaraya Technological University',
      },
      { key: 'graduationYear', label: 'Graduation year', kind: 'number', min: 1960, max: 2040 },
      { key: 'cgpa', label: 'CGPA', kind: 'text' },
      { key: 'tenthScore', label: '10th score', kind: 'text' },
      { key: 'twelfthScore', label: '12th score', kind: 'text' },
    ],
  },
  {
    key: 'diversity',
    title: 'Voluntary questions',
    description: 'US-style forms ask these. Leave them as “prefer not to say” if you like.',
    fields: [
      { key: 'ethnicity', label: 'Ethnicity', kind: 'select', options: ETHNICITY },
      { key: 'disabilityStatus', label: 'Disability', kind: 'select', options: DECLINE },
      { key: 'veteranStatus', label: 'Veteran', kind: 'select', options: DECLINE },
    ],
  },
]

// --- form values: every field is edited as a string (or string[]), then converted back ---

export type Values = Record<string, string | string[]>

type Raw = Record<string, unknown>

export function toValues(section: SectionDef, data: Raw): Values {
  const v: Values = {}
  for (const f of section.fields) {
    const x = data[f.key]
    switch (f.kind) {
      case 'chips':
        v[f.key] = Array.isArray(x) ? (x as string[]) : []
        break
      case 'bool':
        v[f.key] = x === true ? 'yes' : x === false ? 'no' : ''
        break
      case 'phone': {
        const p = x as { countryCode: string; number: string } | null
        v[`${f.key}.code`] = p?.countryCode ?? '+91'
        v[f.key] = p?.number ?? ''
        break
      }
      case 'experience': {
        const e = x as { years: number; months: number } | null
        v[`${f.key}.years`] = e ? String(e.years) : ''
        v[`${f.key}.months`] = e ? String(e.months) : ''
        break
      }
      case 'select':
        v[f.key] = x === LEGACY_DECLINE ? PREFER_NOT : x == null ? '' : String(x)
        break
      default:
        v[f.key] = x == null ? '' : String(x)
    }
  }
  return v
}

const str = (v: Values, k: string) => {
  const x = v[k]
  return typeof x === 'string' ? x.trim() : ''
}

export function fromValues(section: SectionDef, v: Values): Raw {
  const out: Raw = {}
  for (const f of section.fields) {
    const s = str(v, f.key)
    switch (f.kind) {
      case 'chips':
        out[f.key] = v[f.key] ?? []
        break
      case 'bool':
        out[f.key] = s === 'yes' ? true : s === 'no' ? false : null
        break
      case 'number':
        out[f.key] = s === '' ? null : Number(s)
        break
      case 'phone':
        out[f.key] = s ? { countryCode: str(v, `${f.key}.code`) || '+91', number: s } : null
        break
      case 'experience': {
        const y = str(v, `${f.key}.years`)
        const m = str(v, `${f.key}.months`)
        out[f.key] = y || m ? { years: Number(y || 0), months: Number(m || 0) } : null
        break
      }
      default:
        out[f.key] = s || null
    }
  }
  return out
}

/** One message per field that is wrong, keyed like the values. */
export function validate(section: SectionDef, v: Values): Record<string, string> {
  const errors: Record<string, string> = {}
  const range = (k: string, label: string, min: number, max: number, int = false) => {
    const s = str(v, k)
    if (!s) return
    const n = Number(s)
    if (!Number.isFinite(n) || (int && !Number.isInteger(n))) errors[k] = `${label} must be a number`
    else if (n < min) errors[k] = `${label} can't be below ${min}`
    else if (n > max) errors[k] = `${label} can't be above ${max}`
  }

  for (const f of section.fields) {
    const s = str(v, f.key)
    if (f.kind === 'url' && s && !/^https?:\/\/\S+\.\S+/.test(s))
      errors[f.key] = 'Enter a full link, starting with https://'
    if (f.kind === 'email' && s && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(s)) errors[f.key] = 'Enter a valid email'
    if (f.kind === 'phone' && s && !/^\d{6,15}$/.test(s)) errors[f.key] = 'Digits only, 6 to 15 of them'
    if (f.kind === 'number') range(f.key, f.label.replace(/ \(.*\)$/, ''), f.min ?? 0, f.max ?? Infinity)
    if (f.kind === 'experience') {
      range(`${f.key}.years`, 'Years', 0, 50, true)
      range(`${f.key}.months`, 'Months', 0, 11, true)
    }
    if (f.kind === 'chips' && f.key === 'otherProfiles') {
      const bad = (v[f.key] as string[]).find((x) => !/^https?:\/\/\S+\.\S+/.test(x))
      if (bad) errors[f.key] = `“${bad}” isn't a full link`
    }
  }
  return errors
}

/** How many of a section's fields have something in them. */
export function filled(section: SectionDef, data: Raw) {
  const n = section.fields.filter((f) => {
    const x = data[f.key]
    return Array.isArray(x) ? x.length > 0 : x != null && x !== ''
  }).length
  return { n, of: section.fields.length }
}
