import { keepPreviousData, queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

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

export type Tailored = Schemas['tailor.TailoredResponse']

/** The match's tailored resume, or null when it has none. */
export const tailoredQuery = (id: string, template?: string) =>
  queryOptions({
    queryKey: ['tailored', id, template ?? ''],
    queryFn: async () => {
      const t = await unwrap(
        api.GET('/api/v1/jobs/matched/{id}/tailored', {
          params: { path: { id }, query: template ? { template } : {} },
        }),
      )
      return t.state ? t : null
    },
    placeholderData: keepPreviousData,
  })

function useTailoredRefresh(id: string) {
  const qc = useQueryClient()
  return () => void qc.invalidateQueries({ queryKey: ['tailored', id] })
}

/** One AI tailoring (metered): the result is stored on the match for review. */
export function useTailor(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => unwrap(api.POST('/api/v1/jobs/matched/{id}/tailor', { params: { path: { id } } })),
    onSuccess: (t) => {
      qc.setQueryData(['tailored', id, ''], t)
      void qc.invalidateQueries({ queryKey: ['tailored', id] })
    },
  })
}

export function useDiscardTailored(id: string) {
  const refresh = useTailoredRefresh(id)
  return useMutation({
    mutationFn: () => unwrap(api.POST('/api/v1/jobs/matched/{id}/tailor/discard', { params: { path: { id } } })),
    onSettled: refresh,
  })
}

/** Approve the match with its tailored resume (printed first, then sent for this job only). */
export function useApproveTailored(id: string) {
  const refresh = useRefresh()
  const refreshTailored = useTailoredRefresh(id)
  return useMutation({
    mutationFn: (template: 'CLASSIC' | 'MODERN') =>
      unwrap(api.POST('/api/v1/jobs/matched/{id}/tailor/approve', { params: { path: { id } }, body: { template } })),
    onSettled: () => {
      refresh()
      refreshTailored()
    },
  })
}
