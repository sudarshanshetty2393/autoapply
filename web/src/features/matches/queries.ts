import { keepPreviousData, queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'

import { api, errorMessage, type Schemas, unwrap } from '@/api/client'
import { toast } from '@/ui/toaster'

export type Match = Schemas['matching.MatchResponse']
export type MatchDetail = Schemas['matching.MatchDetailResponse']

export interface MatchListParams {
  status?: string
  profileId?: string
  sort?: 'new'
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

/** Opens a locked match: spends one of the plan's match views, once, and has the AI read it next. */
export function useOpenMatch() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.POST('/api/v1/jobs/matched/{id}/open', { params: { path: { id } } })),
    onSuccess: (m) => {
      qc.setQueryData(['matches', 'one', m.id], m)
      void qc.invalidateQueries({ queryKey: ['matches'] })
      void qc.invalidateQueries({ queryKey: ['tailored', m.id] })
      void qc.invalidateQueries({ queryKey: ['dashboard'] })
      void qc.invalidateQueries({ queryKey: ['discover'] })
      void qc.invalidateQueries({ queryKey: ['plan'] })
    },
    onError: (err) => toast.error(errorMessage(err)),
  })
}

/** After a decision every list that shows matches is out of date. */
function useRefresh() {
  const qc = useQueryClient()
  return () => {
    void qc.invalidateQueries({ queryKey: ['matches'] })
    void qc.invalidateQueries({ queryKey: ['dashboard'] })
    void qc.invalidateQueries({ queryKey: ['manual'] })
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
    mutationKey: ['tailor', id],
    mutationFn: () => unwrap(api.POST('/api/v1/jobs/matched/{id}/tailor', { params: { path: { id } } })),
    onSuccess: (t) => {
      qc.setQueryData(['tailored', id, ''], t)
      void qc.invalidateQueries({ queryKey: ['tailored', id] })
      void qc.invalidateQueries({ queryKey: ['plan'] })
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
    mutationFn: (body: { template: 'CLASSIC' | 'MODERN'; createdAt?: string }) =>
      unwrap(api.POST('/api/v1/jobs/matched/{id}/tailor/approve', { params: { path: { id } }, body })),
    onSettled: () => {
      refresh()
      refreshTailored()
    },
  })
}

export type TailoredDoc = Tailored['doc']

/** The page and the job's skills for a tailored resume being edited, a moment after the last change. */
export function useTailorPreview(id: string, doc: TailoredDoc | undefined, template: 'CLASSIC' | 'MODERN') {
  const body = useDebounced(doc ? JSON.stringify({ doc, template }) : '', 400)
  return useQuery({
    queryKey: ['tailor-preview', id, body],
    queryFn: ({ signal }) =>
      unwrap(
        api.POST('/api/v1/jobs/matched/{id}/tailor/preview', {
          params: { path: { id } },
          body: JSON.parse(body),
          signal,
        }),
      ),
    enabled: body !== '',
    placeholderData: keepPreviousData,
    staleTime: Infinity,
  })
}

/** Stores the user's edits to a tailored resume (their own words; not fact-checked). */
export function useEditTailored(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { createdAt: string; doc: TailoredDoc; template: 'CLASSIC' | 'MODERN' }) =>
      unwrap(api.POST('/api/v1/jobs/matched/{id}/tailor/edit', { params: { path: { id } }, body })),
    onSuccess: (t) => qc.setQueryData(['tailored', id, ''], t),
  })
}

function useDebounced<T>(value: T, ms: number) {
  const [v, setV] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms)
    return () => clearTimeout(t)
  }, [value, ms])
  return v
}
