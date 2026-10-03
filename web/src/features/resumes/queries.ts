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

export function useUploadResume() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: async ({ file, name, roleTags }: { file: File; name: string; roleTags: string[] }) => {
      const form = new FormData()
      form.set('file', file)
      form.set('name', name)
      form.set('roleTags', roleTags.join(','))
      // multipart: send the FormData as is
      const res = await fetch('/api/v1/resumes', { method: 'POST', body: form, credentials: 'include' })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new ApiError(res.status, body.message || 'Upload failed', body.errorCode || 'UNKNOWN')
      return body as Resume
    },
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

export const skillSearchQuery = (q: string) =>
  queryOptions({
    queryKey: ['skills', q],
    queryFn: () => unwrap(api.GET('/api/v1/skills', { params: { query: { q, limit: 12 } } })),
    staleTime: Infinity,
    enabled: q.trim().length > 0,
  })
