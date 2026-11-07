import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type Profile = Schemas['profile.ProfileResponse']
export type ProfileRequest = Schemas['profile.ProfileRequest']

export const profileQuery = queryOptions({
  queryKey: ['profile'],
  queryFn: () => unwrap(api.GET('/api/v1/profile')),
})

/** Saves the given sections. A section replaces what is stored, so send it complete (merge first). */
export function useSaveProfile() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: ProfileRequest) => unwrap(api.POST('/api/v1/profile', { body })),
    onSuccess: (data) => {
      qc.setQueryData(profileQuery.queryKey, data)
      void qc.invalidateQueries({ queryKey: ['onboarding'] })
    },
  })
}

/** A profile with nothing filled in: the starting point when merging a partial edit into a section. */
export const EMPTY_PROFILE: Omit<Profile, 'updatedAt'> = {
  personal: { fullName: null, email: null, phone: null, dateOfBirth: null, gender: null },
  location: { currentCity: null, address: null, willingToRelocate: null, preferredCities: [] },
  links: { linkedin: null, github: null, portfolio: null, leetcode: null, otherProfiles: [] },
  workAuthorization: { citizenship: null, workPermitStatus: null, needsSponsorship: null },
  employment: { currentCompany: null, currentTitle: null, totalExperience: null, relevantExperience: null },
  compensation: {
    currentCtcLpa: null,
    expectedCtcLpa: null,
    noticePeriodDays: null,
    canJoinImmediately: null,
    lastWorkingDay: null,
  },
  education: {
    degree: null,
    branch: null,
    college: null,
    university: null,
    graduationYear: null,
    cgpa: null,
    tenthScore: null,
    twelfthScore: null,
  },
  diversity: { ethnicity: null, disabilityStatus: null, veteranStatus: null },
}
