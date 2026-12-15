import { FileText, Lock, LockOpen, MoreHorizontal, Star } from 'lucide-react'

import { errorMessage } from '@/api/client'
import { cn } from '@/lib/cn'
import { useNow } from '@/lib/use-now'
import { Button } from '@/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/ui/menu'
import { Panel } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { Switch } from '@/ui/switch'
import { toast } from '@/ui/toaster'

import { atsVerdict, fileSize, timeLeft } from './options'
import { FocusSummary } from './focus-editor'
import { isExtracting, type Resume, useUpdateResume } from './queries'

/** Locked: a bar that empties as the lock runs out. Editable or draft: one line saying so. */
export function LockMeter({ resume, className }: { resume: Resume; className?: string }) {
  const now = useNow(30_000)
  const until = resume.lockedUntil ? new Date(resume.lockedUntil).getTime() : 0
  const from = resume.currentVersion?.confirmedAt ? new Date(resume.currentVersion.confirmedAt).getTime() : until

  if (resume.lockState === 'DRAFT')
    return (
      <p className={cn('flex items-center gap-2 text-[13px] text-amber', className)}>
        <FileText className="size-4" aria-hidden /> Draft: confirm it to start using it
      </p>
    )

  if (resume.lockState !== 'LOCKED' || until <= now)
    return (
      <p className={cn('flex items-center gap-2 text-[13px] text-muted', className)}>
        <LockOpen className="size-4 text-good" aria-hidden /> Unlocked: you can replace or delete it
      </p>
    )

  const left = Math.max(0, Math.min(1, (until - now) / Math.max(1, until - from)))
  return (
    <div className={cn('flex flex-col gap-1.5', className)}>
      <p className="flex items-center gap-2 text-[13px] text-muted">
        <Lock className="size-4 text-amber" aria-hidden /> Locked for {timeLeft(until, now)}
      </p>
      <div className="h-1 overflow-hidden rounded-full bg-raised" aria-hidden>
        <div
          className="h-full rounded-full bg-amber/70 transition-[width] duration-700"
          style={{ width: `${left * 100}%` }}
        />
      </div>
    </div>
  )
}

// fewer confirmed skills than this, with more found in the resume, is worth a second look
const FEW_SKILLS = 5

function AtsPill({ score, verdict }: { score: number; verdict?: string }) {
  const v = atsVerdict(verdict)
  return (
    <Pill tone={v.pill} title={`${v.label}: open details for the full check`}>
      ATS {score}
    </Pill>
  )
}

export function ResumeCard({
  resume: r,
  onOpen,
  onDelete,
}: {
  resume: Resume
  onOpen: () => void
  onDelete: () => void
}) {
  const update = useUpdateResume()
  const v = r.currentVersion ?? r.draftVersion
  const confirmed = r.state === 'CONFIRMED'

  const set = (body: { isActive?: boolean; isDefault?: boolean }, done: string) =>
    update.mutate(
      { id: r.id, ...body },
      { onSuccess: () => toast.success(done), onError: (e) => toast.error(errorMessage(e)) },
    )

  return (
    <Panel
      className={cn(
        'group relative flex flex-col gap-4 p-5 transition-colors hover:border-line-strong',
        confirmed && !r.isActive && 'opacity-70',
      )}
    >
      <div className="flex items-start gap-3">
        <div
          className={cn(
            'grid size-11 shrink-0 place-items-center rounded-xl',
            confirmed ? 'bg-accent-soft text-accent' : 'bg-amber-soft text-amber',
          )}
        >
          <FileText className="size-5" aria-hidden />
        </div>
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <button
            type="button"
            onClick={onOpen}
            className="truncate text-left font-medium outline-none after:absolute after:inset-0 after:rounded-panel focus-visible:after:ring-2 focus-visible:after:ring-accent/50"
          >
            {r.name}
          </button>
          <div className="flex flex-wrap gap-1.5">
            {r.isDefault ? (
              <Pill tone="accent">
                <Star className="size-3" aria-hidden /> Default
              </Pill>
            ) : null}
            {!confirmed ? <Pill tone="amber">Draft</Pill> : null}
            {r.draftVersion && confirmed ? <Pill tone="amber">New file waiting</Pill> : null}
            {confirmed && r.currentVersion?.ats ? (
              <AtsPill score={r.currentVersion.ats.score} verdict={r.currentVersion.ats.verdict} />
            ) : null}
            {isExtracting(r) ? (
              <Pill tone="accent" live>
                Reading
              </Pill>
            ) : null}
          </div>
        </div>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="icon-sm" className="relative z-10" aria-label={`Actions for ${r.name}`}>
              <MoreHorizontal />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-52">
            <DropdownMenuItem onSelect={onOpen}>Open details</DropdownMenuItem>
            {v ? (
              <DropdownMenuItem asChild>
                <a href={r.viewUrl} target="_blank" rel="noreferrer">
                  View PDF
                </a>
              </DropdownMenuItem>
            ) : null}
            {confirmed && !r.isDefault ? (
              <DropdownMenuItem onSelect={() => set({ isDefault: true }, `${r.name} is the default now`)}>
                Make default
              </DropdownMenuItem>
            ) : null}
            <DropdownMenuItem tone="bad" disabled={r.lockState === 'LOCKED'} onSelect={onDelete}>
              Delete…
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      {r.roleTags.length ? (
        <div className="flex flex-wrap gap-1.5">
          {r.roleTags.map((t) => (
            <span key={t} className="rounded-md bg-raised px-2 py-0.5 text-xs text-muted">
              {t}
            </span>
          ))}
        </div>
      ) : null}

      {confirmed ? <FocusSummary resume={r} /> : null}

      <dl className="grid grid-cols-2 gap-3 text-[13px]">
        <div>
          <dt className="text-xs text-faint">Skills</dt>
          <dd>
            {r.skillsConfirmedAt && v && r.skills.length < FEW_SKILLS && v.suggestedSkills.length > r.skills.length ? (
              <button
                type="button"
                onClick={onOpen}
                className="relative z-10 text-left text-amber underline-offset-2 hover:underline"
                title="Jobs are scored on your confirmed skills: with few of them, most jobs score too low to match"
              >
                Only {r.skills.length} of {v.suggestedSkills.length} found: review
              </button>
            ) : r.skillsConfirmedAt ? (
              `${r.skills.length} confirmed`
            ) : confirmed && v?.suggestedSkills.length ? (
              <button
                type="button"
                onClick={onOpen}
                className="relative z-10 text-left text-amber underline-offset-2 hover:underline"
              >
                Not confirmed: review {v.suggestedSkills.length}
              </button>
            ) : (
              'Not picked yet'
            )}
          </dd>
        </div>
        <div className="min-w-0">
          <dt className="text-xs text-faint">File</dt>
          <dd className="truncate" title={v?.fileName}>
            {v ? `v${v.versionNo} · ${fileSize(v.sizeBytes)}` : '—'}
          </dd>
        </div>
      </dl>

      <LockMeter resume={r} className="mt-auto" />

      {confirmed ? (
        <div className="relative z-10 flex items-center justify-between gap-3 border-t border-line pt-4 text-[13px]">
          <label htmlFor={`active-${r.id}`} className="flex flex-col">
            <span>Used for matching</span>
            <span className="text-xs text-faint">
              {r.isActive ? 'Jobs are scored against it' : 'Kept, but not used'}
            </span>
          </label>
          <Switch
            id={`active-${r.id}`}
            checked={r.isActive}
            onCheckedChange={(on) =>
              set({ isActive: on }, on ? `${r.name} is used again` : `${r.name} is switched off`)
            }
          />
        </div>
      ) : null}
    </Panel>
  )
}
