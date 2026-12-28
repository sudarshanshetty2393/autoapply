import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type AdminUser = Schemas['admin.UserResponse']
export type Invite = Schemas['admin.InviteResponse']

export const usersQuery = queryOptions({
  queryKey: ['admin', 'users'],
  queryFn: () => unwrap(api.GET('/api/v1/admin/users')),
})

export const invitesQuery = (status?: string) =>
  queryOptions({
    queryKey: ['admin', 'invites', status ?? 'all'],
    queryFn: () => unwrap(api.GET('/api/v1/admin/invites', { params: { query: { status } } })),
  })

export const userPlansQuery = queryOptions({
  queryKey: ['admin', 'plans'],
  queryFn: () => unwrap(api.GET('/api/v1/admin/plans')),
})

export type PlanName = NonNullable<Schemas['plan.SetPlanRequest']['plan']>

/** Gives a user a plan for some days from now; an empty plan ends the one they have. */
export function useSetPlan() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, ...body }: { id: string; plan?: PlanName; days?: number }) =>
      unwrap(api.POST('/api/v1/admin/users/{id}/plan', { params: { path: { id } }, body })),
    // it may be the admin's own plan, which decides what every page shows
    onSuccess: () => void qc.invalidateQueries(),
  })
}

function usePatchUser() {
  const qc = useQueryClient()
  return {
    onMutate: async ({ id, ...patch }: { id: string } & Partial<AdminUser>) => {
      await qc.cancelQueries({ queryKey: usersQuery.queryKey })
      const prev = qc.getQueryData(usersQuery.queryKey)
      qc.setQueryData(
        usersQuery.queryKey,
        prev?.map((u) => (u.id === id ? { ...u, ...patch } : u)),
      )
      return { prev }
    },
    onError: (_e: unknown, _v: unknown, ctx: { prev?: AdminUser[] } | undefined) =>
      qc.setQueryData(usersQuery.queryKey, ctx?.prev),
    onSettled: () => void qc.invalidateQueries({ queryKey: ['admin'] }),
  }
}

export function useSetRole() {
  const patch = usePatchUser()
  return useMutation({
    mutationFn: ({ id, role }: { id: string; role: AdminUser['role'] }) =>
      unwrap(api.POST('/api/v1/admin/users/{id}/role', { params: { path: { id } }, body: { role } })),
    ...patch,
  })
}

export function useSetStatus() {
  const patch = usePatchUser()
  return useMutation({
    mutationFn: ({ id, status }: { id: string; status: AdminUser['status'] }) =>
      unwrap(api.POST('/api/v1/admin/users/{id}/status', { params: { path: { id } }, body: { status } })),
    ...patch,
  })
}

export function useInvite() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: Schemas['admin.CreateInviteRequest']) => unwrap(api.POST('/api/v1/admin/invites', { body })),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['admin', 'invites'] }),
  })
}

export function useRevokeInvite() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.DELETE('/api/v1/admin/invites/{id}', { params: { path: { id } } })),
    onSettled: () => void qc.invalidateQueries({ queryKey: ['admin'] }),
  })
}
