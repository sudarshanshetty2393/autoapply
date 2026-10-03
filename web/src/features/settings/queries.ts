import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type ExtensionToken = Schemas['extension.TokenResponse']

export const extensionTokensQuery = queryOptions({
  queryKey: ['extension-tokens'],
  queryFn: () => unwrap(api.GET('/api/v1/extension/tokens')),
})

export function useCreateExtensionToken() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (name: string) => unwrap(api.POST('/api/v1/extension/tokens', { body: { name } })),
    onSuccess: () => void qc.invalidateQueries({ queryKey: extensionTokensQuery.queryKey }),
  })
}

export function useRevokeExtensionToken() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.DELETE('/api/v1/extension/tokens/{id}', { params: { path: { id } } })),
    onMutate: async (id) => {
      await qc.cancelQueries({ queryKey: extensionTokensQuery.queryKey })
      const prev = qc.getQueryData(extensionTokensQuery.queryKey)
      qc.setQueryData(
        extensionTokensQuery.queryKey,
        prev?.filter((t) => t.id !== id),
      )
      return { prev }
    },
    onError: (_e, _id, ctx) => qc.setQueryData(extensionTokensQuery.queryKey, ctx?.prev),
  })
}

export type SalaryBand = Schemas['matching.SalaryBandResponse']

export const salaryBandsQuery = queryOptions({
  queryKey: ['salary-bands'],
  queryFn: () => unwrap(api.GET('/api/v1/salary-bands')),
})

export function useSaveSalaryBand() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: Schemas['matching.SaveSalaryBandRequest']) => unwrap(api.POST('/api/v1/salary-bands', { body })),
    onSuccess: () => void qc.invalidateQueries({ queryKey: salaryBandsQuery.queryKey }),
  })
}
