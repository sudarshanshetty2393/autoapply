import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, ApiError, type Schemas, unwrap } from '@/api/client'

export type Resume = Schemas['resume.ResumeResponse']
export type ResumeDetail = Schemas['resume.ResumeDetailResponse']
export type Version = Schemas['resume.VersionResponse']

export const MAX_RESUME_BYTES = 2 * 1024 * 1024

export const resumesQuery = queryOptions({
  queryKey: ['resumes'],
  queryFn: () => unwrap(api.GET('/api/v1/resumes')),
})

export const resumeQuery = (id: string) =>
  queryOptions({
    queryKey: ['resumes', id],
    queryFn: () => unwrap(api.GET('/api/v1/resumes/{id}', { params: { path: { id } } })),
  })

/** True while the worker is still printing a draft built in the builder. */
export const isBuilding = (r: Pick<Resume, 'draftVersion'> | undefined) =>
  r?.draftVersion?.extractionStatus === 'PENDING'

/** True while the worker is still reading the text out of the confirmed PDF. */
export const isExtracting = (r: Pick<Resume, 'currentVersion'> | undefined) =>
  r?.currentVersion?.extractionStatus === 'PENDING' || r?.currentVersion?.extractionStatus === 'NOT_STARTED'

function useInvalidate() {
  const qc = useQueryClient()
  return () => {
    void qc.invalidateQueries({ queryKey: ['resumes'] })
    void qc.invalidateQueries({ queryKey: ['onboarding'] })
  }
}

/** Multipart upload: the FormData goes as is, so it can't use the typed client. */
async function sendFile(url: string, form: FormData) {
  const res = await fetch(url, { method: 'POST', body: form, credentials: 'include' })
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new ApiError(res.status, body.message || 'Upload failed', body.errorCode || 'UNKNOWN')
  return body as Resume
}

export function useUploadResume() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: ({ file, name, roleTags }: { file: File; name: string; roleTags: string[] }) => {
      const form = new FormData()
      form.set('file', file)
      form.set('name', name)
      form.set('roleTags', roleTags.join(','))
      return sendFile('/api/v1/resumes', form)
    },
    onSuccess: invalidate,
  })
}

/** A new file becomes a draft; the confirmed version stays in use until the draft is confirmed. */
export function useReplaceFile() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: ({ id, file }: { id: string; file: File }) => {
      const form = new FormData()
      form.set('file', file)
      return sendFile(`/api/v1/resumes/${encodeURIComponent(id)}/file`, form)
    },
    onSuccess: invalidate,
  })
}

export function useUpdateResume() {
  const qc = useQueryClient()
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: ({ id, ...body }: { id: string } & Schemas['resume.UpdateResumeRequest']) =>
      unwrap(api.POST('/api/v1/resumes/{id}', { params: { path: { id } }, body })),
    onMutate: async ({ id, ...body }) => {
      await qc.cancelQueries({ queryKey: resumesQuery.queryKey })
      const prev = qc.getQueryData(resumesQuery.queryKey)
      if (prev) {
        const patch = Object.fromEntries(Object.entries(body).filter(([, v]) => v != null))
        qc.setQueryData(resumesQuery.queryKey, {
          ...prev,
          resumes: prev.resumes.map((r) =>
            r.id === id ? { ...r, ...patch } : body.isDefault ? { ...r, isDefault: false } : r,
          ),
        })
      }
      return { prev }
    },
    onError: (_e, _v, ctx) => {
      if (ctx?.prev) qc.setQueryData(resumesQuery.queryKey, ctx.prev)
    },
    onSettled: invalidate,
  })
}

export function useDeleteResume() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.DELETE('/api/v1/resumes/{id}', { params: { path: { id } } })),
    onSuccess: invalidate,
  })
}

export function useConfirmResume() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.POST('/api/v1/resumes/{id}/confirm', { params: { path: { id } } })),
    onSuccess: invalidate,
  })
}

export function useConfirmSkills() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: ({ id, skills }: { id: string; skills: string[] }) =>
      unwrap(api.POST('/api/v1/resumes/{id}/skills', { params: { path: { id } }, body: { skills } })),
    onSuccess: invalidate,
  })
}

export function useUpdateFocus() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: ({ id, role, mainStack }: { id: string; role: string; mainStack: string[] }) =>
      unwrap(api.POST('/api/v1/resumes/{id}/focus', { params: { path: { id } }, body: { role, mainStack } })),
    onSuccess: invalidate,
  })
}

export const skillSearchQuery = (q: string) =>
  queryOptions({
    queryKey: ['skills', q],
    queryFn: () => unwrap(api.GET('/api/v1/skills', { params: { query: { q, limit: 12 } } })),
    staleTime: Infinity,
    enabled: q.trim().length > 0,
  })

export type AtsReport = NonNullable<Version['ats']>

/** Runs the ATS check again with today's keywords from the user's matches (no AI call, a second at most). */
export function useRecheckAts() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: ({ id, versionId }: { id: string; versionId: string }) =>
      unwrap(api.POST('/api/v1/resumes/{id}/versions/{versionId}/ats', { params: { path: { id, versionId } } })),
    onSuccess: invalidate,
  })
}
