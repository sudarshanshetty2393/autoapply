import { useQuery } from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { Copy, Download, FileText, MoreHorizontal, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { NextPlan } from '@/features/plan/locked'
import { isLocked, useFeature } from '@/features/plan/queries'
import { NewResume } from '@/features/writer/new-resume'
import {
  download,
  texUrl,
  useCopyWritten,
  useDeleteWritten,
  type WrittenCard,
  writtenListQuery,
} from '@/features/writer/queries'
import { type Start, STARTS } from '@/features/writer/starts'
import { templateLabel } from '@/features/writer/templates'
import { formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { ErrorState } from '@/ui/empty-state'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/ui/menu'
import { Page, PageHeader } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { ScoreRing } from '@/ui/score-ring'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

export const Route = createFileRoute('/_app/writer/')({ component: WriterPage })

function WriterPage() {
  const list = useQuery(writtenListQuery)
  const [start, setStart] = useState<Start | null>(null)
  const [deleting, setDeleting] = useState<WrittenCard | null>(null)
  const remove = useDeleteWritten()
  const full = !!list.data && list.data.resumes.length >= list.data.max

  return (
    <Page>
      <PageHeader
        title="Write a resume"
        description="Write it like LaTeX or fill in a form. The page and its ATS score update as you type."
        actions={
          list.data?.resumes.length ? (
            <Button variant="primary" disabled={full} onClick={() => setStart('RESUME')}>
              <Plus /> New resume
            </Button>
          ) : null
        }
      />
      {full ? (
        <p className="text-[13px] text-muted">
          Your plan has room for {list.data.max} written resume{list.data.max === 1 ? '' : 's'}. Delete one to start
          another. <NextPlan feature="WRITTEN_RESUMES" />
        </p>
      ) : null}

      {list.isPending ? (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3" aria-busy aria-label="Loading">
          {Array.from({ length: 3 }, (_, i) => (
            <Skeleton key={i} className="h-[132px] rounded-panel" />
          ))}
        </div>
      ) : list.isError ? (
        <Panel>
          <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
        </Panel>
      ) : list.data.resumes.length === 0 ? (
        <ul className="grid gap-4 sm:grid-cols-3">
          {STARTS.map((s) => (
            <li key={s.value}>
              <button
                type="button"
                onClick={() => setStart(s.value)}
                className="flex h-full w-full flex-col gap-1.5 rounded-panel border border-line bg-surface p-6 text-left shadow-panel transition-colors hover:border-line-strong"
              >
                <span className="mb-3 grid size-11 place-items-center rounded-xl bg-raised text-accent">
                  <s.icon className="size-5" aria-hidden />
                </span>
                <span className="font-display text-lg font-semibold">{s.label}</span>
                <span className="text-sm text-muted">{s.hint}</span>
              </button>
            </li>
          ))}
        </ul>
      ) : (
        <ul aria-label="Written resumes" className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {list.data.resumes.map((r) => (
            <Card key={r.id} r={r} full={full} onDelete={() => setDeleting(r)} />
          ))}
        </ul>
      )}

      <NewResume start={start} onClose={() => setStart(null)} />
      <Dialog open={!!deleting} onOpenChange={(o) => !o && setDeleting(null)}>
        {deleting ? (
          <DialogContent
            title={`Delete “${deleting.name}”?`}
            description={
              deleting.resumeId
                ? 'The resume made from it for jobs stays in My resumes.'
                : "Its text and PDF are removed. This can't be undone."
            }
          >
            <div className="flex justify-end gap-2">
              <Button variant="ghost" onClick={() => setDeleting(null)}>
                Keep it
              </Button>
              <Button
                variant="danger"
                onClick={() => {
                  remove.mutate(deleting.id, { onError: (e) => toast.error(errorMessage(e)) })
                  setDeleting(null)
                }}
              >
                Delete resume
              </Button>
            </div>
          </DialogContent>
        ) : null}
      </Dialog>
    </Page>
  )
}

function Card({ r, full, onDelete }: { r: WrittenCard; full: boolean; onDelete: () => void }) {
  const navigate = useNavigate()
  const copy = useCopyWritten()
  const noTex = isLocked(useFeature('TEX_FILE'))
  return (
    <li className="relative flex items-start gap-4 rounded-panel border border-line bg-surface p-5 shadow-panel transition-colors hover:border-line-strong">
      {r.score != null ? (
        <ScoreRing score={r.score} size={52} label="ATS score" />
      ) : (
        <span className="grid size-13 shrink-0 place-items-center rounded-full bg-raised text-muted">
          <FileText className="size-5" aria-hidden />
        </span>
      )}
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <Link
          to="/writer/$id"
          params={{ id: r.id }}
          className="truncate font-medium after:absolute after:inset-0 after:rounded-panel"
        >
          {r.name}
        </Link>
        <p className="text-[13px] text-muted">Edited {formatWhen(r.updatedAt)}</p>
        <div className="flex flex-wrap gap-1.5 pt-1">
          <Pill>{templateLabel(r.template)}</Pill>
          {r.resumeId ? <Pill tone="good">Used for jobs</Pill> : null}
        </div>
      </div>
      <DropdownMenu>
        <DropdownMenuTrigger
          aria-label={`More for ${r.name}`}
          className="relative z-10 -mt-1 -mr-1 grid size-8 shrink-0 place-items-center rounded-lg text-muted hover:bg-raised hover:text-fg"
        >
          <MoreHorizontal className="size-4" />
        </DropdownMenuTrigger>
        <DropdownMenuContent>
          <DropdownMenuItem
            disabled={full}
            onSelect={() =>
              copy.mutate(r.id, {
                onSuccess: (c) => void navigate({ to: '/writer/$id', params: { id: c.id } }),
                onError: (e) => toast.error(errorMessage(e)),
              })
            }
          >
            <Copy /> Make a copy
          </DropdownMenuItem>
          <DropdownMenuItem disabled={noTex} onSelect={() => download(texUrl(r.id))}>
            <Download /> Download .tex{noTex ? ' (Pro)' : ''}
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem tone="bad" onSelect={onDelete}>
            <Trash2 /> Delete
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </li>
  )
}
