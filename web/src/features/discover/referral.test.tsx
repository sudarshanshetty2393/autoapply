import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it } from 'vitest'

import { type JobDetail, jobDetailQuery } from './queries'
import { JobReferral } from './write-panel'

const job = {
  id: 'j1',
  company: 'Acme',
  open: true,
  resumeName: 'Backend',
  draftsLeft: 5,
  people: [{ label: 'Recruiters', why: 'They own the opening', url: 'https://www.linkedin.com/search' }],
} as unknown as JobDetail

const show = (data: JobDetail) => {
  const client = new QueryClient({ defaultOptions: { queries: { staleTime: Infinity } } })
  client.setQueryData(jobDetailQuery('j1').queryKey, data)
  render(
    <QueryClientProvider client={client}>
      <JobReferral jobId="j1" />
    </QueryClientProvider>,
  )
}
afterEach(cleanup)

it('shows who to ask, and the message form when asked for', () => {
  show(job)
  expect(screen.getByRole('link', { name: /Recruiters/ }).getAttribute('href')).toContain('linkedin.com')
  expect(screen.queryByLabelText(/Who is it to/)).toBeNull()
  fireEvent.click(screen.getByRole('button', { name: 'Write my message' }))
  expect(screen.getByLabelText(/Who is it to/)).toBeTruthy()
})

it('has nothing to offer for a closed job', () => {
  show({ ...job, open: false })
  expect(screen.queryByText('Ask for a referral')).toBeNull()
})
