import type { Schemas } from '@/api/client'

export type StepKey = 'profile' | 'resume' | 'search' | 'alerts' | 'ready'

export interface StepInfo {
  key: StepKey
  title: string
  summary: string
  optional?: boolean
}

export const STEPS: StepInfo[] = [
  { key: 'profile', title: 'About you', summary: 'The basics every application form asks for.' },
  { key: 'resume', title: 'Your resume', summary: 'Upload a PDF and confirm the skills it shows.' },
  { key: 'search', title: 'What to look for', summary: 'Roles, places and salary you want.' },
  { key: 'alerts', title: 'Alerts', summary: 'Hear about new jobs and what needs you.', optional: true },
  { key: 'ready', title: 'Ready', summary: 'Check everything, then head to the dashboard.' },
]

type Status = Schemas['onboarding.StatusResponse']

export const stepDone = (key: StepKey, s: Status | undefined): boolean => {
  if (!s) return false
  switch (key) {
    case 'profile':
      return s.profile
    case 'resume':
      return s.resume
    case 'search':
      return s.searchProfile
    case 'alerts':
      return s.telegram
    case 'ready':
      return false
  }
}

/** The first step still to do. */
export const firstOpenStep = (s: Status | undefined): StepKey =>
  STEPS.find((st) => st.key !== 'alerts' && st.key !== 'ready' && !stepDone(st.key, s))?.key ?? 'alerts'
