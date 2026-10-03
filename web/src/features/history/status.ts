import type { Application } from './queries'

type Tone = 'neutral' | 'accent' | 'amber' | 'good' | 'bad'

/** Where an application can go after it is sent, in the order it usually happens. */
export const APP_STATUS: Record<Application['status'], { label: string; tone: Tone; hint: string }> = {
  APPLIED: { label: 'Applied', tone: 'accent', hint: 'Sent; no reply yet.' },
  VIEWED: { label: 'Viewed', tone: 'accent', hint: 'The company opened it.' },
  ASSESSMENT: { label: 'Assessment', tone: 'amber', hint: 'A test or take-home was sent.' },
  INTERVIEW: { label: 'Interview', tone: 'amber', hint: 'An interview is set up.' },
  OFFER: { label: 'Offer', tone: 'good', hint: 'You got an offer.' },
  REJECTED: { label: 'Rejected', tone: 'bad', hint: 'The company said no.' },
  NO_RESPONSE: { label: 'No response', tone: 'neutral', hint: 'Nothing heard back.' },
}

export const APP_STATUSES = Object.keys(APP_STATUS) as Application['status'][]

export const SOURCE_LABEL: Record<string, string> = {
  profile: 'Profile',
  skill_years: 'Skill years',
  answer_bank: 'Saved answer',
  ai: 'Written by AI',
  resume: 'Resume',
}

export const ORIGIN_LABEL: Record<string, string> = {
  AUTO: 'Applied by the bot',
  TEST: 'Test run',
  MANUAL: 'Finished by you',
  EXTENSION: 'Through the extension',
}
