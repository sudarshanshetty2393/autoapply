import { useId } from 'react'

import { ChipInput } from '@/ui/chip-input'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Panel } from '@/ui/panel'

import type { Contact } from './queries'

const FIELDS = [
  { key: 'name', label: 'Name', type: 'text' },
  { key: 'email', label: 'Email', type: 'email' },
  { key: 'phone', label: 'Phone', type: 'tel' },
  { key: 'location', label: 'City', type: 'text' },
] as const

/** The line at the top of the resume. */
export function ContactForm({ value, onChange }: { value: Contact; onChange: (c: Contact) => void }) {
  const id = useId()
  return (
    <Panel className="flex flex-col gap-4 p-4 sm:p-5">
      <h2 className="text-[15px] font-semibold">Contact</h2>
      <div className="grid gap-3 sm:grid-cols-2">
        {FIELDS.map((f) => (
          <Field key={f.key} id={id + f.key} label={f.label}>
            <Input
              id={id + f.key}
              type={f.type}
              maxLength={200}
              value={value[f.key]}
              onChange={(e) => onChange({ ...value, [f.key]: e.target.value })}
            />
          </Field>
        ))}
      </div>
      <Field id={`${id}links`} label="Links" optional>
        <ChipInput
          id={`${id}links`}
          value={value.links}
          onChange={(links) => onChange({ ...value, links })}
          max={6}
          placeholder="github.com/you"
        />
      </Field>
    </Panel>
  )
}
