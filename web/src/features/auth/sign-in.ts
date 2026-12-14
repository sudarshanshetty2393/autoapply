import { api, unwrap } from '@/api/client'

/** What to tell someone whose Google sign-in came back refused (the `error` search param on /login). */
export const LOGIN_ERRORS: Record<string, string> = {
  not_invited: "This Google account isn't invited yet. Ask the admin to invite this email, then sign in again.",
  disabled: 'This account has been turned off. Contact the admin to turn it back on.',
  cancelled: 'Sign-in was cancelled. Try again when you are ready.',
  expired: 'The sign-in took too long. Start again.',
  unverified: "Google says this email isn't verified. Verify it in your Google account, then try again.",
  other_account: 'This email is linked to a different Google account. Sign in with that one.',
  failed: "Google sign-in didn't work. Try again in a moment.",
}

export const loginErrorText = (error?: string) => (error ? (LOGIN_ERRORS[error] ?? LOGIN_ERRORS.failed) : undefined)

/** Only same-site paths: never `//evil.example` or a full URL. */
export const safeNext = (next?: string) => (next && next.startsWith('/') && !next.startsWith('//') ? next : '/')

/** The Google sign-in link; the backend sends the user back to `next` afterwards. */
export const googleLoginHref = (next?: string) => `/api/v1/auth/login?next=${encodeURIComponent(safeNext(next))}`

export const authConfigQuery = {
  queryKey: ['auth-config'],
  queryFn: () => unwrap(api.GET('/api/v1/auth/config')),
  staleTime: Infinity,
}
