import { useQuery } from '@tanstack/react-query'
import { Plus, Search, X } from 'lucide-react'
import { useMemo, useState } from 'react'

import { errorMessage } from '@/api/client'
import { resumesQuery, skillSearchQuery } from '@/features/resumes/queries'
import { Button } from '@/ui/button'
import { ErrorState } from '@/ui/empty-state'
import { Input } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { type SkillYear, skillYearsQuery, useSaveSkillYears } from './queries'

/** Years per skill, for "How many years of Kafka?" questions. Saved as one list. */
export function SkillYears() {
  const list = useQuery(skillYearsQuery)
  if (list.isPending) return <Skeleton className="h-80 rounded-panel" />
  if (list.isError)
    return (
      <Panel>
        <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
      </Panel>
    )
  return <Editor saved={list.data} />
}

type Row = { skill: string; years: string }

function Editor({ saved }: { saved: SkillYear[] }) {
  const save = useSaveSkillYears()
  const resumes = useQuery(resumesQuery)
  const initial = useMemo(() => saved.map((s) => ({ skill: s.skill, years: String(s.years) })), [saved])
  const [rows, setRows] = useState<Row[]>(initial)
  const [q, setQ] = useState('')
  const search = useQuery(skillSearchQuery(q))

  const have = new Set(rows.map((r) => r.skill.toLowerCase()))
  const fromResumes = [...new Set((resumes.data?.resumes ?? []).flatMap((r) => r.skills))].filter(
    (s) => !have.has(s.toLowerCase()),
  )
  const found = (search.data ?? []).filter((s) => !have.has(s.name.toLowerCase()))
  const bad = rows.find((r) => r.years === '' || !(Number(r.years) >= 0 && Number(r.years) <= 50))
  const dirty = JSON.stringify(rows) !== JSON.stringify(initial)

  const add = (skill: string) => {
    setRows((r) => [...r, { skill, years: '' }])
    setQ('')
  }

  return (
    <Panel>
      <PanelHeader
        title="Years per skill"
        description="For questions like “How many years of Kafka?”. Half years are fine (1.5)."
      />
      <div className="flex flex-col gap-5 p-5">
        {rows.length ? (
          <ul className="grid gap-2 sm:grid-cols-2">
            {rows.map((r, i) => (
              <li
                key={r.skill}
                className="flex items-center gap-3 rounded-xl border border-line bg-raised/30 py-1.5 pr-1.5 pl-3.5"
              >
                <label htmlFor={`sy-${i}`} className="min-w-0 flex-1 truncate text-sm">
                  {r.skill}
                </label>
                <Input
                  id={`sy-${i}`}
                  inputMode="decimal"
                  value={r.years}
                  aria-invalid={r === bad}
                  placeholder="0"
                  onChange={(e) => setRows((all) => all.map((x, j) => (j === i ? { ...x, years: e.target.value } : x)))}
                  className="h-8 w-16 text-right tabular-nums"
                />
                <span className="text-xs text-faint">yrs</span>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  aria-label={`Remove ${r.skill}`}
                  onClick={() => setRows((all) => all.filter((_, j) => j !== i))}
                >
                  <X />
                </Button>
              </li>
            ))}
          </ul>
        ) : (
          <p className="text-sm text-muted">No skills yet. Add the ones forms ask about.</p>
        )}

        <div className="flex flex-col gap-2">
          <div className="relative">
            <Search className="pointer-events-none absolute top-3 left-3 size-4 text-faint" aria-hidden />
            <Input
              aria-label="Add a skill"
              placeholder="Add a skill"
              className="pl-9"
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
          </div>
          <div className="flex flex-wrap items-center gap-1.5">
            {(q ? found.map((s) => s.name) : fromResumes.slice(0, 16)).map((s) => (
              <button
                key={s}
                type="button"
                onClick={() => add(s)}
                className="inline-flex items-center gap-1 rounded-md border border-dashed border-line px-2 py-0.5 text-[12.5px] text-muted hover:border-accent/50 hover:text-fg"
              >
                <Plus className="size-3" aria-hidden /> {s}
              </button>
            ))}
            {!q && fromResumes.length ? <span className="text-xs text-faint">from your resumes</span> : null}
          </div>
        </div>

        <div className="flex items-center justify-end gap-3 border-t border-line pt-4">
          {bad ? <span className="text-xs text-bad">Years for {bad.skill} must be 0 to 50</span> : null}
          {dirty ? (
            <Button variant="ghost" size="sm" onClick={() => setRows(initial)}>
              Undo
            </Button>
          ) : null}
          <Button
            variant="primary"
            size="sm"
            disabled={!dirty || !!bad}
            loading={save.isPending}
            onClick={() =>
              save.mutate(
                rows.map((r) => ({ skill: r.skill, years: Number(r.years) })),
                {
                  onSuccess: (data) => {
                    setRows(data.map((s) => ({ skill: s.skill, years: String(s.years) })))
                    toast.success('Skill years saved')
                  },
                  onError: (e) => toast.error(errorMessage(e)),
                },
              )
            }
          >
            Save skill years
          </Button>
        </div>
      </div>
    </Panel>
  )
}
