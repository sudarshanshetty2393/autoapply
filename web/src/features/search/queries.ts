import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type SearchProfile = Schemas['searchprofile.SearchProfileResponse']
export type SearchProfileRequest = Schemas['searchprofile.SearchProfileRequest']

export const searchProfilesQuery = queryOptions({
  queryKey: ['search-profiles'],
  queryFn: () => unwrap(api.GET('/api/v1/search-profiles')),
})

function useInvalidate() {
  const qc = useQueryClient()
  return () => {
    void qc.invalidateQueries({ queryKey: ['search-profiles'] })
    void qc.invalidateQueries({ queryKey: ['onboarding'] })
  }
}

/** Creating with only a name gives the server's defaults (from env), which the form then shows. */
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
