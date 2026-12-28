import { cleanup, render, screen, within } from '@testing-library/react'
import { afterEach, expect, it } from 'vitest'

import { CompareSkills, CompareSummary } from './compare-view'
import type { CompareSkill, JobCompare } from './queries'

afterEach(cleanup)

const skill = (s: Partial<CompareSkill>): CompareSkill => ({
  skill: 'Kafka',
  need: 'MUST',
  status: 'SHOWN',
  jobSays: 'You will run Kafka.',
  evidence: [{ text: 'Built Kafka consumers', where: 'Developer, Acme', through: '' }],
  ...s,
})
const compare = (skills: CompareSkill[]) => ({ resumeName: 'Backend', skills }) as unknown as JobCompare

it('puts the job’s words beside the resume’s, must-haves first', () => {
  const skills = [
    skill({}),
    skill({
      skill: 'Java',
      evidence: [{ text: 'Moved to Spring Boot', where: 'Developer, Acme', through: 'Spring Boot' }],
    }),
    skill({ skill: 'Redis', status: 'LISTED', evidence: [] }),
    skill({ skill: 'Helm', need: 'NICE', status: 'MISSING', jobSays: '', evidence: [] }),
  ]
  render(
    <>
      <CompareSummary skills={skills} />
      <CompareSkills compare={compare(skills)} />
    </>,
  )
  expect(screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)).toEqual(['Must have', 'Nice to have'])
  const row = (name: string) => within(screen.getByRole('heading', { level: 3, name }).closest('li')!)
  expect(row('Kafka').getByText('“You will run Kafka.”')).toBeTruthy()
  expect(row('Kafka').getByText('“Built Kafka consumers”')).toBeTruthy()
  expect(row('Java').getByText(/Spring Boot covers Java/)).toBeTruthy()
  expect(row('Redis').getByText(/No line shows where you used it/)).toBeTruthy()
  expect(row('Helm').getByText(/only if you have really used it/)).toBeTruthy()
})

it('says so when the posting names no skills', () => {
  render(<CompareSkills compare={compare([])} />)
  expect(screen.getByText(/names no skills we know/)).toBeTruthy()
})
