import createClient from 'openapi-fetch'

import type { components, paths } from './schema'

export type Schemas = components['schemas']

/** An error answer from the API: {code, message, errorCode}. */
export class ApiError extends Error {
  readonly status: number
  readonly code: string

  constructor(status: number, message: string, code: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }

  get isUnauthorized() {
    return this.status === 401
  }
}

// Same origin: in development Vite forwards /api to the backend; in production the app and API
// share a site, so the session cookie is sent with every request.
export const api = createClient<paths>({ baseUrl: '', credentials: 'include' })

type Result<T> = { data?: T; error?: unknown; response: Response }

/** unwrap turns an openapi-fetch result into its data, or throws an ApiError. */
export async function unwrap<T>(call: Promise<Result<T>>): Promise<T> {
  let result: Result<T>
  try {
    result = await call
  } catch {
    throw new ApiError(0, "Can't reach the server. Check your connection and that the backend is running.", 'NETWORK')
  }

  const { data, error, response } = result
  if (response.ok) return data as T

  const body = (typeof error === 'object' && error ? error : {}) as { message?: string; errorCode?: string }
  if (!body.message && response.status >= 502 && response.status <= 504) {
    // a proxy answered because the API didn't
    throw new ApiError(response.status, "The server isn't answering right now. Try again in a moment.", 'UNAVAILABLE')
  }
  throw new ApiError(
    response.status,
    body.message || response.statusText || 'Request failed',
    body.errorCode || 'UNKNOWN',
  )
}

/** Message for any thrown value, for toasts and error states. */
export function errorMessage(err: unknown): string {
  if (err instanceof ApiError) return err.message
  if (err instanceof Error) return err.message
  return 'Something went wrong'
}
