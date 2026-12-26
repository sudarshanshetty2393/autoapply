import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useRef, useState } from 'react'

import { api, ApiError, errorMessage, unwrap } from '@/api/client'
import { toast } from '@/ui/toaster'

import { type Draft, saveOnLeave, saveWritten, writtenListQuery } from './queries'

const IDLE_MS = 1000
const RETRY_MS = 5000

export type SaveState =
  | { is: 'saved' }
  | { is: 'unsaved' }
  | { is: 'failed'; message: string }
  /** another tab saved a newer version: nothing more is stored from here */
  | { is: 'outdated' }

/**
 * Saves the draft a moment after the last change, one save at a time, and again after a failure. `flush` saves now
 * and says whether everything is stored. A name can't be empty, so an empty one waits.
 */
export function useAutosave(id: string, draft: Draft, startRevision: number) {
  const qc = useQueryClient()
  const text = JSON.stringify(draft)
  const [stored, setStored] = useState(text)
  const [problem, setProblem] = useState<{ message: string; outdated: boolean } | null>(null)
  const revision = useRef(startRevision)
  const running = useRef<Promise<boolean> | null>(null)
  const [editor] = useState(() => crypto.randomUUID().replaceAll('-', ''))
  const saves = useRef(0)
  const latest = useRef({ draft, text, stored, outdated: false, name: draft.name })
  useEffect(() => {
    const name = draft.name.trim() ? draft.name : latest.current.name // the last one it had
    latest.current = { draft, text, stored, outdated: !!problem?.outdated, name }
  })
  const send = useCallback(
    (d: Draft) => saveWritten(id, d, revision.current, { editor, save: ++saves.current }),
    [id, editor],
  )

  const flush = useCallback(async (): Promise<boolean> => {
    while (running.current) await running.current
    const { draft: d, text: t, stored: s, outdated } = latest.current
    if (t === s) return true
    if (outdated || !d.name.trim()) return false
    running.current = send(d).then(
      (r) => {
        revision.current = r.revision
        latest.current.stored = t
        setStored(t)
        setProblem(null)
        void qc.invalidateQueries({ queryKey: writtenListQuery.queryKey })
        return true
      },
      (err) => {
        setProblem({ message: errorMessage(err), outdated: err instanceof ApiError && err.status === 409 })
        return false
      },
    )
    const ok = await running.current
    running.current = null
    return ok
  }, [send, qc])

  /** After a conflict: stores what is written here over the other version. */
  const keepMine = useCallback(async () => {
    try {
      const now = await unwrap(api.GET('/api/v1/writer/resumes/{id}', { params: { path: { id } } }))
      revision.current = now.revision
      latest.current.outdated = false
      setProblem(null)
      await flush()
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }, [id, flush])

  const dirty = text !== stored
  const waits = problem?.outdated || !draft.name.trim()
  useEffect(() => {
    if (text === stored || waits) return
    const t = setTimeout(() => void flush(), problem ? RETRY_MS : IDLE_MS)
    return () => clearTimeout(t)
  }, [text, stored, waits, problem, flush])

  // leaving the page sends what is left; closing the tab asks first
  useEffect(() => {
    const onClose = (e: BeforeUnloadEvent) => {
      if (latest.current.text !== latest.current.stored) e.preventDefault()
    }
    window.addEventListener('beforeunload', onClose)
    return () => {
      window.removeEventListener('beforeunload', onClose)
      const l = latest.current
      if (l.text === l.stored || l.outdated) return
      const last = { ...l.draft, name: l.name }
      const before = running.current ?? Promise.resolve(true)
      const leave = () =>
        saveOnLeave(
          () => before.then(() => send(last)).then(() => qc.invalidateQueries({ queryKey: writtenListQuery.queryKey })),
          (err) =>
            toast.error(`Your last edits to “${last.name}” aren't saved`, {
              description: errorMessage(err),
              duration: Infinity,
              action: { label: 'Try again', onClick: leave },
            }),
        )
      leave()
    }
  }, [send, qc])

  const state: SaveState = problem?.outdated
    ? { is: 'outdated' }
    : !dirty
      ? { is: 'saved' }
      : problem
        ? { is: 'failed', message: problem.message }
        : { is: 'unsaved' }
  return { state, flush, keepMine }
}
