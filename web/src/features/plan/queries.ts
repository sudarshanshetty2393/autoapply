import { queryOptions, useQuery } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type MyPlan = Schemas['plan.PlanResponse']
export type PlanFeature = Schemas['plan.FeatureResponse']
export type FeatureName = PlanFeature['feature']

export const NO_LIMIT = -1

export const planQuery = queryOptions({
  queryKey: ['plan'],
  queryFn: () => unwrap(api.GET('/api/v1/plan')),
  staleTime: 60_000,
})

/**
 * What the user's plan gives of a feature; undefined until it is known. The server decides and refuses by itself: this
 * only says beforehand what it would answer, so nothing is shown as locked while the plan is still loading.
 */
export function useFeature(name: FeatureName): PlanFeature | undefined {
  return useQuery(planQuery).data?.features.find((f) => f.feature === name)
}

export const isLocked = (f: PlanFeature | undefined) => f?.limit === 0
export const isUsedUp = (f: PlanFeature | undefined) => f?.left === 0
export const isLimited = (f: PlanFeature | undefined) => !!f && f.limit > 0
