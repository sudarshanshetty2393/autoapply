import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { Button } from '@/ui/button'
import { ChipInput } from '@/ui/chip-input'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { Segmented } from '@/ui/segmented'
import { Select } from '@/ui/select'
import { toast } from '@/ui/toaster'

import { COUNTRY_CODES } from './options'
import { EMPTY_PROFILE, type Profile, useSaveProfile } from './queries'
import { type FieldDef, filled, fromValues, type SectionDef, toValues, validate, type Values } from './sections'

const BOOL = [
  { value: 'yes', label: 'Yes' },
  { value: 'no', label: 'No' },
  { value: '', label: 'Not set' },
]

/** One profile section as its own form: edits stay local until Save, which sends only this section. */
export function SectionForm({ section, profile }: { section: SectionDef; profile: Profile | undefined }) {
  const data = (profile?.[section.key] ?? EMPTY_PROFILE[section.key]) as Record<string, unknown>
  const saved = toValues(section, data)
  const save = useSaveProfile()
  const [values, setValues] = useState<Values>(saved)
  const [touched, setTouched] = useState(false)
  const errors = touched ? validate(section, values) : {}
  const dirty = JSON.stringify(values) !== JSON.stringify(saved)
  const { n, of } = filled(section, data)

  const set = (k: string, v: string | string[]) => setValues((prev) => ({ ...prev, [k]: v }))
  const str = (k: string) => (typeof values[k] === 'string' ? (values[k] as string) : '')

  const submit = () => {
    setTouched(true)
    if (Object.keys(validate(section, values)).length) return
    save.mutate(
      { [section.key]: fromValues(section, values) },
      {
        onSuccess: (p) => {
          // take the stored form (trimmed, normalized) so the form is clean again
          setValues(toValues(section, p[section.key] as Record<string, unknown>))
          setTouched(false)
          toast.success(`${section.title} saved`)
        },
        onError: (e) => toast.error(errorMessage(e)),
      },
    )
  }

  const input = (f: FieldDef) => {
    const id = `${section.key}-${f.key}`
    const err = errors[f.key]
    switch (f.kind) {
      case 'bool':
        return (
          <Segmented
            label={f.label}
            value={str(f.key)}
            onChange={(v) => set(f.key, v)}
            options={BOOL}
            className="self-start"
          />
        )
      case 'select':
        return (
          <Select
            id={id}
            value={str(f.key) || undefined}
            onChange={(v) => set(f.key, v)}
            options={f.options ?? []}
            placeholder="Not set"
          />
        )
      case 'chips':
        return (
          <ChipInput
            id={id}
            value={(values[f.key] as string[]) ?? []}
            onChange={(v) => set(f.key, v)}
            placeholder={f.placeholder}
            invalid={!!err}
          />
        )
      case 'phone':
        return (
          <div className="flex gap-2">
            <Select
              value={str(`${f.key}.code`)}
              onChange={(v) => set(`${f.key}.code`, v)}
              options={COUNTRY_CODES}
              className="w-28 shrink-0"
              aria-label="Country code"
            />
            <Input
              id={id}
              inputMode="numeric"
              autoComplete="tel-national"
              aria-invalid={!!err}
              value={str(f.key)}
              onChange={(e) => set(f.key, e.target.value)}
            />
          </div>
        )
      case 'experience':
        return (
          <div className="flex gap-2">
            <Input
              id={id}
              inputMode="numeric"
              placeholder="Years"
              aria-label={`${f.label}, years`}
              aria-invalid={!!errors[`${f.key}.years`]}
              value={str(`${f.key}.years`)}
              onChange={(e) => set(`${f.key}.years`, e.target.value)}
            />
            <Input
              inputMode="numeric"
              placeholder="Months"
              aria-label={`${f.label}, months`}
              aria-invalid={!!errors[`${f.key}.months`]}
              value={str(`${f.key}.months`)}
              onChange={(e) => set(`${f.key}.months`, e.target.value)}
            />
          </div>
        )
      default:
        return (
          <Input
            id={id}
            type={f.kind === 'date' ? 'date' : f.kind === 'email' ? 'email' : f.kind === 'url' ? 'url' : 'text'}
            inputMode={f.kind === 'number' ? 'decimal' : undefined}
            placeholder={f.placeholder}
            aria-invalid={!!err}
            value={str(f.key)}
            onChange={(e) => set(f.key, e.target.value)}
          />
        )
    }
  }

  return (
    <Panel id={section.key} className="scroll-mt-24">
      <PanelHeader
        title={section.title}
        description={section.description}
        action={
          <span className="shrink-0 text-xs text-faint tabular-nums">
            {n}/{of} filled
          </span>
        }
      />
      <form
        noValidate
        className="flex flex-col gap-5 p-5"
        onSubmit={(e) => {
          e.preventDefault()
          submit()
        }}
      >
        <div className="grid gap-5 sm:grid-cols-2">
          {section.fields.map((f) => (
            <Field
              key={f.key}
              id={`${section.key}-${f.key}`}
              label={f.label}
              hint={f.hint}
              error={errors[f.key] ?? errors[`${f.key}.years`] ?? errors[`${f.key}.months`]}
              className={f.wide ? 'sm:col-span-2' : undefined}
            >
              {input(f)}
            </Field>
          ))}
        </div>
        <div className="flex items-center justify-end gap-3 border-t border-line pt-4">
          {dirty ? <span className="text-xs text-amber">Unsaved changes</span> : null}
          {dirty ? (
            <Button variant="ghost" size="sm" onClick={() => (setValues(saved), setTouched(false))}>
              Undo
            </Button>
          ) : null}
          <Button type="submit" variant="primary" size="sm" disabled={!dirty} loading={save.isPending}>
            Save {section.title.toLowerCase()}
          </Button>
        </div>
      </form>
    </Panel>
  )
}
