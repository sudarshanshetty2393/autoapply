import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type QueueItem = Schemas['apply.QueueItemResponse']

export const queueQuery = (p: { status?: string; reason?: string; page?: number; pageSize?: number }) =>
  queryOptions({
    queryKey: ['queue', p],
    queryFn: () => unwrap(api.GET('/api/v1/queue', { params: { query: p } })),
    refetchInterval: 30_000,
  })

export const queueItemQuery = (id: string) =>
  queryOptions({
    queryKey: ['queue', 'item', id],
    queryFn: () => unwrap(api.GET('/api/v1/queue/{id}', { params: { path: { id } } })),
  })

export const screenshotUrl = (id: string) => `/api/v1/queue/${encodeURIComponent(id)}/screenshot`

function useRefresh() {
  const qc = useQueryClient()
  return () => {
    void qc.invalidateQueries({ queryKey: ['queue'] })
    void qc.invalidateQueries({ queryKey: ['dashboard'] })
    void qc.invalidateQueries({ queryKey: ['matches'] })
    void qc.invalidateQueries({ queryKey: ['history'] })
  }
}

export function useCompleteItem() {
  const refresh = useRefresh()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.POST('/api/v1/queue/{id}/complete', { params: { path: { id } } })),
    onSettled: refresh,
  })
}

export function useDismissItem() {
  const refresh = useRefresh()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.POST('/api/v1/queue/{id}/dismiss', { params: { path: { id } } })),
    onSettled: refresh,
  })
}
