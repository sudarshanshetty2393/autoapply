import { describe, expect, it } from 'vitest'

import { firstOpenStep, stepDone } from './steps'

const status = (p: Partial<{ profile: boolean; resume: boolean; searchProfile: boolean; telegram: boolean }>) => ({
  profile: false,
  resume: false,
  searchProfile: false,
  telegram: false,
  complete: false,
  ...p,
})

describe('onboarding steps', () => {
  it('opens at the first required step still to do', () => {
    expect(firstOpenStep(status({}))).toBe('profile')
    expect(firstOpenStep(status({ profile: true }))).toBe('resume')
    expect(firstOpenStep(status({ profile: true, resume: true }))).toBe('search')
  })

  it('goes to alerts once the required steps are done, even if Telegram was skipped', () => {
    expect(firstOpenStep(status({ profile: true, resume: true, searchProfile: true }))).toBe('alerts')
  })

  it('never marks the final step done', () => {
    expect(stepDone('ready', status({ profile: true, resume: true, searchProfile: true, telegram: true }))).toBe(false)
    expect(stepDone('alerts', status({ telegram: true }))).toBe(true)
  })
})
