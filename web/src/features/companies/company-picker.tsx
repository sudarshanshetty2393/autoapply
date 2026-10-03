import { useQuery } from '@tanstack/react-query'
import { Plus, X } from 'lucide-react'
import { useState } from 'react'

import { cn } from '@/lib/cn'

import { companyDirectoryQuery } from './queries'

/** Pick companies from the directory by name; stores their ids. */
export function CompanyPicker({
  id,
  value,
  onChange,
  exclude = [],
  tone = 'neutral',
  placeholder = 'Type a company name',
}: {
  id: string
  value: string[]
  onChange: (ids: string[]) => void
  /** ids already used elsewhere (another tier), not offered again */
  exclude?: string[]
  tone?: 'neutral' | 'bad'
  placeholder?: string
}) {
  const directory = useQuery(companyDirectoryQuery)
  const [q, setQ] = useState('')
  const byId = new Map((directory.data ?? []).map((c) => [c.id, c]))
  const taken = new Set([...value, ...exclude])
  const found = q.trim()
    ? (directory.data ?? [])
        .filter((c) => !taken.has(c.id) && c.name.toLowerCase().includes(q.trim().toLowerCase()))
        .slice(0, 8)
    : []

  return (
    <div className="flex flex-col gap-2">
      <div className="flex min-h-10 flex-wrap items-center gap-1.5 rounded-[10px] border border-line bg-surface px-2 py-1.5 focus-within:border-accent focus-within:ring-3 focus-within:ring-accent/20 hover:border-line-strong">
        {value.map((cid) => (
          <span
            key={cid}
            className={cn(
              'inline-flex items-center gap-1 rounded-md py-0.5 pr-1 pl-2 text-[13px]',
              tone === 'bad' ? 'bg-bad-soft text-fg' : 'bg-raised text-fg',
            )}
          >
            {byId.get(cid)?.name ?? (directory.isPending ? '…' : 'Removed company')}
            <button
              type="button"
              onClick={() => onChange(value.filter((x) => x !== cid))}
              className="rounded p-0.5 text-muted hover:bg-overlay hover:text-fg"
              aria-label={`Remove ${byId.get(cid)?.name ?? 'company'}`}
            >
              <X className="size-3" />
            </button>
          </span>
        ))}
        <input
          id={id}
          value={q}
          onChange={(e) => setQ(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && found[0]) {
              e.preventDefault()
              onChange([...value, found[0].id])
              setQ('')
            }
          }}
          placeholder={value.length ? '' : placeholder}
          className="h-7 min-w-36 flex-1 bg-transparent px-1 text-sm text-fg outline-none placeholder:text-faint"
        />
      </div>
      {found.length ? (
        <div className="flex flex-wrap gap-1.5">
          {found.map((c) => (
            <button
              key={c.id}
              type="button"
              onClick={() => {
                onChange([...value, c.id])
                setQ('')
              }}
              className="inline-flex items-center gap-1 rounded-md border border-dashed border-line px-2 py-0.5 text-[12.5px] text-muted hover:border-accent/50 hover:text-fg"
            >
              <Plus className="size-3" aria-hidden /> {c.name}
            </button>
          ))}
        </div>
      ) : q.trim() && directory.data ? (
        <p className="text-xs text-faint">No company called “{q.trim()}” yet. Add it from Companies.</p>
      ) : null}
    </div>
  )
}
