import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type Match = Schemas['matching.MatchResponse']
export type MatchDetail = Schemas['matching.MatchDetailResponse']

export interface MatchListParams {
  status?: string
  profileId?: string
  minScore?: number
  page?: number
  pageSize?: number
}

export const matchesQuery = (p: MatchListParams) =>
  queryOptions({
    queryKey: ['matches', p],
    queryFn: () => unwrap(api.GET('/api/v1/jobs/matched', { params: { query: p } })),
  })

export const matchQuery = (id: string) =>
  queryOptions({
    queryKey: ['matches', 'one', id],
    queryFn: () => unwrap(api.GET('/api/v1/jobs/matched/{id}', { params: { path: { id } } })),
  })

/** After a decision every list that shows matches is out of date. */
function useRefresh() {
  const qc = useQueryClient()
  return () => {
    void qc.invalidateQueries({ queryKey: ['matches'] })
    void qc.invalidateQueries({ queryKey: ['dashboard'] })
  }
}

export function useApprove() {
  const refresh = useRefresh()
  return useMutation({
    mutationFn: ({ id, resumeId }: { id: string; resumeId?: string }) =>
      unwrap(
        api.POST('/api/v1/jobs/matched/{id}/approve', { params: { path: { id } }, body: resumeId ? { resumeId } : {} }),
      ),
    onSettled: refresh,
  })
}

export function useReject() {
  const refresh = useRefresh()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.POST('/api/v1/jobs/matched/{id}/reject', { params: { path: { id } } })),
    onSettled: refresh,
  })
}

export function useDryRunNow() {
  const refresh = useRefresh()
  return useMutation({
    mutationFn: (matchId: string) =>
      unwrap(api.POST('/api/v1/apply/dry-run/{matchId}', { params: { path: { matchId } } })),
    onSettled: refresh,
  })
}

/** Submits one job for real after a complete dry run (POST /apply/submit/:matchId). */
export function useSubmitNow() {
  const refresh = useRefresh()
  return useMutation({
    mutationFn: (matchId: string) =>
      unwrap(api.POST('/api/v1/apply/submit/{matchId}', { params: { path: { matchId } } })),
    onSettled: refresh,
  })
}

export const jobQuery = (id: string) =>
  queryOptions({
    queryKey: ['jobs', id],
    queryFn: () => unwrap(api.GET('/api/v1/jobs/{id}', { params: { path: { id } } })),
    staleTime: 5 * 60_000,
  })

export const skippedQuery = (p: { stage?: string; page?: number; pageSize?: number }) =>
  queryOptions({
    queryKey: ['matches', 'skipped', p],
    queryFn: () => unwrap(api.GET('/api/v1/jobs/skipped', { params: { query: p } })),
  })
