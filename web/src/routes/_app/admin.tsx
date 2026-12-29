import { useQuery } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { MailPlus, ShieldOff, Users } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { UserPlan } from '@/features/admin/plan-dialog'
import {
  type AdminUser,
  type Invite,
  invitesQuery,
  useInvite,
  useRevokeInvite,
  usersQuery,
  useSetRole,
  useSetStatus,
} from '@/features/admin/queries'
import { meQuery } from '@/features/auth/queries'
import { AdminCoupons } from '@/features/payment/admin-coupons'
import { AdminPayments } from '@/features/payment/admin-list'
import { cn } from '@/lib/cn'
import { formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Page, PageHeader } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { Segmented } from '@/ui/segmented'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { Switch } from '@/ui/switch'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/ui/tabs'
import { toast } from '@/ui/toaster'

type Tab = 'users' | 'invites' | 'payments' | 'coupons'
const tabOf = (v: unknown) => (v === 'invites' || v === 'payments' || v === 'coupons' ? v : undefined)
const ROLES = [
  { value: 'USER', label: 'User' },
  { value: 'ADMIN', label: 'Admin' },
]
const INVITE_STATUS: Record<Invite['status'], { label: string; tone: 'neutral' | 'good' | 'amber' }> = {
  PENDING: { label: 'Waiting', tone: 'amber' },
  ACCEPTED: { label: 'Joined', tone: 'good' },
  REVOKED: { label: 'Revoked', tone: 'neutral' },
}

export const Route = createFileRoute('/_app/admin')({
  validateSearch: (s: Record<string, unknown>): { tab?: Tab } => ({ tab: tabOf(s.tab) }),
  component: AdminPage,
})

function AdminPage() {
  const { tab = 'users' } = Route.useSearch()
  const navigate = useNavigate({ from: '/admin' })
  const me = useQuery(meQuery)
  const [inviting, setInviting] = useState(false)

  if (me.data && me.data.role !== 'ADMIN')
    return (
      <Page>
        <Panel>
          <EmptyState
            icon={ShieldOff}
            title="Admins only"
            description="Ask an admin if you need access to this page."
          />
        </Panel>
      </Page>
    )

  return (
    <Page>
      <PageHeader
        title="Admin"
        description="Who can sign in. Sign-in is by invite only: an invited Google account gets in, nobody else."
        actions={
          <Button variant="primary" onClick={() => setInviting(true)}>
            <MailPlus /> Invite someone
          </Button>
        }
      />
      <Tabs
        className="flex flex-col gap-6"
        value={tab}
        onValueChange={(v) => void navigate({ search: { tab: tabOf(v) }, replace: true })}
      >
        <TabsList>
          <TabsTrigger value="users">Users</TabsTrigger>
          <TabsTrigger value="invites">Invites</TabsTrigger>
          <TabsTrigger value="payments">Payments</TabsTrigger>
          <TabsTrigger value="coupons">Coupons</TabsTrigger>
        </TabsList>
        <TabsContent value={tab} className="flex flex-col gap-6 outline-none">
          {tab === 'users' ? (
            <UsersTable meId={me.data?.id} />
          ) : tab === 'invites' ? (
            <InvitesList />
          ) : tab === 'payments' ? (
            <AdminPayments />
          ) : (
            <AdminCoupons />
          )}
        </TabsContent>
      </Tabs>
      <InviteDialog open={inviting} onOpenChange={setInviting} />
    </Page>
  )
}

function UsersTable({ meId }: { meId?: string }) {
  const users = useQuery(usersQuery)
  const setRole = useSetRole()
  const setStatus = useSetStatus()

  if (users.isPending) return <Skeleton className="h-64 rounded-panel" />
  if (users.isError)
    return (
      <Panel>
        <ErrorState message={errorMessage(users.error)} onRetry={() => void users.refetch()} />
      </Panel>
    )
  if (users.data.length === 0)
    return (
      <Panel>
        <EmptyState icon={Users} title="No users yet" />
      </Panel>
    )

  const fail = (e: unknown) => toast.error(errorMessage(e))

  return (
    <Panel className="overflow-hidden">
      <ul className="divide-y divide-line">
        {users.data.map((u: AdminUser) => {
          const self = u.id === meId
          return (
            <li
              key={u.id}
              className={cn('flex flex-wrap items-center gap-4 px-5 py-3.5', u.status === 'DISABLED' && 'opacity-60')}
            >
              <span className="grid size-9 shrink-0 place-items-center rounded-full bg-raised text-xs font-semibold text-muted">
                {(u.name ?? u.email).slice(0, 2).toUpperCase()}
              </span>
              <div className="flex min-w-0 flex-1 flex-col">
                <span className="truncate text-sm font-medium">
                  {u.name ?? u.email}
                  {self ? <span className="ml-1.5 text-xs font-normal text-faint">(you)</span> : null}
                </span>
                <span className="truncate text-[13px] text-muted">
                  {u.name ? `${u.email} · ` : ''}
                  {u.lastLoginAt ? `last in ${formatWhen(u.lastLoginAt)}` : 'never signed in'}
                </span>
              </div>
              <UserPlan user={u} />
              <Select
                value={u.role}
                onChange={(role) =>
                  setRole.mutate(
                    { id: u.id, role: role as AdminUser['role'] },
                    {
                      onSuccess: () => toast.success(`${u.email} is now ${role === 'ADMIN' ? 'an admin' : 'a user'}`),
                      onError: fail,
                    },
                  )
                }
                options={ROLES}
                className="h-9 w-28"
                aria-label={`Role of ${u.email}`}
              />
              <label className="flex items-center gap-2 text-[13px] text-muted">
                <Switch
                  checked={u.status === 'ACTIVE'}
                  disabled={self}
                  aria-label={`${u.email} can sign in`}
                  onCheckedChange={(on) =>
                    setStatus.mutate(
                      { id: u.id, status: on ? 'ACTIVE' : 'DISABLED' },
                      {
                        onSuccess: () =>
                          toast.success(on ? `${u.email} can sign in again` : `${u.email} is disabled and signed out`),
                        onError: fail,
                      },
                    )
                  }
                />
                <span className="w-14">{u.status === 'ACTIVE' ? 'Active' : 'Disabled'}</span>
              </label>
            </li>
          )
        })}
      </ul>
    </Panel>
  )
}

function InvitesList() {
  const [status, setStatus] = useState('PENDING')
  const invites = useQuery(invitesQuery(status === 'ALL' ? undefined : status))
  const revoke = useRevokeInvite()

  return (
    <div className="flex flex-col gap-4">
      <Segmented
        label="Show"
        value={status}
        onChange={setStatus}
        options={[
          { value: 'PENDING', label: 'Waiting' },
          { value: 'ACCEPTED', label: 'Joined' },
          { value: 'REVOKED', label: 'Revoked' },
          { value: 'ALL', label: 'All' },
        ]}
        className="self-start"
      />
      {invites.isPending ? (
        <Skeleton className="h-48 rounded-panel" />
      ) : invites.isError ? (
        <Panel>
          <ErrorState message={errorMessage(invites.error)} onRetry={() => void invites.refetch()} />
        </Panel>
      ) : invites.data.length === 0 ? (
        <Panel>
          <EmptyState icon={MailPlus} title="No invites here" />
        </Panel>
      ) : (
        <Panel className="overflow-hidden">
          <ul className="divide-y divide-line">
            {invites.data.map((i) => (
              <li key={i.id} className="flex flex-wrap items-center gap-3 px-5 py-3.5">
                <div className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate text-sm font-medium">{i.email}</span>
                  <span className="text-[13px] text-muted">
                    {i.role === 'ADMIN' ? 'Admin' : 'User'} · invited {formatWhen(i.createdAt)}
                    {i.acceptedAt ? ` · joined ${formatWhen(i.acceptedAt)}` : ''}
                  </span>
                </div>
                <Pill tone={INVITE_STATUS[i.status].tone}>{INVITE_STATUS[i.status].label}</Pill>
                {i.status !== 'REVOKED' ? (
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() =>
                      revoke.mutate(i.id, {
                        onSuccess: () =>
                          toast.success('Invite revoked', {
                            description:
                              i.status === 'ACCEPTED'
                                ? 'Their account is disabled and signed out. Data is kept.'
                                : undefined,
                          }),
                        onError: (e) => toast.error(errorMessage(e)),
                      })
                    }
                  >
                    Revoke
                  </Button>
                ) : null}
              </li>
            ))}
          </ul>
        </Panel>
      )}
    </div>
  )
}

function InviteDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (o: boolean) => void }) {
  const invite = useInvite()
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<'USER' | 'ADMIN'>('USER')
  const valid = /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())

  const close = (o: boolean) => {
    if (!o) {
      setEmail('')
      setRole('USER')
    }
    onOpenChange(o)
  }

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent
        title="Invite someone"
        description="They sign in with Google using this email. No email is sent; tell them yourself."
      >
        <form
          className="flex flex-col gap-5"
          onSubmit={(e) => {
            e.preventDefault()
            invite.mutate(
              { email: email.trim(), role },
              {
                onSuccess: () => {
                  toast.success(`${email.trim()} is invited`)
                  close(false)
                },
                onError: (err) => toast.error(errorMessage(err)),
              },
            )
          }}
        >
          <Field id="inv-email" label="Google account email">
            <Input
              id="inv-email"
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="name@gmail.com"
            />
          </Field>
          <Field id="inv-role" label="Role">
            <Segmented
              label="Role"
              value={role}
              onChange={(v) => setRole(v as 'USER' | 'ADMIN')}
              options={ROLES}
              className="self-start"
            />
          </Field>
          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={() => close(false)}>
              Cancel
            </Button>
            <Button type="submit" variant="primary" disabled={!valid} loading={invite.isPending}>
              Invite
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  )
}
