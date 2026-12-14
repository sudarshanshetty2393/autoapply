import { Check, ListPlus, Search } from 'lucide-react'
import { useMemo, useState } from 'react'

import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { Dialog, DialogContent, DialogTrigger } from '@/ui/dialog'
import { Input } from '@/ui/input'

import { JOB_CATEGORIES, MAX_LIST_ITEMS } from './options'

/**
 * Browse the suggested job titles by category and add several at once. The chosen categories come first; the
 * rest are a tap away. Titles already in the search show as added.
 */
export function TitleBrowser({
  categories,
  value,
  onChange,
  max = MAX_LIST_ITEMS,
}: {
  categories: string[]
  value: string[]
  onChange: (v: string[]) => void
  max?: number
}) {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [showAll, setShowAll] = useState(false)
  const [picked, setPicked] = useState<string[]>([])

  const have = useMemo(() => new Set(value.map((v) => v.toLowerCase())), [value])
  const room = Math.max(0, max - value.length)

  const groups = useMemo(() => {
    const q = query.trim().toLowerCase()
    const chosen = JOB_CATEGORIES.filter((c) => categories.includes(c.value))
    const shown =
      q || showAll || chosen.length === 0
        ? [...chosen, ...JOB_CATEGORIES.filter((c) => !categories.includes(c.value))]
        : chosen
    return shown
      .map((c) => ({
        value: c.value,
        label: c.label,
        titles: c.titles.filter((t) => !q || t.toLowerCase().includes(q)),
      }))
      .filter((c) => c.titles.length > 0)
  }, [categories, query, showAll])

  const toggle = (title: string) =>
    setPicked((p) => (p.includes(title) ? p.filter((t) => t !== title) : p.length < room ? [...p, title] : p))

  const reset = (next: boolean) => {
    setOpen(next)
    if (!next) {
      setQuery('')
      setShowAll(false)
      setPicked([])
    }
  }

  const add = () => {
    onChange([...value, ...picked.filter((t) => !have.has(t.toLowerCase()))])
    reset(false)
  }

  return (
    <Dialog open={open} onOpenChange={reset}>
      <DialogTrigger asChild>
        <Button type="button" variant="ghost" size="sm" className="self-start">
          <ListPlus /> Browse titles
        </Button>
      </DialogTrigger>
      <DialogContent
        title="Browse job titles"
        description="Your job categories already cover their usual titles. Tap any extra ones to include, then add them."
        className="max-w-2xl"
      >
        <div className="relative">
          <Search
            className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint"
            aria-hidden
          />
          <Input
            id="title-browser-search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search all titles, e.g. civil, nurse, SAP"
            aria-label="Search job titles"
            className="pl-9"
          />
        </div>

        <div className="flex max-h-[50dvh] flex-col gap-5 overflow-y-auto pr-1">
          {groups.length === 0 ? (
            <p className="text-sm text-muted">
              No suggested title has “{query.trim()}”. You can still type it in the titles box.
            </p>
          ) : (
            groups.map((g) => (
              <section key={g.value} className="flex flex-col gap-2" aria-label={g.label}>
                <h3 className="text-xs font-medium text-muted">{g.label}</h3>
                <div className="flex flex-wrap gap-1.5">
                  {g.titles.map((t) => {
                    const added = have.has(t.toLowerCase())
                    const on = picked.includes(t)
                    return (
                      <button
                        key={t}
                        type="button"
                        disabled={added || (!on && picked.length >= room)}
                        aria-pressed={added || on}
                        onClick={() => toggle(t)}
                        className={cn(
                          'inline-flex items-center gap-1 rounded-md border px-2 py-1 text-[13px] transition-colors disabled:cursor-default',
                          added
                            ? 'border-transparent bg-raised text-faint'
                            : on
                              ? 'border-accent/50 bg-accent-soft text-accent'
                              : 'border-line text-muted hover:border-line-strong hover:text-fg disabled:opacity-50',
                        )}
                      >
                        {added || on ? <Check className="size-3" aria-hidden /> : null}
                        {t}
                        {added ? <span className="sr-only"> (already added)</span> : null}
                      </button>
                    )
                  })}
                </div>
              </section>
            ))
          )}
          {!query.trim() && !showAll && categories.length > 0 && categories.length < JOB_CATEGORIES.length ? (
            <Button type="button" variant="link" size="sm" className="self-start" onClick={() => setShowAll(true)}>
              Show titles from every category
            </Button>
          ) : null}
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line pt-4">
          <span className="text-sm text-muted" aria-live="polite">
            {room === 0
              ? `This search already has ${max} titles, the most it can hold.`
              : picked.length
                ? `${picked.length} selected${picked.length >= room ? `, the most that fits (${max} per search)` : ''}`
                : 'Nothing selected yet'}
          </span>
          <Button type="button" variant="primary" size="sm" disabled={picked.length === 0} onClick={add}>
            Add {picked.length || ''} {picked.length === 1 ? 'title' : 'titles'}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}
