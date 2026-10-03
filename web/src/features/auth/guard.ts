import type { QueryClient } from '@tanstack/react-query'
import { redirect } from '@tanstack/react-router'

import { ApiError } from '@/api/client'

import { meQuery } from './queries'

/** Loads the signed-in user, or sends the browser to /login and back here afterwards. */
export async function requireMe(queryClient: QueryClient, href: string) {
  try {
    return await queryClient.ensureQueryData(meQuery)
  } catch (err) {
    if (err instanceof ApiError && err.isUnauthorized) throw redirect({ to: '/login', search: { next: href } })
    throw err
  }
}
