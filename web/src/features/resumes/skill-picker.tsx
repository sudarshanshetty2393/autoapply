import { useQuery } from '@tanstack/react-query'
import { Search } from 'lucide-react'
import { useState } from 'react'

import { cn } from '@/lib/cn'
import { Input } from '@/ui/input'

import { skillSearchQuery } from './queries'

/** Suggested skills as toggles (kept ones solid, dropped ones struck out), plus a search to add more. */
export function SkillPicker({
  suggested,
  picked,
  onChange,
  disabled,
}: {
  suggested: string[]
  picked: string[]
  onChange: (skills: string[]) => void
  disabled?: boolean
}) {
  const toggle = (s: string) => onChange(picked.includes(s) ? picked.filter((x) => x !== s) : [...picked, s])
  const unpicked = suggested.filter((s) => !picked.includes(s))

  return (
    <div className="flex flex-col gap-4">
      {unpicked.length > 1 && !disabled ? (
        <button
          type="button"
          onClick={() => onChange([...picked, ...unpicked])}
          className="self-start text-[13px] font-medium text-accent underline-offset-2 hover:underline"
        >
          Select all {suggested.length} found
        </button>
      ) : null}
      <fieldset className="flex flex-wrap gap-2" disabled={disabled}>
        <legend className="sr-only">Skills</legend>
        {[...new Set([...suggested, ...picked])].map((s) => {
          const on = picked.includes(s)
          return (
            <button
              key={s}
              type="button"
              aria-pressed={on}
              onClick={() => toggle(s)}
              className={cn(
                'rounded-lg border px-3 py-1.5 text-[13.5px] transition-colors disabled:cursor-not-allowed',
                on
                  ? 'border-accent/45 bg-accent-soft text-fg'
                  : 'border-dashed border-line text-faint line-through decoration-faint/60',
              )}
            >
              {s}
            </button>
          )
        })}
      </fieldset>
      {disabled ? null : (
        <SkillSearch onAdd={(s) => onChange(picked.includes(s) ? picked : [...picked, s])} exclude={picked} />
      )}
    </div>
  )
}

// the longest skill name the server keeps (resume.MaxSkillLength)
const MAX_SKILL_LENGTH = 40

function SkillSearch({ onAdd, exclude }: { onAdd: (s: string) => void; exclude: string[] }) {
  const [q, setQ] = useState('')
  const results = useQuery(skillSearchQuery(q))
  const found = (results.data ?? []).filter((s) => !exclude.includes(s.name))
  // a skill that isn't in our list can be added as typed
  const typed = q.trim()
  const custom =
    typed !== '' &&
    !exclude.some((e) => e.toLowerCase() === typed.toLowerCase()) &&
    !found.some((s) => s.name.toLowerCase() === typed.toLowerCase())
  const add = (name: string) => {
    onAdd(name)
    setQ('')
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="relative">
        <Search className="pointer-events-none absolute top-3 left-3 size-4 text-faint" aria-hidden />
        <Input
          aria-label="Add a skill"
          placeholder="Add any skill: Kafka, Spring Boot, Tally…"
          className="pl-9"
          value={q}
          maxLength={MAX_SKILL_LENGTH}
          onChange={(e) => setQ(e.target.value)}
          onKeyDown={(e) => {
            if (e.key !== 'Enter' || !typed) return
            e.preventDefault()
            // Enter takes the exact match from our list, else the text as typed
            const exact = found.find((s) => s.name.toLowerCase() === typed.toLowerCase())
            if (exact) add(exact.name)
            else if (custom) add(typed)
          }}
        />
      </div>
      {typed && (found.length || custom) ? (
        <div className="flex flex-wrap gap-1.5">
          {custom ? (
            <button
              type="button"
              onClick={() => add(typed)}
              className="rounded-md border border-dashed border-accent/50 bg-surface px-2.5 py-1 text-[13px] hover:border-accent"
            >
              Add “{typed}”
            </button>
          ) : null}
          {found.map((s) => (
            <button
              key={s.name}
              type="button"
              onClick={() => add(s.name)}
              className="rounded-md border border-line bg-surface px-2.5 py-1 text-[13px] hover:border-accent/50"
            >
              {s.name} <span className="text-xs text-faint">{s.category}</span>
            </button>
          ))}
        </div>
      ) : null}
    </div>
  )
}
