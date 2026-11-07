import { useQuery } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'

import { errorMessage } from '@/api/client'
import {
  type SearchProfile,
  searchProfilesQuery,
  useCreateSearchProfile,
  useUpdateSearchProfile,
} from '@/features/search/queries'
import { ChipInput } from '@/ui/chip-input'
import { ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { MultiSegmented } from '@/ui/segmented'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { APPLY_MODES, FRESHNESS, LOCATION_SUGGESTIONS, UNKNOWN_SALARY, WORK_MODES } from '@/features/search/options'

import { CategoryPicker } from '@/features/search/category-picker'
import { TargetRolesInput } from '@/features/search/target-roles-input'

import { StepActions } from './step-actions'

interface Draft {
  jobCategories: string[]
  targetRoles: string[]
  excludedTitleWords: string[]
  locations: string[]
  workModes: string[]
  minCtc: string
  expMin: string
  expMax: string
  freshness: string
  unknownSalary: string
  applyMode: string
}

const toDraft = (p: SearchProfile): Draft => ({
  jobCategories: p.jobCategories,
  targetRoles: p.targetRoles,
  excludedTitleWords: p.excludedTitleWords,
  locations: p.locations,
  workModes: p.workModes,
  minCtc: p.minCtcLpa ? String(p.minCtcLpa) : '',
  expMin: String(p.experienceMinYears),
  expMax: String(p.experienceMaxYears),
  freshness: String(p.freshnessDays),
  unknownSalary: p.unknownSalaryRule,
  applyMode: p.applyMode,
})

export function SearchStep({ onDone, onBack }: { onDone: () => void; onBack?: () => void }) {
  const list = useQuery(searchProfilesQuery)
  const create = useCreateSearchProfile()
  const creating = useRef(false)
  const profile = list.data?.[0]

  // a first search profile is created with the server's defaults, then edited here
  useEffect(() => {
    if (list.data && list.data.length === 0 && !creating.current) {
      creating.current = true
      create.mutate({ name: 'My search' }, { onError: (err) => toast.error(errorMessage(err)) })
    }
  }, [list.data, create])

  if (list.isError) return <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
  if (!profile) return <Skeleton className="h-96 w-full rounded-panel" />
  return <SearchForm key={profile.id} profile={profile} onDone={onDone} onBack={onBack} />
}

function SearchForm({ profile, onDone, onBack }: { profile: SearchProfile; onDone: () => void; onBack?: () => void }) {
  const update = useUpdateSearchProfile()
  const [d, setD] = useState<Draft>(() => toDraft(profile))
  const set = <K extends keyof Draft>(k: K, v: Draft[K]) => setD((prev) => ({ ...prev, [k]: v }))

  const expMin = Number(d.expMin)
  const expMax = Number(d.expMax)
  const errors = {
    jobCategories: d.jobCategories.length ? undefined : 'Pick at least one category',
    targetRoles: d.targetRoles.length ? undefined : 'Add at least one role',
    locations: d.locations.length ? undefined : 'Add at least one place',
    workModes: d.workModes.length ? undefined : 'Pick at least one',
    exp:
      Number.isNaN(expMin) || Number.isNaN(expMax) || expMin < 0 || expMax < expMin
        ? 'The range needs a minimum no larger than the maximum'
        : undefined,
    minCtc:
      d.minCtc && (Number.isNaN(Number(d.minCtc)) || Number(d.minCtc) < 0) ? 'Enter a number of lakhs' : undefined,
  }
  const invalid = Object.values(errors).some(Boolean)

  const save = () => {
    if (invalid) return
    update.mutate(
      {
        id: profile.id,
        body: {
          jobCategories: d.jobCategories,
          targetRoles: d.targetRoles,
          excludedTitleWords: d.excludedTitleWords,
          locations: d.locations,
          workModes: d.workModes,
          minCtcLpa: d.minCtc ? Number(d.minCtc) : 0,
          experienceMinYears: expMin,
          experienceMaxYears: expMax,
          freshnessDays: Number(d.freshness),
          unknownSalaryRule: d.unknownSalary,
          applyMode: d.applyMode,
        },
      },
      {
        onSuccess: () => {
          toast.success('Search saved', { description: 'Matching starts on the jobs already collected.' })
          onDone()
        },
        onError: (err) => toast.error(errorMessage(err)),
      },
    )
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
      <section className="flex flex-col gap-5">
        <Field
          id="jobCategories"
          label="Job categories"
          hint="Pick the kinds of work you want."
          error={errors.jobCategories}
        >
          <CategoryPicker value={d.jobCategories} onChange={(v) => set('jobCategories', v)} />
        </Field>
        <Field id="targetRoles" label="Job titles to look for" error={errors.targetRoles}>
          <TargetRolesInput
            id="targetRoles"
            value={d.targetRoles}
            onChange={(v) => set('targetRoles', v)}
            categories={d.jobCategories}
            skipWords={d.excludedTitleWords}
            invalid={!!errors.targetRoles}
          />
        </Field>
        <Field id="excluded" label="Skip titles with these words" hint="e.g. Senior, Lead, Manager">
          <ChipInput id="excluded" value={d.excludedTitleWords} onChange={(v) => set('excludedTitleWords', v)} />
        </Field>
        <Field id="locations" label="Where" error={errors.locations}>
          <ChipInput
            id="locations"
            value={d.locations}
            onChange={(v) => set('locations', v)}
            suggestions={LOCATION_SUGGESTIONS}
            invalid={!!errors.locations}
          />
        </Field>
        <Field id="workModes" label="Work mode" error={errors.workModes}>
          <MultiSegmented
            label="Work mode"
            value={d.workModes}
            onChange={(v) => set('workModes', v)}
            options={WORK_MODES}
          />
        </Field>
      </section>

      <section className="grid gap-5 sm:grid-cols-2">
        <Field id="minCtc" label="Minimum salary (LPA)" hint="0 or empty means any" error={errors.minCtc}>
          <Input
            id="minCtc"
            inputMode="decimal"
            value={d.minCtc}
            onChange={(e) => set('minCtc', e.target.value)}
            placeholder="18"
          />
        </Field>
        <Field id="expMin" label="Experience the job asks for (years)" error={errors.exp}>
          <div className="flex items-center gap-2">
            <Input
              id="expMin"
              inputMode="numeric"
              aria-label="Minimum years"
              value={d.expMin}
              onChange={(e) => set('expMin', e.target.value)}
            />
            <span className="text-faint">to</span>
            <Input
              inputMode="numeric"
              aria-label="Maximum years"
              value={d.expMax}
              onChange={(e) => set('expMax', e.target.value)}
            />
          </div>
        </Field>
        <Field id="freshness" label="Posted within">
          <Select id="freshness" value={d.freshness} onChange={(v) => set('freshness', v)} options={FRESHNESS} />
        </Field>
        <Field id="unknownSalary" label="When a job hides its salary">
          <Select
            id="unknownSalary"
            value={d.unknownSalary}
            onChange={(v) => set('unknownSalary', v)}
            options={UNKNOWN_SALARY}
          />
        </Field>
        <Field id="applyMode" label="How matches are applied to" className="sm:col-span-2">
          <Select id="applyMode" value={d.applyMode} onChange={(v) => set('applyMode', v)} options={APPLY_MODES} />
        </Field>
      </section>

      <StepActions onBack={onBack} loading={update.isPending} disabled={invalid} continueLabel="Save and continue" />
    </form>
  )
}
