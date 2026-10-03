import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type Application = Schemas['history.ApplicationResponse']
export type ApplicationDetail = Schemas['history.ApplicationDetailResponse']
export type Stats = Schemas['history.StatsResponse']

export interface HistoryFilters {
  company?: string
  status?: string
  resumeId?: string
  from?: string
  to?: string
  dryRun?: 'true' | 'false'
}

export const applicationsQuery = (f: HistoryFilters & { page?: number; pageSize?: number }) =>
  queryOptions({
    queryKey: ['history', 'list', f],
    queryFn: () => unwrap(api.GET('/api/v1/applications', { params: { query: f } })),
  })

export const applicationQuery = (id: string) =>
  queryOptions({
    queryKey: ['history', 'item', id],
    queryFn: () => unwrap(api.GET('/api/v1/applications/{id}', { params: { path: { id } } })),
  })

export const statsQuery = (p: { days?: number; dryRun: 'true' | 'false' }) =>
  queryOptions({
    queryKey: ['history', 'stats', p],
    queryFn: () => unwrap(api.GET('/api/v1/applications/stats', { params: { query: p } })),
  })

/** A plain link: the browser downloads the CSV with the session cookie. */
export function exportUrl(f: HistoryFilters) {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(f)) if (v) q.set(k, v)
  const s = q.toString()
  return `/api/v1/applications/export.csv${s ? `?${s}` : ''}`
}

export const screenshotUrl = (id: string, which: 'before' | 'after') =>
  `/api/v1/applications/${encodeURIComponent(id)}/screenshots/${which}`

export function useChangeStatus(id: string) {
  const qc = useQueryClient()
  const key = applicationQuery(id).queryKey
  return useMutation({
    mutationFn: (body: Schemas['history.ChangeStatusRequest']) =>
      unwrap(api.POST('/api/v1/applications/{id}/status', { params: { path: { id } }, body })),
    onMutate: async (body) => {
      await qc.cancelQueries({ queryKey: key })
      const prev = qc.getQueryData(key)
      if (prev) qc.setQueryData(key, { ...prev, status: body.status })
      return { prev }
    },
    onError: (_err, _body, ctx) => {
      if (ctx?.prev) qc.setQueryData(key, ctx.prev)
    },
    onSuccess: (data) => qc.setQueryData(key, data),
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: ['history'] })
      void qc.invalidateQueries({ queryKey: ['controls'] })
      void qc.invalidateQueries({ queryKey: ['dashboard'] })
    },
  })
}
