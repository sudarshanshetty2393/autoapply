import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type Offers = Schemas['payment.OffersResponse']
export type Offer = Schemas['payment.Offer']
export type Payment = Schemas['payment.PaymentResponse']
export type AdminPayment = Schemas['payment.AdminPaymentResponse']

export const offersQuery = queryOptions({
  queryKey: ['payments', 'offers'],
  queryFn: () => unwrap(api.GET('/api/v1/payments/offers')),
  staleTime: 60_000,
})

export const paymentsQuery = queryOptions({
  queryKey: ['payments', 'mine'],
  queryFn: () => unwrap(api.GET('/api/v1/payments')),
})

export type Coupon = Schemas['payment.CouponResponse']

export const couponsQuery = queryOptions({
  queryKey: ['admin', 'coupons'],
  queryFn: () => unwrap(api.GET('/api/v1/admin/coupons')),
})

/** Makes a coupon, or changes the one with `id` */
export function useSaveCoupon() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, ...body }: Schemas['payment.CouponRequest'] & { id?: string }) =>
      unwrap(
        id
          ? api.POST('/api/v1/admin/coupons/{id}', { params: { path: { id } }, body })
          : api.POST('/api/v1/admin/coupons', { body }),
      ),
    onSettled: () => qc.invalidateQueries({ queryKey: couponsQuery.queryKey }),
  })
}

/** The price of something with a coupon; fails with the reason when it can't be used */
export function useQuote() {
  return useMutation({
    mutationFn: (body: Schemas['payment.QuoteRequest']) => unwrap(api.POST('/api/v1/payments/quote', { body })),
  })
}

export const checkQuery = (id: string) =>
  queryOptions({
    queryKey: ['payments', 'check', id],
    queryFn: () => unwrap(api.POST('/api/v1/payments/{id}/check', { params: { path: { id } } })),
    staleTime: Infinity,
    retry: 1,
  })

export const allPaymentsQuery = queryOptions({
  queryKey: ['admin', 'payments'],
  queryFn: () => unwrap(api.GET('/api/v1/admin/payments')),
})

export function useRefund() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.POST('/api/v1/admin/payments/{id}/refund', { params: { path: { id } } })),
    // it may be the admin's own plan
    onSettled: () => void qc.invalidateQueries(),
  })
}

interface Checkout {
  checkout: (o: { paymentSessionId: string; redirectTarget: '_self' }) => Promise<{ error?: { message?: string } }>
}
declare global {
  interface Window {
    Cashfree?: (o: { mode: string }) => Checkout
  }
}

const SCRIPT = 'https://sdk.cashfree.com/js/v3/cashfree.js'

/** Cashfree's own script, which it doesn't allow to be copied. Loaded only once someone presses Pay. */
function loadCashfree(): Promise<void> {
  if (window.Cashfree) return Promise.resolve()
  return new Promise((done, fail) => {
    const s = document.createElement('script')
    s.src = SCRIPT
    s.onload = () => done()
    s.onerror = () => {
      s.remove()
      fail(new Error("The payment page can't be opened. Check your connection, or turn off your ad blocker here."))
    }
    document.head.append(s)
  })
}

/** Makes the order and goes to Cashfree's page. On success this page is left, so it only ever returns by failing. */
export function usePay() {
  return useMutation({
    mutationFn: async (body: Schemas['payment.StartRequest']) => {
      await loadCashfree()
      const order = await unwrap(api.POST('/api/v1/payments', { body }))
      const result = await window.Cashfree!({ mode: order.mode }).checkout({
        paymentSessionId: order.sessionId,
        redirectTarget: '_self',
      })
      if (result?.error) throw new Error(result.error.message || "The payment page can't be opened. Try again.")
    },
  })
}
