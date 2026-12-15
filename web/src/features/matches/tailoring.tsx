import { useQuery } from '@tanstack/react-query'
import { Check, ChevronDown, ShieldCheck, Sparkles, Wand2 } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { PagePreview } from '@/features/builder/page-preview'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { Segmented } from '@/ui/segmented'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import {
  type MatchDetail,
  type Tailored,
  tailoredQuery,
  useApproveTailored,
  useDiscardTailored,
  useTailor,
} from './queries'

type Template = 'CLASSIC' | 'MODERN'

/** A resume tailored for this job: offered on matches waiting for approval, sent only when approved with it. */
export function Tailoring({ m, onApproved }: { m: MatchDetail; onApproved: () => void }) {
  const reviewing = m.status === 'REVIEW'
  const [template, setTemplate] = useState<Template | undefined>()
  const tailored = useQuery({
    ...tailoredQuery(m.id, template),
    retry: false,
    // follow the print until the PDF is ready
    refetchInterval: (q) => (q.state.data?.state === 'PRINTING' ? 2000 : false),
  })
  const tailor = useTailor(m.id)
  const t = tailored.data

  if (tailored.isPending) return reviewing ? <Skeleton className="h-24 w-full" /> : null

  // after approval: say which resume goes out
  if (!reviewing) {
    if (!t || t.state === 'PROPOSED' || !['QUEUED', 'APPLYING'].includes(m.status)) return null
    return (
      <p className="flex items-center gap-2 rounded-xl border border-line bg-surface px-3.5 py-3 text-[13px]">
        <Wand2 className="size-4 shrink-0 text-gold" aria-hidden />
        {t.state === 'READY'
          ? 'Applying with your resume tailored for this job.'
          : 'Building your tailored resume; applying waits for it.'}
      </p>
    )
  }

  const run = () =>
    tailor.mutate(undefined, {
      onSuccess: () => setTemplate(undefined),
      onError: (e) => toast.error(errorMessage(e)),
    })

  if (!t || t.state === 'FAILED' || t.outdated) {
    return (
      <section className="flex flex-wrap items-center gap-x-4 gap-y-3 rounded-xl border border-line bg-surface px-4 py-3.5">
        <Wand2 className="size-5 shrink-0 text-gold" aria-hidden />
        <div className="min-w-0 flex-1 basis-60 text-[13px]">
          <p className="font-medium">Tailor my resume for this job</p>
          <p className="text-muted">
            {t?.state === 'FAILED'
              ? "The last tailored resume couldn't be built. Try again, or approve with your normal resume."
              : t?.outdated
                ? 'This job now uses another resume. Tailor it again from that one.'
                : 'Optional. Leads with what this job asks for, using only what your resume says. Approving without it sends your normal resume.'}
          </p>
        </div>
        <Button variant="secondary" size="sm" loading={tailor.isPending} onClick={run}>
          <Sparkles /> {t ? 'Tailor again' : 'Tailor it'}
        </Button>
      </section>
    )
  }

  return (
    <Proposal
      m={m}
      t={t}
      template={(template ?? t.template) as Template}
      setTemplate={setTemplate}
      onApproved={onApproved}
    />
  )
}

function Proposal({
  m,
  t,
  template,
  setTemplate,
  onApproved,
}: {
  m: MatchDetail
  t: Tailored
  template: Template
  setTemplate: (t: Template) => void
  onApproved: () => void
}) {
  const discard = useDiscardTailored(m.id)
  const approve = useApproveTailored(m.id)
  const [page, setPage] = useState(false)
  const total = t.namedAfter.length + t.missing.length

  return (
    <section className="flex flex-col gap-4 rounded-xl border border-gold/40 bg-surface px-4 py-4">
      <div className="flex items-center gap-2">
        <Wand2 className="size-4 text-gold" aria-hidden />
        <h3 className="flex-1 text-sm font-semibold">Tailored for this job</h3>
        <Segmented
          label="Template"
          value={template}
          onChange={(v) => setTemplate(v as Template)}
          options={[
            { value: 'MODERN', label: 'Modern' },
            { value: 'CLASSIC', label: 'Classic' },
          ]}
        />
      </div>

      <ul className="flex flex-col gap-1.5 text-[13px]">
        {t.changes.map((c) => (
          <li key={c} className="flex items-start gap-2">
            <Check className="mt-0.5 size-3.5 shrink-0 text-good" aria-hidden />
            {c}
          </li>
        ))}
      </ul>

      {total ? (
        <div className="flex flex-col gap-1.5 border-t border-line pt-3 text-[13px]">
          <p>
            <span className="font-medium">
              Names {t.namedAfter.length} of the job&apos;s {total} must-have skills
            </span>
            <span className="text-muted">
              {t.namedAfter.length > t.namedBefore.length ? ` (was ${t.namedBefore.length})` : ''}
            </span>
          </p>
          {t.missing.length ? (
            <p className="text-muted">
              Still missing: <span className="text-fg">{t.missing.join(', ')}</span>. Real gaps: tailoring never adds a
              skill your resume doesn&apos;t show.
            </p>
          ) : null}
        </div>
      ) : null}

      <p className="flex items-center gap-2 text-[13px] text-good">
        <ShieldCheck className="size-4 shrink-0" aria-hidden />
        {t.removed.length
          ? `The fact check kept out ${t.removed.length} change${t.removed.length === 1 ? '' : 's'} not backed by your resume.`
          : 'Nothing added that isn’t in your resume.'}
      </p>

      <button
        type="button"
        onClick={() => setPage((p) => !p)}
        aria-expanded={page}
        className="flex items-center gap-1.5 self-start text-[13px] font-medium text-muted hover:text-fg"
      >
        {page ? 'Hide the page' : 'See the page'}
        <ChevronDown className={cn('size-4 transition-transform', page && 'rotate-180')} aria-hidden />
      </button>
      {page ? <PagePreview html={t.html} /> : null}

      <div className="flex flex-wrap items-center justify-end gap-2 border-t border-line pt-3">
        <Button
          variant="ghost"
          size="sm"
          loading={discard.isPending}
          disabled={approve.isPending}
          onClick={() => discard.mutate(undefined, { onError: (e) => toast.error(errorMessage(e)) })}
        >
          Discard
        </Button>
        <Button
          variant="primary"
          size="sm"
          loading={approve.isPending}
          disabled={discard.isPending}
          onClick={() =>
            approve.mutate(template, {
              onSuccess: () => {
                toast.success('Approved with your tailored resume', {
                  description: 'It is built first; this job gets it, your other applications don’t.',
                })
                onApproved()
              },
              onError: (e) => toast.error(errorMessage(e)),
            })
          }
        >
          <Check /> Use it and approve
        </Button>
      </div>
    </section>
  )
}
