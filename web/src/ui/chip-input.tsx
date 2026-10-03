import { Plus, X } from 'lucide-react'
import { type KeyboardEvent, useId, useMemo, useState } from 'react'

import { cn } from '@/lib/cn'

/**
 * A list of short values ("Backend Engineer", "Bengaluru") typed as chips. Enter or comma adds,
 * Backspace on an empty box removes the last one, suggestions appear as one-tap chips below.
 */
export function ChipInput({
  id,
  value,
  onChange,
  suggestions = [],
  placeholder,
  max = 50,
  invalid,
  disabled,
}: {
  id: string
  value: string[]
  onChange: (v: string[]) => void
  suggestions?: string[]
  placeholder?: string
  max?: number
  invalid?: boolean
  disabled?: boolean
}) {
  const [draft, setDraft] = useState('')
  const listId = useId()
  const lower = useMemo(() => new Set(value.map((v) => v.toLowerCase())), [value])

  const add = (raw: string) => {
    const v = raw.trim().replace(/\s+/g, ' ')
    if (!v || lower.has(v.toLowerCase()) || value.length >= max) return
    onChange([...value, v])
  }

  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Enter' || e.key === ',') {
      e.preventDefault()
      add(draft)
      setDraft('')
    } else if (e.key === 'Backspace' && !draft && value.length) {
      onChange(value.slice(0, -1))
    }
  }

  const open = disabled
    ? []
    : suggestions.filter((s) => !lower.has(s.toLowerCase()) && s.toLowerCase().includes(draft.trim().toLowerCase()))

  return (
    <div className="flex flex-col gap-2">
      <div
        className={cn(
          'flex min-h-10 flex-wrap items-center gap-1.5 rounded-[10px] border border-line bg-surface px-2 py-1.5 transition-colors focus-within:border-accent focus-within:ring-3 focus-within:ring-accent/20 hover:border-line-strong',
          invalid && 'border-bad',
          disabled && 'pointer-events-none opacity-60',
        )}
        aria-disabled={disabled || undefined}
      >
        {value.map((v) => (
          <span
            key={v}
            className="inline-flex items-center gap-1 rounded-md bg-raised py-0.5 pr-1 pl-2 text-[13px] text-fg"
          >
            {v}
            {disabled ? null : (
              <button
                type="button"
                onClick={() => onChange(value.filter((x) => x !== v))}
                className="rounded p-0.5 text-muted hover:bg-overlay hover:text-fg"
                aria-label={`Remove ${v}`}
              >
                <X className="size-3" />
              </button>
            )}
          </span>
        ))}
        <input
          id={id}
          disabled={disabled}
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={onKeyDown}
          onBlur={() => {
            add(draft)
            setDraft('')
          }}
          placeholder={value.length ? '' : placeholder}
          aria-describedby={open.length ? listId : undefined}
          className="h-7 min-w-32 flex-1 bg-transparent px-1 text-sm text-fg outline-none placeholder:text-faint"
        />
      </div>
      {open.length ? (
        <div id={listId} className="flex flex-wrap gap-1.5" aria-label="Suggestions">
          {open.slice(0, 10).map((s) => (
            <button
              key={s}
              type="button"
              onClick={() => add(s)}
              className="inline-flex items-center gap-1 rounded-md border border-dashed border-line px-2 py-0.5 text-[12.5px] text-muted transition-colors hover:border-accent/50 hover:text-fg"
            >
              <Plus className="size-3" aria-hidden />
              {s}
            </button>
          ))}
        </div>
      ) : null}
    </div>
  )
}
