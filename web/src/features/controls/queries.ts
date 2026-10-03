import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type Controls = Schemas['control.ControlsResponse']

export const controlsQuery = queryOptions({
  queryKey: ['controls'],
  queryFn: () => unwrap(api.GET('/api/v1/controls')),
  refetchInterval: 30_000,
})

function useSetControls() {
  const qc = useQueryClient()
  return (data: Controls) => {
    qc.setQueryData(controlsQuery.queryKey, data)
    void qc.invalidateQueries({ queryKey: ['dashboard'] })
  }
}

export function useStart() {
  const set = useSetControls()
  return useMutation({ mutationFn: () => unwrap(api.POST('/api/v1/controls/start')), onSuccess: set })
}

export function usePause() {
  const set = useSetControls()
  return useMutation({
    mutationFn: (until?: string) => unwrap(api.POST('/api/v1/controls/pause', { body: { until } })),
    onSuccess: set,
  })
}

export function useStop() {
  const set = useSetControls()
  return useMutation({ mutationFn: () => unwrap(api.POST('/api/v1/controls/stop')), onSuccess: set })
}

export function useUpdateControls() {
  const set = useSetControls()
  return useMutation({
    mutationFn: (body: Schemas['control.UpdateControlsRequest']) => unwrap(api.POST('/api/v1/controls', { body })),
    onSuccess: set,
  })
}
