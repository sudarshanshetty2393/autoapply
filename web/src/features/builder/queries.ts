import { keepPreviousData, queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'

import { api, type Schemas, unwrap } from '@/api/client'

export type Doc = Schemas['resumedoc.Doc']
export type Role = Schemas['resumedoc.Role']
export type Project = Schemas['resumedoc.Project']
export type School = Schemas['resumedoc.School']
export type SkillGroup = Schemas['resumedoc.SkillGroup']
export type Extra = Schemas['resumedoc.Extra']
export type Builder = Schemas['resume.BuilderResponse']
export type Template = 'CLASSIC' | 'MODERN'

export const builderQuery = (id: string) =>
  queryOptions({
    queryKey: ['builder', id],
    queryFn: () => unwrap(api.GET('/api/v1/resumes/{id}/builder', { params: { path: { id } } })),
    staleTime: Infinity,
    retry: false,
  })

/** One AI rewrite (metered); the answer replaces the editor's content. */
export function useRewrite(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => unwrap(api.POST('/api/v1/resumes/{id}/builder/rewrite', { params: { path: { id } } })),
    onSettled: () => void qc.invalidateQueries({ queryKey: ['plan'] }),
  })
}

/** Score and page for the edited resume, a moment after the last keystroke. */
export function usePreview(id: string, doc: Doc | undefined, template: Template) {
  const body = useDebounced(doc ? JSON.stringify({ doc, template }) : '', 450)
  return useQuery({
    queryKey: ['builder', id, 'preview', body],
    queryFn: ({ signal }) =>
      unwrap(
        api.POST('/api/v1/resumes/{id}/builder/preview', {
          params: { path: { id } },
          body: JSON.parse(body),
          signal,
        }),
      ),
    enabled: body !== '',
    placeholderData: keepPreviousData,
    staleTime: Infinity,
  })
}

export function useSaveBuilt(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { baseVersionId: string; doc: Doc; template: Template }) =>
      unwrap(api.POST('/api/v1/resumes/{id}/builder/save', { params: { path: { id } }, body })),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['resumes'] })
      qc.removeQueries({ queryKey: ['builder', id] })
    },
  })
}

export function useDebounced<T>(value: T, ms: number) {
  const [v, setV] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms)
    return () => clearTimeout(t)
  }, [value, ms])
  return v
}

type Saved = { baseVersionId: string; doc: Doc; template: Template }

/** An unsaved edit survives a refresh (this browser only). */
export const draftStore = {
  key: (id: string) => `aa-builder-${id}`,
  /** The unsaved edit, if it was made on the version still in use. */
  read(id: string, baseVersionId: string): Saved | null {
    try {
      const raw = localStorage.getItem(this.key(id))
      const saved: Saved | null = raw ? JSON.parse(raw) : null
      return saved?.baseVersionId === baseVersionId ? saved : null
    } catch {
      return null
    }
  },
  write(id: string, value: Saved) {
    try {
      localStorage.setItem(this.key(id), JSON.stringify(value))
    } catch {
      /* storage full or blocked: the edit just isn't kept */
    }
  },
  clear(id: string) {
    try {
      localStorage.removeItem(this.key(id))
    } catch {
      /* nothing to clear */
    }
  },
}
