import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { ArrowRight, ExternalLink, Sparkles, Wand2 } from 'lucide-react'

import { useBot } from '@/features/bot/use-bot'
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
  const bot = useBot()

  if (tailored.isPending) return reviewing ? <Skeleton className="h-20 w-full" /> : null

  if (!reviewing) {
    const applying = ['QUEUED', 'APPLYING'].includes(m.status)
    if (!t || !(t.state === 'READY' || (t.state === 'PRINTING' && applying))) return null
    return (
      <p className="flex items-center gap-2 rounded-xl border border-line bg-surface px-3.5 py-3 text-[13px]">
        <Wand2 className="size-4 shrink-0 text-gold" aria-hidden />
        <span className="flex-1">
          {t.state !== 'READY'
            ? bot
              ? 'Building your tailored resume; applying waits for it.'
              : 'Building your tailored resume. The job is in Apply by hand as soon as it’s ready.'
            : applying
              ? 'Applying with your resume tailored for this job.'
              : 'This job has its own tailored resume.'}
        </span>
        {t.state === 'READY' ? <TailoredPdfLink id={m.id} /> : null}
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

/** Opens the printed PDF: the exact file this job gets. */
export function TailoredPdfLink({ id }: { id: string }) {
  return (
    <a
      href={`/api/v1/jobs/matched/${id}/tailored/pdf`}
      target="_blank"
      rel="noreferrer"
      className="inline-flex items-center gap-1 font-medium text-accent hover:underline"
    >
      View the PDF <ExternalLink className="size-3.5" aria-hidden />
    </a>
  )
}
