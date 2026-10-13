import { describe, expect, it } from 'vitest'

import { EMPTY_PROFILE } from './queries'
import { filled, fromValues, SECTIONS, toValues, validate } from './sections'

const section = (key: string) => SECTIONS.find((s) => s.key === key)!

describe('profile sections', () => {
  it('cover every profile section exactly once', () => {
    expect(SECTIONS.map((s) => s.key).sort()).toEqual(Object.keys(EMPTY_PROFILE).sort())
  })

  it('cover every field of each section', () => {
    for (const s of SECTIONS) {
      expect(s.fields.map((f) => f.key).sort(), s.key).toEqual(Object.keys(EMPTY_PROFILE[s.key]).sort())
    }
  })

  it('round-trip an empty section to nulls', () => {
    for (const s of SECTIONS) {
      expect(fromValues(s, toValues(s, EMPTY_PROFILE[s.key])), s.key).toEqual(EMPTY_PROFILE[s.key])
    }
  })

  it('round-trip phone, booleans, numbers and experience', () => {
    const personal = {
      ...EMPTY_PROFILE.personal,
      fullName: 'Asha Rao',
      phone: { countryCode: '+1', number: '5551234567' },
    }
    expect(fromValues(section('personal'), toValues(section('personal'), personal))).toEqual(personal)

    const employment = { ...EMPTY_PROFILE.employment, totalExperience: { years: 5, months: 3 } }
    expect(fromValues(section('employment'), toValues(section('employment'), employment))).toEqual(employment)

    const comp = { ...EMPTY_PROFILE.compensation, currentCtcLpa: 18.5, canJoinImmediately: false }
    expect(fromValues(section('compensation'), toValues(section('compensation'), comp))).toEqual(comp)
  })

  it('reports bad links, phones and ranges', () => {
    const links = toValues(section('links'), {
      ...EMPTY_PROFILE.links,
      github: 'github.com/x',
      otherProfiles: ['nope'],
    })
    expect(validate(section('links'), links)).toEqual({
      github: 'Enter a full link, starting with https://',
      otherProfiles: "“nope” isn't a full link",
    })

    const v = toValues(section('employment'), EMPTY_PROFILE.employment)
    v['totalExperience.months'] = '14'
    expect(validate(section('employment'), v)).toEqual({ 'totalExperience.months': "Months can't be above 11" })

    const p = toValues(section('personal'), EMPTY_PROFILE.personal)
    p.phone = '12ab'
    expect(validate(section('personal'), p).phone).toBe('Digits only, 6 to 15 of them')
  })

  it('counts filled fields', () => {
    expect(
      filled(section('links'), { ...EMPTY_PROFILE.links, linkedin: 'https://x.io', otherProfiles: ['a'] }),
    ).toEqual({
      n: 2,
      of: 5,
    })
  })
})

describe('voluntary questions', () => {
  const diversity = SECTIONS.find((s) => s.key === 'diversity')!

  it("shows the server's PREFER_NOT_TO_SAY, and older saved text, as a chosen option", () => {
    const v = toValues(diversity, {
      ethnicity: 'PREFER_NOT_TO_SAY',
      disabilityStatus: 'Decline to self identify',
      veteranStatus: 'No',
    })
    expect(v).toEqual({ ethnicity: 'PREFER_NOT_TO_SAY', disabilityStatus: 'PREFER_NOT_TO_SAY', veteranStatus: 'No' })
    for (const f of diversity.fields) {
      expect(f.options?.some((o) => o.value === v[f.key])).toBe(true)
    }
  })
})
