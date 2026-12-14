import { useQuery } from '@tanstack/react-query'
import { ChevronDown, Plus, X } from 'lucide-react'
import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { type ReactNode, useState } from 'react'

import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { Checkbox } from '@/ui/checkbox'
import { ChipInput } from '@/ui/chip-input'
import { Field, Label } from '@/ui/field'
import { Input } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { MultiSegmented, Segmented } from '@/ui/segmented'

import { CategoryPicker } from './category-picker'
import { type Draft, withBand, withYears } from './draft'
import { EXPERIENCE_BANDS, MAX_EXPERIENCE_YEARS, MAX_LIST_ITEMS, WORK_MODES } from './options'
import { cityKeys, countryCodes, INDIA, REMOTE_INDIA, withCities, withCountries, withIndia, withRemote } from './places'
import { searchOptionsQuery } from './queries'
import { TargetRolesInput } from './target-roles-input'

type Errors = Partial<Record<keyof Draft, string>>

/**
 * The four questions every search answers (kind of work, experience, places, minimum salary), shared by
 * onboarding and the search editor. `boxed` shows each as a panel; otherwise as plain sections.
 */
export function SearchQuestions({
  d,
  onChange,
  errors,
  resumeYears,
  boxed,
  idPrefix = 'sq',
}: {
  d: Draft
  onChange: (d: Draft) => void
  errors: Errors
  /** full-time years read from the default resume, shown as a note under the bands */
  resumeYears?: number | null
  boxed?: boolean
  idPrefix?: string
}) {
  return (
    <>
      <Question
        boxed={boxed}
        title="What kind of work?"
        description="Each category already covers its usual job titles, like Software Engineer, SDE or Developer for Backend."
      >
        <CategoryPicker value={d.jobCategories} onChange={(v) => onChange({ ...d, jobCategories: v })} />
        <ErrorLine error={errors.jobCategories} />
      </Question>

      <Question
        boxed={boxed}
        title="Your experience"
        description="Jobs are matched to your level, so a fresher never sees Senior, Lead or Manager roles."
      >
        <ExperienceField d={d} onChange={onChange} resumeYears={resumeYears} idPrefix={idPrefix} />
      </Question>

      <Question boxed={boxed} title="Where can you work?" description="Pick as many as you like.">
        <PlacesField id={`${idPrefix}-places`} value={d.places} onChange={(v) => onChange({ ...d, places: v })} />
        <Field id={`${idPrefix}-modes`} label="Work mode" error={errors.workModes}>
          <MultiSegmented
            label="Work mode"
            value={d.workModes}
            onChange={(v) => onChange({ ...d, workModes: v })}
            options={WORK_MODES}
          />
        </Field>
      </Question>

      <Question
        boxed={boxed}
        title="Minimum salary (LPA)"
        description="In lakhs per year. Jobs that pay less are skipped; leave it empty for any salary."
      >
        <Field
          id={`${idPrefix}-minctc`}
          label={<span className="sr-only">Minimum salary (LPA)</span>}
          error={errors.minCtc}
        >
          <Input
            id={`${idPrefix}-minctc`}
            inputMode="decimal"
            placeholder="Any"
            value={d.minCtc}
            onChange={(e) => onChange({ ...d, minCtc: e.target.value })}
            className="max-w-40"
          />
        </Field>
      </Question>
    </>
  )
}

function Question({
  boxed,
  title,
  description,
  children,
}: {
  boxed?: boolean
  title: string
  description: string
  children: ReactNode
}) {
  if (boxed) {
    return (
      <Panel>
        <PanelHeader title={title} description={description} />
        <div className="flex flex-col gap-5 p-5">{children}</div>
      </Panel>
    )
  }
  return (
    <section className="flex flex-col gap-4">
      <div className="flex flex-col gap-1">
        <h3 className="text-[15px] font-semibold">{title}</h3>
        <p className="text-[13px] text-muted">{description}</p>
      </div>
      {children}
    </section>
  )
}

function ErrorLine({ error }: { error?: string }) {
  return error ? (
    <p role="alert" className="text-[13px] text-bad">
      {error}
    </p>
  ) : null
}

const formatYears = (y: number) => `${Number.isInteger(y) ? y : y.toFixed(1)} year${y === 1 ? '' : 's'}`

/** The experience bands and the internships box; a range set by hand shows as a note instead of a band. */
export function ExperienceField({
  d,
  onChange,
  resumeYears,
  idPrefix,
}: {
  d: Draft
  onChange: (d: Draft) => void
  resumeYears?: number | null
  idPrefix: string
}) {
  return (
    <div className="flex flex-col gap-3">
      <Segmented
        label="Your experience"
        value={d.band}
        onChange={(b) => onChange(withBand(d, b))}
        options={EXPERIENCE_BANDS}
        className="self-start"
      />
      {resumeYears != null ? (
        <p className="text-[13px] text-muted">From your resume: {formatYears(resumeYears)}</p>
      ) : null}
      {!d.band ? (
        <p className="text-[13px] text-muted">
          Your own range: {d.expMin || '?'} to {d.expMax || '?'} years. Change it under More options, or pick a level
          above.
        </p>
      ) : null}
      <div className="flex items-center gap-2.5">
        <Checkbox
          id={`${idPrefix}-intern`}
          checked={d.includeInternships}
          onCheckedChange={(v) => onChange({ ...d, includeInternships: v === true })}
        />
        <Label htmlFor={`${idPrefix}-intern`} className="cursor-pointer">
          Include internships
        </Label>
      </div>
    </div>
  )
}

/** Years of experience typed by hand; doing so leaves the band (and picking a band fills these in). */
export function YearsRangeField({
  id,
  d,
  onChange,
  error,
}: {
  id: string
  d: Draft
  onChange: (d: Draft) => void
  error?: string
}) {
  return (
    <Field
      id={id}
      label="Your own experience range (years)"
      hint={`Picking a level fills these in. Typing your own range (up to ${MAX_EXPERIENCE_YEARS}) replaces the level.`}
      error={error}
    >
      <div className="flex items-center gap-2">
        <Input
          id={id}
          inputMode="numeric"
          aria-label="Minimum years"
          value={d.expMin}
          onChange={(e) => onChange(withYears(d, e.target.value, d.expMax))}
        />
        <span className="text-faint">to</span>
        <Input
          inputMode="numeric"
          aria-label="Maximum years"
          value={d.expMax}
          onChange={(e) => onChange(withYears(d, d.expMin, e.target.value))}
        />
      </div>
    </Field>
  )
}

/** Extra titles to include and words that rule a title out; both optional. */
export function TitleFields({
  idPrefix,
  d,
  onChange,
  className,
}: {
  idPrefix: string
  d: Draft
  onChange: (d: Draft) => void
  className?: string
}) {
  return (
    <>
      <Field
        id={`${idPrefix}-roles`}
        label="Also include these titles"
        hint="Only for titles your categories don't already cover."
        optional
        className={className}
      >
        <TargetRolesInput
          id={`${idPrefix}-roles`}
          value={d.targetRoles}
          onChange={(v) => onChange({ ...d, targetRoles: v })}
          categories={d.jobCategories}
          skipWords={d.excludedTitleWords}
        />
      </Field>
      <Field
        id={`${idPrefix}-excl`}
        label="Never show titles with"
        hint="e.g. Sales, Intern, Night shift"
        optional
        className={className}
      >
        <ChipInput
          id={`${idPrefix}-excl`}
          value={d.excludedTitleWords}
          onChange={(v) => onChange({ ...d, excludedTitleWords: v })}
          max={MAX_LIST_ITEMS}
        />
      </Field>
    </>
  )
}

/** Where a search looks: anywhere in India or only some cities, remote jobs open to India, countries abroad. */
export function PlacesField({ id, value, onChange }: { id: string; value: string[]; onChange: (v: string[]) => void }) {
  const options = useQuery(searchOptionsQuery)
  const cities = cityKeys(value)
  const countries = countryCodes(value)
  const india = value.includes(INDIA)
  // a ticked box with nothing picked yet stays open until it is unticked
  const [pickCities, setPickCities] = useState(cities.length > 0)
  const [pickCountries, setPickCountries] = useState(countries.length > 0)
  const citiesOn = !india && (pickCities || cities.length > 0)
  const countriesOn = pickCountries || countries.length > 0

  const cityOptions = (options.data?.cities ?? []).map((c) => ({ value: c.key, label: c.name, hint: c.state }))
  const countryOptions = (options.data?.countries ?? [])
    .filter((c) => c.code !== 'IN')
    .map((c) => ({ value: c.code, label: c.name }))

  return (
    <div className="flex flex-col gap-2.5">
      <Choice
        id={`${id}-india`}
        label="Anywhere in India"
        checked={india}
        onCheckedChange={(on) => {
          if (on) setPickCities(false)
          onChange(withIndia(value, on))
        }}
      />
      <Choice
        id={`${id}-cities`}
        label="Only these Indian cities"
        hint={india ? 'Turns off “Anywhere in India”.' : undefined}
        checked={citiesOn}
        onCheckedChange={(on) => {
          setPickCities(on)
          onChange(on ? withIndia(value, false) : withCities(value, []))
        }}
      >
        {citiesOn ? (
          <>
            <OptionPicker
              id={`${id}-city`}
              label="Indian cities"
              placeholder="Type a city, e.g. Pune"
              options={cityOptions}
              value={cities}
              onChange={(keys) => onChange(withCities(value, keys))}
            />
            {cities.length === 0 ? <p className="text-xs text-amber">Pick at least one city.</p> : null}
          </>
        ) : null}
      </Choice>
      <Choice
        id={`${id}-remote`}
        label="Remote jobs open to India"
        hint="Only remote jobs that hire from India — not ‘Remote – US only’."
        checked={value.includes(REMOTE_INDIA)}
        onCheckedChange={(on) => onChange(withRemote(value, on))}
      />
      <Choice
        id={`${id}-abroad`}
        label="Outside India"
        hint="We show whether each job mentions visa sponsorship."
        checked={countriesOn}
        onCheckedChange={(on) => {
          setPickCountries(on)
          if (!on) onChange(withCountries(value, []))
        }}
      >
        {countriesOn ? (
          <OptionPicker
            id={`${id}-country`}
            label="Countries"
            placeholder="Type a country, e.g. Singapore"
            options={countryOptions}
            value={countries}
            onChange={(codes) => onChange(withCountries(value, codes))}
          />
        ) : null}
      </Choice>
      {value.length === 0 ? (
        <p className="text-[13px] text-muted">Nothing picked, so jobs anywhere in the world are matched.</p>
      ) : null}
    </div>
  )
}

function Choice({
  id,
  label,
  hint,
  checked,
  onCheckedChange,
  children,
}: {
  id: string
  label: string
  hint?: string
  checked: boolean
  onCheckedChange: (on: boolean) => void
  children?: ReactNode
}) {
  return (
    <div
      className={cn(
        'flex flex-col gap-3 rounded-xl border px-3.5 py-3 transition-colors',
        checked ? 'border-accent/50 bg-accent-soft/40' : 'border-line',
      )}
    >
      <div className="flex items-start gap-3">
        <Checkbox
          id={id}
          checked={checked}
          onCheckedChange={(v) => onCheckedChange(v === true)}
          aria-describedby={hint ? `${id}-hint` : undefined}
          className="mt-px"
        />
        <div className="flex flex-col gap-0.5">
          <Label htmlFor={id} className="cursor-pointer text-sm">
            {label}
          </Label>
          {hint ? (
            <p id={`${id}-hint`} className="text-xs text-muted">
              {hint}
            </p>
          ) : null}
        </div>
      </div>
      {children}
    </div>
  )
}

/** Pick several items from a fixed list by typing; the first few show as one-tap chips before anything is typed. */
function OptionPicker({
  id,
  label,
  placeholder,
  options,
  value,
  onChange,
}: {
  id: string
  label: string
  placeholder: string
  options: { value: string; label: string; hint?: string }[]
  value: string[]
  onChange: (v: string[]) => void
}) {
  const [q, setQ] = useState('')
  const byValue = new Map(options.map((o) => [o.value, o]))
  const query = q.trim().toLowerCase()
  const found = options
    .filter((o) => !value.includes(o.value) && (!query || o.label.toLowerCase().includes(query)))
    .slice(0, 8)
  const full = value.length >= MAX_LIST_ITEMS
  const add = (v: string) => {
    if (!full) onChange([...value, v])
    setQ('')
  }

  return (
    <div className="flex flex-col gap-2 pl-[30px]">
      <div className="flex min-h-10 flex-wrap items-center gap-1.5 rounded-[10px] border border-line bg-surface px-2 py-1.5 focus-within:border-accent focus-within:ring-3 focus-within:ring-accent/20 hover:border-line-strong">
        {value.map((v) => {
          const name = byValue.get(v)?.label ?? v
          return (
            <span key={v} className="inline-flex items-center gap-1 rounded-md bg-raised py-0.5 pr-1 pl-2 text-[13px]">
              {name}
              <button
                type="button"
                onClick={() => onChange(value.filter((x) => x !== v))}
                className="rounded p-0.5 text-muted hover:bg-overlay hover:text-fg"
                aria-label={`Remove ${name}`}
              >
                <X className="size-3" />
              </button>
            </span>
          )
        })}
        <input
          id={id}
          aria-label={label}
          value={q}
          onChange={(e) => setQ(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && query && found[0]) {
              e.preventDefault()
              add(found[0].value)
            } else if (e.key === 'Backspace' && !q && value.length) {
              onChange(value.slice(0, -1))
            }
          }}
          placeholder={value.length ? '' : placeholder}
          className="h-7 min-w-36 flex-1 bg-transparent px-1 text-sm text-fg outline-none placeholder:text-faint"
        />
      </div>
      {found.length && !full ? (
        <div className="flex flex-wrap gap-1.5" aria-label={`Suggested ${label.toLowerCase()}`}>
          {found.map((o) => (
            <button
              key={o.value}
              type="button"
              onClick={() => add(o.value)}
              title={o.hint}
              className="inline-flex items-center gap-1 rounded-md border border-dashed border-line px-2 py-0.5 text-[12.5px] text-muted transition-colors hover:border-accent/50 hover:text-fg"
            >
              <Plus className="size-3" aria-hidden /> {o.label}
            </button>
          ))}
        </div>
      ) : query && options.length ? (
        <p className="text-xs text-faint">Nothing called “{q.trim()}” in the list.</p>
      ) : null}
    </div>
  )
}

/** A collapsible block for the settings most people never change. */
export function MoreOptions({
  open,
  onOpenChange,
  hint,
  children,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  hint: string
  children: ReactNode
}) {
  const reduce = useReducedMotion()
  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
        <Button type="button" variant="ghost" size="sm" aria-expanded={open} onClick={() => onOpenChange(!open)}>
          <ChevronDown className={cn('transition-transform', open && 'rotate-180')} aria-hidden /> More options
        </Button>
        {!open ? <span className="text-xs text-faint">{hint}</span> : null}
      </div>
      <AnimatePresence initial={false}>
        {open ? (
          <motion.div
            initial={reduce ? false : { opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: 'auto' }}
            exit={reduce ? undefined : { opacity: 0, height: 0 }}
            className="-m-1 overflow-hidden p-1"
          >
            <div className="flex flex-col gap-6">{children}</div>
          </motion.div>
        ) : null}
      </AnimatePresence>
    </div>
  )
}
