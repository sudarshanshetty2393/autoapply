import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { ArrowRight, Sparkles, Wand2 } from 'lucide-react'

import { Button } from '@/ui/button'
import { Skeleton } from '@/ui/skeleton'

import { type MatchDetail, tailoredQuery } from './queries'

/** The tailored resume in the match drawer: a short summary; reviewing happens on its own page. */
export function Tailoring({ m }: { m: MatchDetail }) {
  const reviewing = m.status === 'REVIEW'
  const tailored = useQuery({
    ...tailoredQuery(m.id),
    retry: false,
    // follow the print until the PDF is ready
    refetchInterval: (q) => (q.state.data?.state === 'PRINTING' ? 2000 : false),
  })
  const t = tailored.data

  if (tailored.isPending) return reviewing ? <Skeleton className="h-20 w-full" /> : null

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

  const ready = t && t.state === 'PROPOSED' && !t.outdated
  return (
    <section className="flex flex-wrap items-center gap-x-4 gap-y-3 rounded-xl border border-line bg-surface px-4 py-3.5">
      <Wand2 className="size-5 shrink-0 text-gold" aria-hidden />
      <div className="min-w-0 flex-1 basis-60 text-[13px]">
        <p className="font-medium">{ready ? 'Tailored for this job' : 'Tailor my resume for this job'}</p>
        <p className="text-muted">
          {ready
            ? `${t.changes.join(' · ')}. Names ${t.namedAfter.length} of ${t.namedAfter.length + t.missing.length} must-have skills.`
            : 'Optional. Leads with what this job asks for, using only what your resume says. You review every change.'}
        </p>
      </div>
      <Button asChild variant={ready ? 'primary' : 'secondary'} size="sm">
        <Link to="/matches/$id/tailor" params={{ id: m.id }} search={ready ? {} : { start: true }}>
          {ready ? (
            <>
              Review changes <ArrowRight />
            </>
          ) : (
            <>
              <Sparkles /> Tailor it
            </>
          )}
        </Link>
      </Button>
    </section>
  )
}
