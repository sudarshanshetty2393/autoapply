import { useQuery } from '@tanstack/react-query'
import { FileText, SlidersHorizontal } from 'lucide-react'

import { onboardingQuery } from './queries'

/** What still stops matching for this user (no confirmed resume, or no search), or null when nothing does. */
export function useSetupGap() {
  const setup = useQuery(onboardingQuery)
  const s = setup.data
  if (!s) return null
  if (!s.resume)
    return {
      icon: FileText,
      title: 'Add your resume to start',
      description: 'Matching needs a resume with its skills confirmed. It takes about two minutes.',
      action: 'Add your resume',
    }
  if (!s.searchProfile)
    return {
      icon: SlidersHorizontal,
      title: 'Tell us what to look for',
      description:
        'Pick the job categories, titles and places you want, and matching starts on the jobs already collected.',
      action: 'Set up your search',
    }
  return null
}
