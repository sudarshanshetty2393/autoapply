import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { BuyButton } from './buy-button'
import { type Offer, type Offers, offersQuery } from './queries'
import { mobileOf, offerText, statusText, whatText } from './text'

const offer = (o: Partial<Offer>): Offer => ({
  product: 'PRO_PLUS',
  kind: 'UPGRADE',
  amountInr: 134,
  days: 10,
  endsAt: '2027-01-08T10:00:00+05:30',
  refused: '',
  ...o,
})

function show(o: Partial<Offers>) {
  const client = new QueryClient({ defaultOptions: { queries: { staleTime: Infinity, retry: false } } })
  client.setQueryData(offersQuery.queryKey, {
    enabled: true,
    test: false,
    offers: [offer({})],
    packTailoring: 10,
    packReferrals: 5,
    ...o,
  })
  render(
    <QueryClientProvider client={client}>
      <BuyButton product="PRO_PLUS" />
    </QueryClientProvider>,
  )
}
afterEach(cleanup)

describe('buying', () => {
  it('says so while nothing is sold', () => {
    show({ enabled: false })
    expect(screen.getByRole('button', { name: 'Pro+ is not on sale yet' })).toBeDisabled()
  })

  it('shows the price, what it does and that it is final before paying', async () => {
    show({})
    fireEvent.click(screen.getByRole('button', { name: 'Move to Pro+ for ₹134' }))
    const dialog = await screen.findByRole('dialog', { name: 'Upgrade to Pro+' })
    expect(dialog).toHaveTextContent('only the difference for the 10 days left')
    expect(dialog).toHaveTextContent('Purchases are final, no refunds.')
    expect(dialog).not.toHaveTextContent('Test mode')
    fireEvent.change(screen.getByLabelText('Mobile number'), { target: { value: '12345' } })
    fireEvent.click(screen.getByRole('button', { name: 'Pay ₹134' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Enter a 10-digit Indian mobile number')
  })

  it('says why something cannot be bought', () => {
    show({ offers: [offer({ refused: 'You have Pro+ until 8 January 2027.' })] })
    expect(screen.queryByRole('button')).toBeNull()
    expect(screen.getByText('You have Pro+ until 8 January 2027.')).toBeVisible()
  })
})

it('reads phone numbers as people write them', () => {
  expect(['98765 43210', '+91-9876543210', '09876543210', '9198765432'].map(mobileOf)).toEqual([
    '9876543210',
    '9876543210',
    '9876543210',
    '9198765432',
  ])
  expect(['1234567890', '98765', ''].map(mobileOf)).toEqual(['', '', ''])
})

it('names purchases', () => {
  expect(whatText({ product: 'PRO', kind: 'RENEW' })).toBe('Pro, 30 more days')
  expect(offerText(offer({ kind: 'CREDITS', product: 'PACK' }), { tailoring: 10, referrals: 5 })).toContain(
    '10 tailored resumes and 5 referral requests',
  )
  expect(statusText({ status: 'PAID', stuck: true } as never).label).toBe('We’re looking into it')
})
