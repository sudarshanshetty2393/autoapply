import { Bookmark, Check, X } from 'lucide-react'

import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'

import { CHECKS } from './labels'
import { type JobCard, type JobDetail, useSaveJob } from './queries'

export function SaveButton({ job, withLabel }: { job: Pick<JobCard, 'id' | 'saved' | 'title'>; withLabel?: boolean }) {
  const save = useSaveJob()
  return (
    <Button
      variant={withLabel ? 'secondary' : 'ghost'}
      size={withLabel ? 'md' : 'icon'}
      aria-pressed={job.saved}
      aria-label={withLabel ? undefined : `${job.saved ? 'Remove' : 'Save'} ${job.title}`}
      onClick={() => save.mutate({ id: job.id, saved: !job.saved })}
    >
      <Bookmark className={cn(job.saved && 'fill-accent text-accent')} />
      {withLabel ? (job.saved ? 'Saved' : 'Save') : null}
    </Button>
  )
}

/** Skills the job asks for: the ones the resume shows, then the ones it doesn't. */
export function SkillChips({ have, missing, limit }: { have: string[]; missing: string[]; limit?: number }) {
  const all = [...have.map((name) => ({ name, hit: true })), ...missing.map((name) => ({ name, hit: false }))]
  const shown = limit ? all.slice(0, limit) : all
  if (!all.length) return null
  return (
    <ul className="flex flex-wrap gap-1.5">
      {shown.map((s) => (
        <li
          key={s.name}
          className={cn(
            'inline-flex items-center gap-1 rounded-md border px-1.5 py-px text-[12px]',
            s.hit ? 'border-good/35 bg-good-soft text-good' : 'border-line text-muted',
          )}
        >
          {s.hit ? <Check className="size-3" aria-hidden /> : <X className="size-3" aria-hidden />}
          <span className="sr-only">{s.hit ? 'You have' : 'Not on your resume:'}</span>
          {s.name}
        </li>
      ))}
      {shown.length < all.length ? (
        <li className="px-1 text-[12px] text-faint">+{all.length - shown.length} more</li>
      ) : null}
    </ul>
  )
}

export function Checks({ checks }: { checks: JobDetail['checks'] }) {
  return (
    <ul className="flex flex-col gap-3.5">
      {checks.map((c) => (
        <li key={c.key} className="flex flex-col gap-1.5">
          <div className="flex items-baseline justify-between text-[13px]">
            <span className="font-medium">{CHECKS[c.key] ?? c.key}</span>
            <span className="font-mono text-muted tabular-nums">{c.score}%</span>
          </div>
          <span className="h-1.5 overflow-hidden rounded-full bg-raised" aria-hidden>
            <span
              className={cn('block h-full rounded-full', c.score >= 50 ? 'bg-accent' : 'bg-amber')}
              style={{ width: `${c.score}%` }}
            />
          </span>
          <span className="text-[12.5px] text-muted">{c.note}</span>
        </li>
      ))}
    </ul>
  )
}
