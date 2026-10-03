import { queryOptions } from '@tanstack/react-query'

import { api, unwrap } from '@/api/client'

export const onboardingQuery = queryOptions({
  queryKey: ['onboarding'],
  queryFn: () => unwrap(api.GET('/api/v1/onboarding')),
})

const SKIP_KEY = 'aa-onboarding-later'

/** "Finish later" lasts for this browser session, so the wizard doesn't keep interrupting. */
export const onboardingSkipped = () => {
  try {
    return sessionStorage.getItem(SKIP_KEY) === '1'
  } catch {
    return false
  }
}

export const skipOnboarding = () => {
  try {
    sessionStorage.setItem(SKIP_KEY, '1')
  } catch {
    /* ignore */
  }
}
