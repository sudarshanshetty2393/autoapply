import { createFileRoute, redirect } from '@tanstack/react-router'

import { queryClient } from '@/app/query-client'
import { LandingPage } from '@/features/auth/landing'
import { meQuery } from '@/features/auth/queries'
import { safeNext } from '@/features/auth/sign-in'

export const Route = createFileRoute('/login')({
  validateSearch: (s: Record<string, unknown>): { next?: string; error?: string } => ({
    next: typeof s.next === 'string' ? s.next : undefined,
    error: typeof s.error === 'string' ? s.error : undefined,
  }),
  // already signed in: go straight to the app
  beforeLoad: async ({ search }) => {
    const me = await queryClient.ensureQueryData(meQuery).catch(() => null)
    if (me) throw redirect({ to: safeNext(search.next) })
  },
  component: Login,
})

function Login() {
  const { next, error } = Route.useSearch()
  return <LandingPage next={next} error={error} />
}
