import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { type ReactNode, useState } from 'react'

import { errorMessage } from '@/api/client'
import { CompanyPicker } from '@/features/companies/company-picker'
import { COMPANY_TYPES } from '@/features/companies/queries'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { ChipInput } from '@/ui/chip-input'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { MultiSegmented } from '@/ui/segmented'
import { Select } from '@/ui/select'
import { Slider } from '@/ui/slider'
import { toast } from '@/ui/toaster'

import { type Draft, toDraft, toRequest, validateDraft } from './draft'
import { CategoryPicker } from './category-picker'
import { APPLY_MODES, FRESHNESS, LOCATION_SUGGESTIONS, UNKNOWN_SALARY, WORK_MODES } from './options'
import { type SearchProfile, useUpdateSearchProfile } from './queries'
import { TargetRolesInput } from './target-roles-input'
import { rebalance, total, WEIGHTS } from './weights'

/** The whole search profile as one form, with a save bar that appears once something changes. */
export function SearchEditor({ profile }: { profile: SearchProfile }) {
  const update = useUpdateSearchProfile()
  const reduce = useReducedMotion()
  const [saved, setSaved] = useState(() => toDraft(profile))
  const [d, setD] = useState<Draft>(saved)
  const [tried, setTried] = useState(false)
  const set = <K extends keyof Draft>(k: K, v: Draft[K]) => setD((prev) => ({ ...prev, [k]: v }))
  const errors = tried ? validateDraft(d) : {}
  const dirty = JSON.stringify(d) !== JSON.stringify(saved)

  const save = () => {
    setTried(true)
    if (Object.keys(validateDraft(d)).length) {
      toast.error('Some fields need fixing', { description: 'They are marked in red.' })
      return
    }
    update.mutate(
      { id: profile.id, body: toRequest(d) },
      {
        onSuccess: (p) => {
          const next = toDraft(p)
          setSaved(next)
          setD(next)
          setTried(false)
          toast.success('Search saved', { description: 'New matches use it from the next run.' })
        },
        onError: (e) => toast.error(errorMessage(e)),
      },
    )
  }

  const freshness = FRESHNESS.some((f) => f.value === d.freshnessDays)
    ? FRESHNESS
    : [...FRESHNESS, { value: d.freshnessDays, label: `Last ${d.freshnessDays} days` }]
  const usedInTiers = (except: 'tier1' | 'tier2' | 'tier3' | 'blocked') =>
    (['tier1', 'tier2', 'tier3', 'blocked'] as const).filter((k) => k !== except).flatMap((k) => d[k])

  return (
    <form
      noValidate
      className="flex flex-col gap-6 pb-20"
      onSubmit={(e) => {
        e.preventDefault()
        save()
      }}
    >
      <Section title="The jobs" description="Titles to match, and words or skills that rule a job out.">
        <Field id="sp-name" label="Name of this search" error={errors.name}>
          <Input id="sp-name" value={d.name} maxLength={60} onChange={(e) => set('name', e.target.value)} />
        </Field>
        <Field
          id="sp-cats"
          label="Job categories"
          hint="Only jobs in these categories are matched."
          error={errors.jobCategories}
          className="sm:col-span-2"
        >
          <CategoryPicker value={d.jobCategories} onChange={(v) => set('jobCategories', v)} />
        </Field>
        <Field id="sp-roles" label="Job titles to look for" error={errors.targetRoles} className="sm:col-span-2">
          <TargetRolesInput
            id="sp-roles"
            value={d.targetRoles}
            onChange={(v) => set('targetRoles', v)}
            categories={d.jobCategories}
            skipWords={d.excludedTitleWords}
            invalid={!!errors.targetRoles}
          />
        </Field>
        <Field
          id="sp-excl"
          label="Skip titles with these words"
          hint="Senior, Lead, Manager…"
          className="sm:col-span-2"
        >
          <ChipInput id="sp-excl" value={d.excludedTitleWords} onChange={(v) => set('excludedTitleWords', v)} />
        </Field>
        <Field id="sp-req" label="Skills a job must mention" hint="Leave empty to allow any." optional>
          <ChipInput
            id="sp-req"
            value={d.requiredSkills}
            onChange={(v) => set('requiredSkills', v)}
            placeholder="Go, Kafka…"
          />
        </Field>
        <Field id="sp-noskill" label="Skip jobs that need" optional>
          <ChipInput
            id="sp-noskill"
            value={d.excludedSkills}
            onChange={(v) => set('excludedSkills', v)}
            placeholder="PHP, Salesforce…"
          />
        </Field>
      </Section>

      <Section title="Where and when" description="Places, work modes, and how fresh a posting must be.">
        <Field id="sp-loc" label="Locations" hint="Empty means anywhere." className="sm:col-span-2">
          <ChipInput
            id="sp-loc"
            value={d.locations}
            onChange={(v) => set('locations', v)}
            suggestions={LOCATION_SUGGESTIONS}
          />
        </Field>
        <Field id="sp-modes" label="Work mode" error={errors.workModes}>
          <MultiSegmented
            label="Work mode"
            value={d.workModes}
            onChange={(v) => set('workModes', v)}
            options={WORK_MODES}
          />
        </Field>
        <Field id="sp-fresh" label="Posted within">
          <Select id="sp-fresh" value={d.freshnessDays} onChange={(v) => set('freshnessDays', v)} options={freshness} />
        </Field>
      </Section>

      <Section
        title="Experience and pay"
        description="Salaries in lakhs per year (LPA). Leave the maximum empty for no cap."
      >
        <Field id="sp-exp" label="Experience the job asks for (years)" error={errors.expMin}>
          <div className="flex items-center gap-2">
            <Input
              id="sp-exp"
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
        <Field id="sp-ctc" label="Salary range (LPA)" error={errors.minCtc ?? errors.maxCtc}>
          <div className="flex items-center gap-2">
            <Input
              id="sp-ctc"
              inputMode="decimal"
              aria-label="Minimum LPA"
              placeholder="Any"
              value={d.minCtc}
              onChange={(e) => set('minCtc', e.target.value)}
            />
            <span className="text-faint">to</span>
            <Input
              inputMode="decimal"
              aria-label="Maximum LPA"
              placeholder="No cap"
              value={d.maxCtc}
              onChange={(e) => set('maxCtc', e.target.value)}
            />
          </div>
        </Field>
        <Field id="sp-unknown" label="When a job hides its salary" className="sm:col-span-2">
          <Select
            id="sp-unknown"
            value={d.unknownSalaryRule}
            onChange={(v) => set('unknownSalaryRule', v)}
            options={UNKNOWN_SALARY}
          />
        </Field>
      </Section>

      <Section
        title="Companies"
        description="Tier 1 companies are matched first and applied to first. Blocked ones are never applied to."
      >
        <Field id="sp-types" label="Kinds of company" hint="None picked means all kinds.">
          <MultiSegmented
            label="Kinds of company"
            value={d.companyTypes}
            onChange={(v) => set('companyTypes', v)}
            options={COMPANY_TYPES}
          />
        </Field>
        {(
          [
            ['tier1', 'Tier 1: dream companies'],
            ['tier2', 'Tier 2'],
            ['tier3', 'Tier 3'],
          ] as const
        ).map(([k, label]) => (
          <Field key={k} id={`sp-${k}`} label={label} optional className="sm:col-span-2">
            <CompanyPicker id={`sp-${k}`} value={d[k]} onChange={(v) => set(k, v)} exclude={usedInTiers(k)} />
          </Field>
        ))}
        <Field id="sp-blocked" label="Never apply to" optional className="sm:col-span-2">
          <CompanyPicker
            id="sp-blocked"
            value={d.blocked}
            onChange={(v) => set('blocked', v)}
            exclude={usedInTiers('blocked')}
            tone="bad"
          />
        </Field>
      </Section>

      <Section
        title="Scoring"
        description="Each match gets a score out of 100. These weights decide what counts most; they always add up to 100."
      >
        <div className="flex flex-col gap-5 sm:col-span-2">
          <div className="flex h-3 overflow-hidden rounded-full bg-raised" aria-hidden>
            {WEIGHTS.map((w) => (
              <motion.div
                key={w.key}
                className="h-full first:rounded-l-full last:rounded-r-full"
                style={{ background: w.color }}
                animate={{ width: `${d.weights[w.key]}%` }}
                transition={reduce ? { duration: 0 } : { type: 'spring', stiffness: 260, damping: 30 }}
              />
            ))}
          </div>
          <div className="grid gap-x-8 gap-y-5 sm:grid-cols-2">
            {WEIGHTS.map((w) => (
              <div key={w.key} className="flex flex-col gap-2">
                <div className="flex items-baseline justify-between gap-3">
                  <span className="flex items-center gap-2 text-sm font-medium">
                    <span className="size-2.5 rounded-full" style={{ background: w.color }} aria-hidden />
                    {w.label}
                  </span>
                  <span className="font-mono text-sm tabular-nums">{d.weights[w.key]}</span>
                </div>
                <Slider
                  label={w.label}
                  value={d.weights[w.key]}
                  onChange={(v) => set('weights', rebalance(d.weights, w.key, v))}
                />
                <span className="text-xs text-faint">{w.hint}</span>
              </div>
            ))}
          </div>
          {errors.weights ? (
            <p className="text-[13px] text-bad">
              {errors.weights} (now {total(d.weights)}).
            </p>
          ) : null}
        </div>
        <ScoreField
          label="Lowest score that counts as a match"
          hint="Jobs below it are skipped."
          value={d.minMatchScore}
          onChange={(v) => set('minMatchScore', v)}
        />
      </Section>

      <Section title="Applying" description="What happens to a match once it is found.">
        <fieldset className="grid gap-3 sm:col-span-2 sm:grid-cols-3">
          <legend className="sr-only">How matches are applied to</legend>
          {APPLY_MODES.map((m) => (
            <label
              key={m.value}
              className={cn(
                'flex cursor-pointer flex-col gap-1 rounded-xl border p-4 transition-colors has-focus-visible:ring-2 has-focus-visible:ring-accent/40',
                d.applyMode === m.value ? 'border-accent bg-accent-soft' : 'border-line hover:border-line-strong',
              )}
            >
              <input
                type="radio"
                name="applyMode"
                value={m.value}
                checked={d.applyMode === m.value}
                onChange={() => set('applyMode', m.value)}
                className="sr-only"
              />
              <span className="text-sm font-medium">{m.label}</span>
              <span className="text-xs text-muted">{m.hint}</span>
            </label>
          ))}
        </fieldset>
        <AnimatePresence initial={false}>
          {d.applyMode === 'AUTO_ABOVE_SCORE' ? (
            <motion.div
              initial={reduce ? false : { opacity: 0, height: 0 }}
              animate={{ opacity: 1, height: 'auto' }}
              exit={reduce ? undefined : { opacity: 0, height: 0 }}
              className="overflow-hidden sm:col-span-2"
            >
              <ScoreField
                label="Apply without asking at or above"
                hint="Matches below it wait for your review."
                value={d.autoApplyMinScore}
                onChange={(v) => set('autoApplyMinScore', v)}
              />
            </motion.div>
          ) : null}
        </AnimatePresence>
      </Section>

      <AnimatePresence>
        {dirty ? (
          <motion.div
            initial={reduce ? false : { y: 80, opacity: 0 }}
            animate={{ y: 0, opacity: 1 }}
            exit={reduce ? undefined : { y: 80, opacity: 0 }}
            transition={{ type: 'spring', stiffness: 380, damping: 34 }}
            className="fixed inset-x-3 bottom-[calc(76px+env(safe-area-inset-bottom))] z-30 mx-auto flex max-w-xl items-center gap-3 rounded-2xl border border-line bg-overlay/95 px-4 py-3 shadow-panel backdrop-blur-xl lg:bottom-6 lg:left-[calc(248px+12px)]"
          >
            <span className="flex-1 text-sm">Unsaved changes</span>
            <Button variant="ghost" size="sm" onClick={() => (setD(saved), setTried(false))}>
              Undo
            </Button>
            <Button type="submit" variant="primary" size="sm" loading={update.isPending}>
              Save search
            </Button>
          </motion.div>
        ) : null}
      </AnimatePresence>
    </form>
  )
}

function Section({ title, description, children }: { title: string; description: string; children: ReactNode }) {
  return (
    <Panel>
      <PanelHeader title={title} description={description} />
      <div className="grid gap-5 p-5 sm:grid-cols-2">{children}</div>
    </Panel>
  )
}

function ScoreField({
  label,
  hint,
  value,
  onChange,
}: {
  label: string
  hint: string
  value: number
  onChange: (v: number) => void
}) {
  return (
    <div className="flex flex-col gap-2 sm:col-span-2">
      <div className="flex items-baseline justify-between gap-3">
        <span className="text-sm font-medium">{label}</span>
        <span className="font-mono text-sm tabular-nums">{value}</span>
      </div>
      <Slider label={label} value={value} onChange={onChange} />
      <span className="text-xs text-faint">{hint}</span>
    </div>
  )
}
