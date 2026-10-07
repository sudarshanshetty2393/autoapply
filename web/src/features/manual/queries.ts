import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type ManualItem = Schemas['apply.ManualItemResponse']
export type ManualDetails = Schemas['apply.ManualDetailsResponse']

export const manualQuery = (p: { status?: string; reason?: string; page?: number; pageSize?: number }) =>
  queryOptions({
    queryKey: ['manual', p],
    queryFn: () => unwrap(api.GET('/api/v1/manual-apply', { params: { query: p } })),
    refetchInterval: 30_000,
  })

export const manualDetailsQuery = (id: string) =>
  queryOptions({
    queryKey: ['manual', 'details', id],
    queryFn: () => unwrap(api.GET('/api/v1/manual-apply/{id}/details', { params: { path: { id } } })),
  })

export const screenshotUrl = (id: string) => `/api/v1/manual-apply/${encodeURIComponent(id)}/screenshot`

function useRefresh() {
  const qc = useQueryClient()
  return () => {
    for (const key of ['manual', 'dashboard', 'matches', 'history']) void qc.invalidateQueries({ queryKey: [key] })
  }
}

/** Closing an item takes it off the current list right away; the list is refetched after. */
function useItemAction(
  path: '/api/v1/manual-apply/{id}/applied' | '/api/v1/manual-apply/{id}/skip' | '/api/v1/manual-apply/{id}/snooze',
) {
  const qc = useQueryClient()
  const refresh = useRefresh()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.POST(path, { params: { path: { id } } })),
    onMutate: async (id) => {
      await qc.cancelQueries({ queryKey: ['manual'] })
      const prev = qc.getQueriesData<Schemas['apply.ManualListResponse']>({ queryKey: ['manual'] })
      for (const [key, data] of prev) {
        if (data && 'items' in data) qc.setQueryData(key, { ...data, items: data.items.filter((i) => i.id !== id) })
      }
      return { prev }
    },
    onError: (_e, _id, ctx) => {
      for (const [key, data] of ctx?.prev ?? []) qc.setQueryData(key, data)
    },
    onSettled: refresh,
  })
}

export const useMarkApplied = () => useItemAction('/api/v1/manual-apply/{id}/applied')
export const useSkip = () => useItemAction('/api/v1/manual-apply/{id}/skip')
export const useSnooze = () => useItemAction('/api/v1/manual-apply/{id}/snooze')
