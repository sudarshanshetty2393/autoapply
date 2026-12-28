import { useQuery } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { Plus, SlidersHorizontal, Trash2 } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import {
  type SearchProfile,
  searchProfilesQuery,
  useCreateSearchProfile,
  useDeleteSearchProfile,
  useUpdateSearchProfile,
} from '@/features/search/queries'
import { categoryLabel } from '@/features/search/options'
import { NextPlan } from '@/features/plan/locked'
import { isLimited, useFeature } from '@/features/plan/queries'
import { SearchEditor } from '@/features/search/search-editor'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Page, PageHeader } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { Skeleton } from '@/ui/skeleton'
import { Switch } from '@/ui/switch'
import { toast } from '@/ui/toaster'

export const Route = createFileRoute('/_app/search')({
  validateSearch: (s: Record<string, unknown>): { id?: string } => ({
    id: typeof s.id === 'string' ? s.id : undefined,
  }),
  component: SearchPage,
})

function SearchPage() {
  const search = Route.useSearch()
  const navigate = useNavigate({ from: '/search' })
  const list = useQuery(searchProfilesQuery)
  const create = useCreateSearchProfile()
  const [deleting, setDeleting] = useState<SearchProfile | null>(null)
  const select = (id?: string) => void navigate({ search: { id }, replace: true })

  const profiles = list.data ?? []
  const current = profiles.find((p) => p.id === search.id) ?? profiles[0]

  const room = useFeature('SEARCHES')
  const full = isLimited(room) && profiles.length >= room!.limit

  const add = () =>
    create.mutate(
      { name: `Search ${profiles.length + 1}` },
      {
        onSuccess: (p) => {
          select(p.id)
          toast.success('New search added', { description: 'It starts from the default filters.' })
        },
        onError: (e) => toast.error(errorMessage(e)),
      },
    )

  return (
    <Page>
      <PageHeader
        title="Search profiles"
        description="What counts as a match. Each profile is its own search; a job only needs to pass one of them."
        actions={
          <Button variant="secondary" size="sm" onClick={add} loading={create.isPending} disabled={full}>
            <Plus /> New search
          </Button>
        }
      />

      {full ? (
        <p className="text-[13px] text-muted">
          Your plan has room for {room!.limit} search{room!.limit === 1 ? '' : 'es'}. <NextPlan feature="SEARCHES" />
        </p>
      ) : null}

      {list.isPending ? (
        <div className="grid gap-6 lg:grid-cols-[240px_minmax(0,1fr)]">
          <Skeleton className="h-40 rounded-panel" />
          <Skeleton className="h-[600px] rounded-panel" />
        </div>
      ) : list.isError ? (
        <Panel>
          <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
        </Panel>
      ) : !current ? (
        <Panel>
          <EmptyState
            icon={SlidersHorizontal}
            title="No search yet"
            description="Without a search profile nothing is matched."
            action={
              <Button variant="primary" onClick={add} loading={create.isPending}>
                <Plus /> Create a search
              </Button>
            }
          />
        </Panel>
      ) : (
        <div className="grid items-start gap-6 lg:grid-cols-[240px_minmax(0,1fr)]">
          <nav
            aria-label="Searches"
            className="flex gap-2 overflow-x-auto lg:sticky lg:top-6 lg:flex-col lg:overflow-visible"
          >
            {profiles.map((p) => (
              <ProfileTab
                key={p.id}
                p={p}
                active={p.id === current.id}
                onSelect={() => select(p.id)}
                onDelete={() => setDeleting(p)}
              />
            ))}
          </nav>
          <SearchEditor key={current.id} profile={current} />
        </div>
      )}

      <DeleteDialog
        profile={deleting}
        onClose={() => setDeleting(null)}
        onDeleted={() => {
          setDeleting(null)
          select(undefined)
        }}
      />
    </Page>
  )
}

function ProfileTab({
  p,
  active,
  onSelect,
  onDelete,
}: {
  p: SearchProfile
  active: boolean
  onSelect: () => void
  onDelete: () => void
}) {
  const update = useUpdateSearchProfile()
  return (
    <div
      className={cn(
        'group flex min-w-52 items-center gap-3 rounded-xl border px-3 py-2.5 transition-colors',
        active ? 'border-accent/50 bg-accent-soft/60' : 'border-line bg-surface hover:border-line-strong',
      )}
    >
      <button
        type="button"
        onClick={onSelect}
        aria-current={active ? 'page' : undefined}
        className="flex min-w-0 flex-1 flex-col text-left"
      >
        <span className="truncate text-sm font-medium">{p.name}</span>
        <span className="truncate text-xs text-muted">
          {p.isEnabled ? p.jobCategories.map(categoryLabel).join(', ') || 'No category' : 'Off'}
        </span>
      </button>
      <Switch
        checked={p.isEnabled}
        aria-label={`${p.name} on`}
        onCheckedChange={(on) =>
          update.mutate(
            { id: p.id, body: { isEnabled: on } },
            {
              onSuccess: () => toast.success(on ? `${p.name} is on` : `${p.name} is off`),
              onError: (e) => toast.error(errorMessage(e)),
            },
          )
        }
      />
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label={`Delete ${p.name}`}
        onClick={onDelete}
        className="opacity-0 group-hover:opacity-100 focus-visible:opacity-100 max-lg:opacity-100"
      >
        <Trash2 />
      </Button>
    </div>
  )
}

function DeleteDialog({
  profile,
  onClose,
  onDeleted,
}: {
  profile: SearchProfile | null
  onClose: () => void
  onDeleted: () => void
}) {
  const del = useDeleteSearchProfile()
  return (
    <Dialog open={!!profile} onOpenChange={(o) => !o && onClose()}>
      {profile ? (
        <DialogContent
          title={`Delete ${profile.name}?`}
          description="Matches it already found stay. New jobs are no longer checked against it."
        >
          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={onClose}>
              Keep it
            </Button>
            <Button
              variant="danger"
              loading={del.isPending}
              onClick={() =>
                del.mutate(profile.id, {
                  onSuccess: () => {
                    toast.success(`${profile.name} deleted`)
                    onDeleted()
                  },
                  onError: (e) => toast.error(errorMessage(e)),
                })
              }
            >
              Delete
            </Button>
          </div>
        </DialogContent>
      ) : null}
    </Dialog>
  )
}
