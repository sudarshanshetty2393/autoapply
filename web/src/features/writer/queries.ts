import { keepPreviousData, queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { api, ApiError, type Schemas, unwrap } from '@/api/client'
import type { Doc } from '@/features/builder/queries'

export type WrittenCard = Schemas['writer.Card']
export type Written = Schemas['writer.DetailResponse']
export type Preview = Schemas['writer.PreviewResponse']
export type Contact = Schemas['resumedoc.Contact']
export type Problem = Schemas['resumetex.Problem']
export type Template = Schemas['writer.PreviewRequest']['template']
type Create = Schemas['writer.CreateRequest']

/** What the editor holds: LaTeX-style source, or the form's fields once something was changed there. */
export type Content = { source: string; doc: null; contact: null } | { source: string; doc: Doc; contact: Contact }

// a save sent while leaving the editor; the next open waits for it, so it never starts from older text
let leaving: Promise<unknown> = Promise.resolve()

export const writtenListQuery = queryOptions({
  queryKey: ['writer', 'list'],
  queryFn: async () => {
    await leaving
    return unwrap(api.GET('/api/v1/writer/resumes'))
  },
})

/** One resume to edit. Never kept: the editor owns the text while it is open. */
export const writtenQuery = (id: string) =>
  queryOptions({
    queryKey: ['writer', 'one', id],
    queryFn: async () => {
      await leaving
      return unwrap(api.GET('/api/v1/writer/resumes/{id}', { params: { path: { id } } }))
    },
    gcTime: 0,
    staleTime: Infinity,
    retry: (n, err) => n < 2 && !(err instanceof ApiError && err.status === 404),
  })

export function useCreateWritten() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: Pick<Create, 'name' | 'start'> & Partial<Create>) =>
      unwrap(api.POST('/api/v1/writer/resumes', { body: { resumeId: '', source: '', ...body } })),
    onSuccess: () => void qc.invalidateQueries({ queryKey: writtenListQuery.queryKey }),
  })
}

export function useCopyWritten() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.POST('/api/v1/writer/resumes/{id}/copy', { params: { path: { id } } })),
    onSuccess: () => void qc.invalidateQueries({ queryKey: writtenListQuery.queryKey }),
  })
}

/** Deletes a resume; its card leaves at once and comes back if the server refuses. */
export function useDeleteWritten() {
  const qc = useQueryClient()
  const key = writtenListQuery.queryKey
  return useMutation({
    mutationFn: (id: string) => unwrap(api.POST('/api/v1/writer/resumes/{id}/delete', { params: { path: { id } } })),
    onMutate: async (id) => {
      await qc.cancelQueries({ queryKey: key })
      const before = qc.getQueryData(key)
      if (before) qc.setQueryData(key, { ...before, resumes: before.resumes.filter((r) => r.id !== id) })
      return { before }
    },
    onError: (_e, _id, ctx) => ctx?.before && qc.setQueryData(key, ctx.before),
    onSettled: () => void qc.invalidateQueries({ queryKey: key }),
  })
}

export interface Draft {
  name: string
  template: Template
  target: string
  content: Content
}

/** Which open editor saves and its how-manyth save this is: a save whose answer got lost can then be sent again. */
export interface SaveTag {
  editor: string
  save: number
}

export const saveWritten = (id: string, d: Draft, revision: number, tag: SaveTag) =>
  unwrap(
    api.POST('/api/v1/writer/resumes/{id}/save', {
      params: { path: { id } },
      body: { name: d.name, template: d.template, target: d.target, revision, ...tag, ...d.content },
    }),
  )

/** Sends the last edits while the page closes, after the save still running (it decides the revision). */
export function saveOnLeave(send: () => Promise<unknown>, onFail: (err: unknown) => void) {
  leaving = send().catch(onFail)
}

export const previewBody = (d: Omit<Draft, 'name'>) =>
  JSON.stringify({
    template: d.template,
    target: d.target,
    ...d.content,
    source: d.content.doc ? '' : d.content.source,
  })

const askPreview = (body: string, signal?: AbortSignal) =>
  unwrap(api.POST('/api/v1/writer/preview', { body: JSON.parse(body), signal }))

export const previewQuery = (body: string) =>
  queryOptions({
    queryKey: ['writer', 'preview', body],
    queryFn: ({ signal }) => askPreview(body, signal),
    staleTime: Infinity,
    gcTime: 30_000, // each key holds a whole resume
  })

/** The page, score and problems for what is being edited; the last ones stay up while new ones come. */
export const useWriterPreview = (body: string) => useQuery({ ...previewQuery(body), placeholderData: keepPreviousData })

export function useReword() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { source: string; target: string }) => unwrap(api.POST('/api/v1/writer/reword', { body })),
    onSettled: () => void qc.invalidateQueries({ queryKey: ['plan'] }),
  })
}

const PRINT_POLL_MS = 1500
const PRINT_TRIES = 60

/** Has the saved text printed and waits until its PDF is ready. */
export async function printWritten(id: string): Promise<void> {
  const params = { path: { id } }
  let r = await unwrap(api.POST('/api/v1/writer/resumes/{id}/print', { params }))
  for (let i = 0; i < PRINT_TRIES; i++) {
    if (r.printState === 'READY') {
      if (r.printRevision === r.revision) return
      r = await unwrap(api.POST('/api/v1/writer/resumes/{id}/print', { params })) // edited while it printed
    } else if (r.printState === 'FAILED') {
      throw new Error('Building the PDF failed. Try again.')
    }
    await new Promise((done) => setTimeout(done, PRINT_POLL_MS))
    r = await unwrap(api.GET('/api/v1/writer/resumes/{id}', { params }))
  }
  throw new Error('The PDF is taking longer than usual. Try again in a minute.')
}

export function useUseWritten(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: async () => {
      await printWritten(id)
      return unwrap(api.POST('/api/v1/writer/resumes/{id}/use', { params: { path: { id } } }))
    },
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['resumes'] }),
  })
}

export const pdfUrl = (id: string) => `/api/v1/writer/resumes/${id}/pdf`
export const texUrl = (id: string) => `/api/v1/writer/resumes/${id}/tex`

/** Downloads a same-site file under the name the server gives it. */
export function download(url: string) {
  const a = document.createElement('a')
  a.href = url
  a.download = ''
  a.click()
}
