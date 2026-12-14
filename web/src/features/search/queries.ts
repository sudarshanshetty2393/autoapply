import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type SearchProfile = Schemas['searchprofile.SearchProfileResponse']
export type SearchProfileRequest = Schemas['searchprofile.SearchProfileRequest']
export type SearchOptions = Schemas['searchprofile.SearchOptionsResponse']
export type SearchDefaults = Schemas['searchprofile.SearchDefaults']

export const searchProfilesQuery = queryOptions({
  queryKey: ['search-profiles'],
  queryFn: () => unwrap(api.GET('/api/v1/search-profiles')),
})

/** Indian cities, countries and experience bands: the same for everyone and fixed while the app runs. */
export const searchOptionsQuery = queryOptions({
  queryKey: ['search-options'],
  queryFn: () => unwrap(api.GET('/api/v1/search-options')),
  staleTime: Infinity,
})

function useInvalidate() {
  const qc = useQueryClient()
  return () => {
    void qc.invalidateQueries({ queryKey: ['search-profiles'] })
    void qc.invalidateQueries({ queryKey: ['onboarding'] })
  }
}

/** Fields left out of the body get the server's defaults (from env). */
export function useCreateSearchProfile() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (body: SearchProfileRequest) => unwrap(api.POST('/api/v1/search-profiles', { body })),
    onSuccess: invalidate,
  })
}

export function useUpdateSearchProfile() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: SearchProfileRequest }) =>
      unwrap(api.POST('/api/v1/search-profiles/{id}', { params: { path: { id } }, body })),
    onSuccess: invalidate,
  })
}

export function useDeleteSearchProfile() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.DELETE('/api/v1/search-profiles/{id}', { params: { path: { id } } })),
    onSuccess: invalidate,
  })
}
