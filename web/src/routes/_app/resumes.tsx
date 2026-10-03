import { useQuery } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { FileText, Plus, Upload, X } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { ROLE_TAGS } from '@/features/resumes/options'
import {
  isExtracting,
  MAX_RESUME_BYTES,
  type Resume,
  resumesQuery,
  useDeleteResume,
  useUploadResume,
} from '@/features/resumes/queries'
import { ResumeCard } from '@/features/resumes/resume-card'
import { ResumeDrawer } from '@/features/resumes/resume-drawer'
import { Button } from '@/ui/button'
import { ChipInput } from '@/ui/chip-input'
import { Dialog, DialogContent } from '@/ui/dialog'
import { Dropzone } from '@/ui/dropzone'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Page, PageHeader } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

export const Route = createFileRoute('/_app/resumes')({
  validateSearch: (s: Record<string, unknown>): { id?: string } => ({
    id: typeof s.id === 'string' ? s.id : undefined,
  }),
  component: ResumesPage,
})

function ResumesPage() {
  const { id } = Route.useSearch()
  const navigate = useNavigate({ from: '/resumes' })
  const open = (next?: string) => void navigate({ search: { id: next }, replace: true })
  const [uploading, setUploading] = useState(false)
  const [deleting, setDeleting] = useState<Resume | null>(null)
  const list = useQuery({
    ...resumesQuery,
    refetchInterval: (q) => (q.state.data?.resumes.some((r) => isExtracting(r)) ? 2000 : false),
  })
  const full = !!list.data && list.data.used >= list.data.limit

  return (
    <Page>
      <PageHeader
        title="Resumes"
        description="One resume per kind of role. Each job is scored against all the ones switched on, and the best fit is the one that gets sent."
        actions={
          <Button variant="primary" onClick={() => setUploading(true)} disabled={full}>
            <Upload /> Upload resume
          </Button>
        }
      />

      {list.isPending ? (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 3 }, (_, i) => (
            <Skeleton key={i} className="h-64 rounded-panel" />
          ))}
        </div>
      ) : list.isError ? (
        <Panel>
          <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
        </Panel>
      ) : list.data.resumes.length === 0 ? (
        <Panel>
          <EmptyState
            icon={FileText}
            title="No resumes yet"
            description="Upload a PDF to start. Nothing is applied to without one."
            action={
              <Button variant="primary" onClick={() => setUploading(true)}>
                <Upload /> Upload resume
              </Button>
            }
          />
        </Panel>
      ) : (
        <>
          <p className="text-[13px] text-muted">
            {list.data.used} of {list.data.limit} slots used
          </p>
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {list.data.resumes.map((r) => (
              <ResumeCard key={r.id} resume={r} onOpen={() => open(r.id)} onDelete={() => setDeleting(r)} />
            ))}
            {!full ? (
              <button
                type="button"
                onClick={() => setUploading(true)}
                className="flex min-h-56 flex-col items-center justify-center gap-2 rounded-panel border border-dashed border-line p-6 text-center text-muted transition-colors hover:border-accent/50 hover:text-fg"
              >
                <span className="grid size-10 place-items-center rounded-full bg-raised">
                  <Plus className="size-5" aria-hidden />
                </span>
                <span className="text-sm font-medium">Add a resume for another role</span>
                <span className="text-xs text-faint">
                  {list.data.limit - list.data.used} slot{list.data.limit - list.data.used === 1 ? '' : 's'} free
                </span>
              </button>
            ) : null}
          </div>
        </>
      )}

      <Dialog open={!!id} onOpenChange={(o) => !o && open(undefined)}>
        {id ? <ResumeDrawer id={id} /> : null}
      </Dialog>
      <UploadDialog
        open={uploading}
        onOpenChange={setUploading}
        onUploaded={(r) => {
          setUploading(false)
          open(r.id)
        }}
      />
      <DeleteDialog resume={deleting} onClose={() => setDeleting(null)} />
    </Page>
  )
}

function UploadDialog({
  open,
  onOpenChange,
  onUploaded,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  onUploaded: (r: Resume) => void
}) {
  const upload = useUploadResume()
  const [file, setFile] = useState<File | null>(null)
  const [name, setName] = useState('')
  const [tags, setTags] = useState<string[]>([])

  const reset = (o: boolean) => {
    if (!o) {
      setFile(null)
      setName('')
      setTags([])
    }
    onOpenChange(o)
  }

  return (
    <Dialog open={open} onOpenChange={reset}>
      <DialogContent title="Upload a resume" description="It starts as a draft. Nothing uses it until you confirm it.">
        <form
          className="flex flex-col gap-5"
          onSubmit={(e) => {
            e.preventDefault()
            if (!file) return
            upload.mutate(
              { file, name: name.trim() || 'My resume', roleTags: tags },
              {
                onSuccess: (r) => {
                  reset(false)
                  onUploaded(r)
                },
                onError: (err) => toast.error(errorMessage(err)),
              },
            )
          }}
        >
          {file ? (
            <div className="flex items-center gap-3 rounded-xl border border-line bg-raised/50 p-3">
              <FileText className="size-5 text-accent" aria-hidden />
              <span className="min-w-0 flex-1 truncate text-sm">{file.name}</span>
              <Button variant="ghost" size="icon-sm" onClick={() => setFile(null)} aria-label="Choose another file">
                <X />
              </Button>
            </div>
          ) : (
            <Dropzone
              maxBytes={MAX_RESUME_BYTES}
              hint="PDF, up to 2 MB"
              onFile={(f) => {
                setFile(f)
                if (!name)
                  setName(
                    f.name
                      .replace(/\.pdf$/i, '')
                      .replace(/[_-]+/g, ' ')
                      .slice(0, 60),
                  )
              }}
              onReject={(m) => toast.error(m)}
            />
          )}
          <Field id="up-name" label="Name" hint="Just for you, e.g. Backend – Go">
            <Input id="up-name" value={name} maxLength={60} onChange={(e) => setName(e.target.value)} />
          </Field>
          <Field id="up-tags" label="Roles this resume is for">
            <ChipInput
              id="up-tags"
              value={tags}
              onChange={setTags}
              suggestions={ROLE_TAGS}
              placeholder="Type or pick"
              max={10}
            />
          </Field>
          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={() => reset(false)}>
              Cancel
            </Button>
            <Button type="submit" variant="primary" disabled={!file} loading={upload.isPending}>
              Upload
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  )
}

function DeleteDialog({ resume, onClose }: { resume: Resume | null; onClose: () => void }) {
  const del = useDeleteResume()
  const draft = resume?.state === 'DRAFT'
  return (
    <Dialog open={!!resume} onOpenChange={(o) => !o && onClose()}>
      {resume ? (
        <DialogContent
          title={`Delete ${resume.name}?`}
          description={
            draft
              ? 'The draft and its file are removed.'
              : 'It stops being used for new applications. Its files stay so your history still shows what was sent.'
          }
        >
          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={onClose}>
              Keep it
            </Button>
            <Button
              variant="danger"
              loading={del.isPending}
              onClick={() =>
                del.mutate(resume.id, {
                  onSuccess: () => {
                    toast.success(`${resume.name} deleted`)
                    onClose()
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
