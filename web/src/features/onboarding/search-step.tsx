import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { type Resume, resumesQuery } from '@/features/resumes/queries'
import { type Draft, newDraft, toDraft, toStepRequest, validateDraft } from '@/features/search/draft'
import { useBot } from '@/features/bot/use-bot'
import { APPLY_MODES, bandForYears, FRESHNESS, UNKNOWN_SALARY } from '@/features/search/options'
import {
  type SearchProfile,
  type SearchDefaults,
  searchOptionsQuery,
  searchProfilesQuery,
  useCreateSearchProfile,
  useUpdateSearchProfile,
} from '@/features/search/queries'
import { MoreOptions, SearchQuestions, TitleFields, YearsRangeField } from '@/features/search/search-fields'
import { ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { StepActions } from './step-actions'

/** Full-time years the AI read from the default resume (or the first one), if it has read them yet. */
const resumeYears = (resumes: Resume[] | undefined): number | null => {
  const r = resumes?.find((x) => x.isDefault) ?? resumes?.[0]
  return (r?.currentVersion ?? r?.draftVersion)?.focus?.experienceYears ?? null
}

export function SearchStep({ onDone, onBack }: { onDone: () => void; onBack?: () => void }) {
  const list = useQuery(searchProfilesQuery)
  const resumes = useQuery(resumesQuery)
  const options = useQuery(searchOptionsQuery)

  if (list.isError) return <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
  if (options.isError)
    return <ErrorState message={errorMessage(options.error)} onRetry={() => void options.refetch()} />
  // the resume only pre-fills the experience band, so a failed resume load doesn't block the step
  if (list.isPending || resumes.isPending || options.isPending)
    return <Skeleton className="h-96 w-full rounded-panel" />
  const profile = list.data[0]
  return (
    <SearchForm
      key={profile?.id ?? 'new'}
      profile={profile}
      years={resumeYears(resumes.data?.resumes)}
      defaults={options.data.defaults}
      onDone={onDone}
      onBack={onBack}
    />
  )
}

/**
 * The four search questions. Nothing is saved until the button is pressed: then the first search is created, or the
 * existing one updated.
 */
function SearchForm({
  profile,
  years,
  defaults,
  onDone,
  onBack,
}: {
  profile: SearchProfile | undefined
  years: number | null
  defaults: SearchDefaults
  onDone: () => void
  onBack?: () => void
}) {
  const bot = useBot()
  const create = useCreateSearchProfile()
  const update = useUpdateSearchProfile()
  const [d, setD] = useState<Draft>(() =>
    profile ? toDraft(profile) : newDraft(years != null ? bandForYears(years) : undefined, defaults),
  )
  const [tried, setTried] = useState(false)
  const [more, setMore] = useState(false)
  const set = <K extends keyof Draft>(k: K, v: Draft[K]) => setD((prev) => ({ ...prev, [k]: v }))
  const errors = tried ? validateDraft(d) : {}

  const save = () => {
    setTried(true)
    const found = validateDraft(d)
    if (Object.keys(found).length) {
      if (found.expMin) setMore(true)
      return
    }
    const done = {
      onSuccess: () => {
        toast.success('Search saved', { description: 'Matching starts on the jobs already collected.' })
        onDone()
      },
      onError: (err: unknown) => toast.error(errorMessage(err)),
    }
    if (profile) update.mutate({ id: profile.id, body: toStepRequest(d) }, done)
    else create.mutate({ name: d.name, ...toStepRequest(d) }, done)
  }

  return (
    <form
      noValidate
      className="flex flex-col gap-8"
      onSubmit={(e) => {
        e.preventDefault()
        save()
      }}
    >
      <SearchQuestions d={d} onChange={setD} errors={errors} resumeYears={years} idPrefix="ob" />

      <MoreOptions open={more} onOpenChange={setMore} hint="Extra titles, your own years range, how fresh, applying.">
        <section className="grid gap-5 sm:grid-cols-2">
          <TitleFields idPrefix="ob" d={d} onChange={setD} className="sm:col-span-2" />
          <YearsRangeField id="ob-exp" d={d} onChange={setD} error={errors.expMin} />
          <Field id="ob-fresh" label="Posted within">
            <Select
              id="ob-fresh"
              value={d.freshnessDays}
              onChange={(v) => set('freshnessDays', v)}
              options={FRESHNESS}
            />
          </Field>
          <Field id="ob-unknown" label="When a job hides its salary">
            <Select
              id="ob-unknown"
              value={d.unknownSalaryRule}
              onChange={(v) => set('unknownSalaryRule', v)}
              options={UNKNOWN_SALARY}
            />
          </Field>
          {bot ? (
            <Field id="ob-apply" label="How matches are applied to">
              <Select id="ob-apply" value={d.applyMode} onChange={(v) => set('applyMode', v)} options={APPLY_MODES} />
            </Field>
          ) : null}
        </section>
      </MoreOptions>

      <StepActions onBack={onBack} loading={create.isPending || update.isPending} continueLabel="Save and continue" />
    </form>
  )
}
