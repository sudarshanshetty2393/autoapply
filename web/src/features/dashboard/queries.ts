import { queryOptions } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type Dashboard = Schemas['dashboard.DashboardResponse']

/** Everything on the dashboard, refreshed quietly every 20 seconds (and on focus). */
export const dashboardQuery = queryOptions({
  queryKey: ['dashboard'],
  queryFn: () => unwrap(api.GET('/api/v1/dashboard')),
  refetchInterval: 20_000,
})
