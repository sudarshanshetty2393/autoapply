import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type AlertSettings = Schemas['notification.SettingsResponse']

export const alertSettingsQuery = queryOptions({
  queryKey: ['alert-settings'],
  queryFn: () => unwrap(api.GET('/api/v1/notifications/settings')),
})

export function useStartTelegramLink() {
  return useMutation({ mutationFn: () => unwrap(api.POST('/api/v1/notifications/telegram/link')) })
}

export function useSendTestAlert() {
  return useMutation({ mutationFn: () => unwrap(api.POST('/api/v1/notifications/telegram/test')) })
}

export function useUnlinkTelegram() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => unwrap(api.DELETE('/api/v1/notifications/telegram/link')),
    onSuccess: (data) => qc.setQueryData(alertSettingsQuery.queryKey, data),
  })
}

export function useUpdateAlertSettings() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: Schemas['notification.UpdateSettingsRequest']) =>
      unwrap(api.POST('/api/v1/notifications/settings', { body })),
    onSuccess: (data) => qc.setQueryData(alertSettingsQuery.queryKey, data),
  })
}
