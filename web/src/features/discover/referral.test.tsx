import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'

import { type MyPlan, planQuery } from '@/features/plan/queries'

import { type JobDetail, jobDetailQuery, type Referral } from './queries'
import { JobReferral } from './referral-card'
import { noteFor } from './referral-text'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children }: { children: React.ReactNode }) => <a href="/plans">{children}</a>,
}))

const job = {
  id: 'j1',
  company: 'Acme',
  open: true,
  resumeName: 'Backend',
  referral: null,
  people: [{ label: 'Recruiters', why: 'They own the opening', url: 'https://www.linkedin.com/search' }],
} as unknown as JobDetail

const person = (firstName: string, status = 'NOT_ASKED') => ({
  id: firstName.toLowerCase(),
  url: `https://www.linkedin.com/in/${firstName.toLowerCase()}`,
  name: `${firstName} Rao`,
  firstName,
  role: 'Engineer',
  why: 'Works there',
  status,
  statusAt: status === 'NOT_ASKED' ? null : '2026-12-29T10:00:00Z',
})
const found = {
  people: [person('Asha'), person('Dev', 'ASKED')],
  message: 'I build things.',
  note: 'Short.',
  enough: true,
  rewritesLeft: 3,
} as Referral

const show = (data: JobDetail, left = 8, limit = 11) => {
  const client = new QueryClient({ defaultOptions: { queries: { staleTime: Infinity, retry: false } } })
  client.setQueryData(jobDetailQuery('j1').queryKey, data)
  client.setQueryData(planQuery.queryKey, {
    plan: limit ? 'PRO' : 'FREE',
    endsAt: null,
    refillsAt: '2027-01-28T00:00:00Z',
    features: [
      {
        feature: 'REFERRALS',
        limit,
        used: limit - left,
        left,
        limits: [0, 11, 25],
        nextPlan: 'PRO_PLUS',
        nextLimit: 25,
      },
    ],
  } as unknown as MyPlan)
  render(
    <QueryClientProvider client={client}>
      <JobReferral jobId="j1" />
    </QueryClientProvider>,
  )
}
afterEach(cleanup)

it('says what finding people costs and what is left', () => {
  show(job)
  expect(screen.getByRole<HTMLButtonElement>('button', { name: 'Find people · uses 1' }).disabled).toBe(false)
  expect(screen.getByText('8 of 11 left')).toBeTruthy()
  expect(screen.getByText(/refills on 28 Jan 2027/)).toBeTruthy()
  expect(screen.getByRole('link', { name: /Recruiters/ }).getAttribute('href')).toContain('linkedin.com')
})

it('stops when none are left and names the plan with more', () => {
  show(job, 0)
  expect(screen.getByRole<HTMLButtonElement>('button', { name: /Find people/ }).disabled).toBe(true)
  expect(screen.getByText(/gives 25 a month/)).toBeTruthy()
})

it('is locked on Free, but people already found stay', () => {
  show(job, 0, 0)
  expect(screen.queryByRole('button', { name: /Find people/ })).toBeNull()
  cleanup()
  show({ ...job, referral: found }, 0, 0)
  expect(screen.getByText('Asha Rao')).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'Write both again' })).toBeNull()
})

it('copies the text for a person as their profile opens', () => {
  const copied: string[] = []
  document.execCommand = () => {
    copied.push((document.activeElement as HTMLTextAreaElement).value)
    return true
  }
  show({ ...job, referral: found })
  expect(screen.queryByRole('button', { name: /Find people/ })).toBeNull()
  const link = screen.getByRole('link', { name: 'Copy the message and open Asha Rao’s profile' })
  expect(link.getAttribute('href')).toBe('https://www.linkedin.com/in/asha')
  fireEvent.click(link)
  fireEvent.click(screen.getByRole('link', { name: 'Copy the short note and open Asha Rao’s profile' }))
  expect(copied).toEqual(['Hi Asha,\n\nI build things.', 'Hi Asha, Short.'])
  expect(screen.getByRole('button', { name: /I asked Asha/ })).toBeTruthy()
  expect(screen.getByRole('button', { name: 'They replied' })).toBeTruthy()
})

it('says so when too few people were found, and that it was free', () => {
  show({ ...job, referral: { ...found, people: [], enough: false } })
  expect(screen.getByText(/No credit was used/)).toBeTruthy()
  expect(screen.getByRole('button', { name: /Look again/ })).toBeTruthy()
})

it('leaves the greeting out of a note it would make too long', () => {
  expect(noteFor('Asha', 'x'.repeat(192))).toBe('x'.repeat(192))
  expect(noteFor('Asha', 'x'.repeat(191))).toHaveLength(200)
})

it('has nothing to offer for a closed job', () => {
  show({ ...job, open: false })
  expect(screen.queryByText('Ask for a referral')).toBeNull()
})
