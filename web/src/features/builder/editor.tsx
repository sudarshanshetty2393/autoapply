import { ArrowDown, ArrowUp, Plus, Trash2 } from 'lucide-react'
import { type ReactNode, useId, useState } from 'react'

import { Button } from '@/ui/button'
import { ChipInput } from '@/ui/chip-input'
import { Field } from '@/ui/field'
import { Input, Textarea } from '@/ui/input'
import { Panel } from '@/ui/panel'

import { extraIndex, extraKey, withoutExtra } from './sections'
import type { Doc, Extra, Project, Role, School, SkillGroup } from './queries'

const SECTION_LABEL: Record<string, string> = {
  summary: 'Summary',
  experience: 'Experience',
  projects: 'Projects',
  education: 'Education',
  skills: 'Skills',
  certifications: 'Certifications',
  achievements: 'Achievements',
}

/** Moves item i of a list by d (−1 up, +1 down); out-of-range moves leave it as is. */
function move<T>(list: T[], i: number, d: number): T[] {
  const j = i + d
  if (j < 0 || j >= list.length) return list
  const next = [...list]
  next.splice(j, 0, ...next.splice(i, 1))
  return next
}

const set = <T,>(list: T[], i: number, value: T) => list.map((x, k) => (k === i ? value : x))
const drop = <T,>(list: T[], i: number) => list.filter((_, k) => k !== i)

let seq = 0
const nextKey = () => ++seq

/** Stable React keys for a list the user reorders: each key follows its item through moves and removals, so
 * focus and half-typed text stay with the right item. A list replaced from outside (a rewrite) gets fresh keys. */
function useKeys(length: number) {
  const [keys, setKeys] = useState(() => Array.from({ length }, nextKey))
  if (keys.length !== length) setKeys(Array.from({ length }, nextKey))
  return {
    keys,
    add: () => setKeys((k) => [...k, nextKey()]),
    drop: (i: number) => setKeys((k) => drop(k, i)),
    move: (i: number, d: number) => setKeys((k) => move(k, i, d)),
  }
}

/** The whole resume as a form. Every change goes up as a new Doc. */
export function Editor({
  doc,
  order,
  onChange,
  grouped,
}: {
  doc: Doc
  order: string[]
  onChange: (d: Doc) => void
  /** the resume writer: skills may be in named groups, and sections can be the user's own */
  grouped?: boolean
}) {
  const patch = (p: Partial<Doc>) => onChange({ ...doc, ...p })
  const extras = doc.extra ?? []
  const label = (key: string) =>
    doc.titles?.[key] || SECTION_LABEL[key] || extras[extraIndex(key)]?.title || 'New section'

  const sections: Record<string, ReactNode> = {
    summary: (
      <Textarea
        aria-label="Summary"
        rows={3}
        value={doc.summary}
        placeholder="Two or three lines: the work you do and your strongest skills."
        onChange={(e) => patch({ summary: e.target.value })}
      />
    ),
    experience: (
      <Items
        items={doc.experience}
        onChange={(experience) => patch({ experience })}
        blank={{ title: '', company: '', location: '', start: '', end: '', bullets: [''] }}
        add="Add a job"
        name={(r) => r.title || r.company || 'New job'}
        render={(r: Role, up) => (
          <>
            <div className="grid gap-3 sm:grid-cols-2">
              <Text label="Job title" value={r.title} onChange={(title) => up({ ...r, title })} />
              <Text label="Company" value={r.company} onChange={(company) => up({ ...r, company })} />
              <Text label="Location" value={r.location} onChange={(location) => up({ ...r, location })} optional />
              <div className="grid grid-cols-2 gap-3">
                <Text label="From" value={r.start} placeholder="Jun 2023" onChange={(start) => up({ ...r, start })} />
                <Text label="To" value={r.end} placeholder="Present" onChange={(end) => up({ ...r, end })} />
              </div>
            </div>
            <Bullets value={r.bullets} onChange={(bullets) => up({ ...r, bullets })} />
          </>
        )}
      />
    ),
    projects: (
      <Items
        items={doc.projects}
        onChange={(projects) => patch({ projects })}
        blank={{ name: '', tech: [], date: '', bullets: [''] }}
        add="Add a project"
        name={(p) => p.name || 'New project'}
        render={(p: Project, up) => (
          <>
            <div className="grid gap-3 sm:grid-cols-[1fr_9rem]">
              <Text label="Project" value={p.name} onChange={(name) => up({ ...p, name })} />
              <Text label="When" value={p.date} placeholder="2024" onChange={(date) => up({ ...p, date })} optional />
            </div>
            <Chips label="Built with" value={p.tech} onChange={(tech) => up({ ...p, tech })} />
            <Bullets value={p.bullets} onChange={(bullets) => up({ ...p, bullets })} />
          </>
        )}
      />
    ),
    education: (
      <Items
        items={doc.education}
        onChange={(education) => patch({ education })}
        blank={{ degree: '', institution: '', start: '', end: '', grade: '' }}
        add="Add a degree"
        name={(s) => s.degree || s.institution || 'New degree'}
        render={(s: School, up) => (
          <div className="grid gap-3 sm:grid-cols-2">
            <Text label="Degree" value={s.degree} onChange={(degree) => up({ ...s, degree })} />
            <Text
              label="College or school"
              value={s.institution}
              onChange={(institution) => up({ ...s, institution })}
            />
            <div className="grid grid-cols-2 gap-3">
              <Text label="From" value={s.start} placeholder="2020" onChange={(start) => up({ ...s, start })} />
              <Text label="To" value={s.end} placeholder="2024" onChange={(end) => up({ ...s, end })} />
            </div>
            <Text
              label="Grade"
              value={s.grade}
              placeholder="CGPA 8.4"
              onChange={(grade) => up({ ...s, grade })}
              optional
            />
          </div>
        )}
      />
    ),
    skills:
      grouped && doc.skillGroups?.length ? (
        <SkillGroups
          groups={doc.skillGroups}
          onChange={(skillGroups) => patch({ skillGroups, skills: skillGroups.flatMap((g) => g.skills) })}
        />
      ) : (
        <div className="flex flex-col gap-3">
          <Chips label="Skills" hideLabel value={doc.skills} onChange={(skills) => patch({ skills })} max={40} />
          {grouped && doc.skills.length ? (
            <Button
              variant="ghost"
              size="sm"
              className="self-start"
              onClick={() => patch({ skillGroups: [{ label: 'Skills', skills: doc.skills }] })}
            >
              <Plus /> Sort them into groups
            </Button>
          ) : null}
        </div>
      ),
    certifications: (
      <Bullets
        value={doc.certifications}
        onChange={(certifications) => patch({ certifications })}
        label="certification"
      />
    ),
    achievements: (
      <Bullets value={doc.achievements} onChange={(achievements) => patch({ achievements })} label="achievement" />
    ),
  }
  extras.forEach((e, i) => {
    sections[extraKey(i)] = (
      <ExtraSection
        value={e}
        onChange={(v) => patch({ extra: set(extras, i, v) })}
        onRemove={() => patch({ extra: drop(extras, i), sections: withoutExtra(order, i) })}
      />
    )
  })

  return (
    <div className="flex flex-col gap-4">
      {order.map((key, i) => (
        <Panel key={key} className="flex flex-col gap-4 p-4 sm:p-5">
          <div className="flex items-center gap-2">
            <h2 className="flex-1 text-[15px] font-semibold">{label(key)}</h2>
            <MoveButtons
              label={label(key)}
              first={i === 0}
              last={i === order.length - 1}
              onMove={(d) => patch({ sections: move(order, i, d) })}
            />
          </div>
          {sections[key]}
        </Panel>
      ))}
      {grouped ? (
        <Button
          className="self-start"
          onClick={() =>
            patch({
              extra: [...extras, { title: '', text: [], items: [''] }],
              sections: [...order, extraKey(extras.length)],
            })
          }
        >
          <Plus /> Add your own section
        </Button>
      ) : null}
    </div>
  )
}

function ExtraSection({
  value: e,
  onChange,
  onRemove,
}: {
  value: Extra
  onChange: (v: Extra) => void
  onRemove: () => void
}) {
  const text = useId()
  return (
    <>
      <Text label="Section title" value={e.title} onChange={(title) => onChange({ ...e, title })} />
      <Field id={text} label="Text" optional>
        <Textarea
          id={text}
          rows={2}
          value={e.text.join('\n')}
          onChange={(ev) => onChange({ ...e, text: ev.target.value ? ev.target.value.split('\n') : [] })}
        />
      </Field>
      <Bullets value={e.items} onChange={(items) => onChange({ ...e, items })} />
      <Button variant="ghost" size="sm" className="self-start text-muted" onClick={onRemove}>
        <Trash2 /> Remove this section
      </Button>
    </>
  )
}

function SkillGroups({ groups, onChange }: { groups: SkillGroup[]; onChange: (g: SkillGroup[]) => void }) {
  return (
    <Items
      items={groups}
      onChange={onChange}
      blank={{ label: '', skills: [] }}
      add="Add a group"
      name={(g) => g.label || 'New group'}
      render={(g, up) => (
        <div className="grid gap-3 sm:grid-cols-[10rem_1fr]">
          <Text label="Group" value={g.label} placeholder="Languages" onChange={(l) => up({ ...g, label: l })} />
          <Chips label="Skills" value={g.skills} onChange={(skills) => up({ ...g, skills })} max={40} />
        </div>
      )}
    />
  )
}

/** A list of jobs, projects or degrees, each in its own card with move and remove. */
function Items<T>({
  items,
  onChange,
  blank,
  add,
  name,
  render,
}: {
  items: T[]
  onChange: (v: T[]) => void
  blank: T
  add: string
  name: (item: T) => string
  render: (item: T, update: (v: T) => void) => ReactNode
}) {
  const k = useKeys(items.length)
  return (
    <div className="flex flex-col gap-3">
      {items.map((item, i) => (
        <div key={k.keys[i] ?? i} className="flex flex-col gap-3 rounded-xl border border-line p-3.5 sm:p-4">
          <div className="flex items-center gap-1">
            <p className="flex-1 truncate text-[13px] font-medium text-muted">{name(item)}</p>
            <MoveButtons
              label={name(item)}
              first={i === 0}
              last={i === items.length - 1}
              onMove={(d) => {
                k.move(i, d)
                onChange(move(items, i, d))
              }}
            />
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label={`Remove ${name(item)}`}
              onClick={() => {
                k.drop(i)
                onChange(drop(items, i))
              }}
            >
              <Trash2 />
            </Button>
          </div>
          {render(item, (v) => onChange(set(items, i, v)))}
        </div>
      ))}
      <Button
        variant="secondary"
        size="sm"
        className="self-start"
        onClick={() => {
          k.add()
          onChange([...items, blank])
        }}
      >
        <Plus /> {add}
      </Button>
    </div>
  )
}

/** Bullet lines: each editable, movable and removable. */
function Bullets({
  value,
  onChange,
  label = 'bullet',
}: {
  value: string[]
  onChange: (v: string[]) => void
  label?: string
}) {
  const k = useKeys(value.length)
  return (
    <div className="flex flex-col gap-2">
      {value.map((b, i) => (
        <div key={k.keys[i] ?? i} className="flex items-start gap-1.5">
          <span aria-hidden className="mt-3 size-1.5 shrink-0 rounded-full bg-faint" />
          <Textarea
            aria-label={`${label} ${i + 1}`}
            rows={b.length > 110 ? 3 : 2}
            className="min-h-0 flex-1 py-2 text-[13.5px]"
            value={b}
            onChange={(e) => onChange(set(value, i, e.target.value))}
          />
          <div className="flex flex-col">
            <MoveButtons
              label={`${label} ${i + 1}`}
              first={i === 0}
              last={i === value.length - 1}
              onMove={(d) => {
                k.move(i, d)
                onChange(move(value, i, d))
              }}
              vertical
            />
          </div>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={`Remove ${label} ${i + 1}`}
            onClick={() => {
              k.drop(i)
              onChange(drop(value, i))
            }}
          >
            <Trash2 />
          </Button>
        </div>
      ))}
      <Button
        variant="ghost"
        size="sm"
        className="self-start"
        onClick={() => {
          k.add()
          onChange([...value, ''])
        }}
      >
        <Plus /> Add {/^[aeiou]/.test(label) ? 'an' : 'a'} {label}
      </Button>
    </div>
  )
}

function MoveButtons({
  label,
  first,
  last,
  onMove,
  vertical,
}: {
  label: string
  first: boolean
  last: boolean
  onMove: (d: number) => void
  vertical?: boolean
}) {
  return (
    <div className={vertical ? 'flex flex-col' : 'flex'}>
      <Button
        variant="ghost"
        size="icon-sm"
        disabled={first}
        aria-label={`Move ${label} up`}
        onClick={() => onMove(-1)}
      >
        <ArrowUp />
      </Button>
      <Button
        variant="ghost"
        size="icon-sm"
        disabled={last}
        aria-label={`Move ${label} down`}
        onClick={() => onMove(1)}
      >
        <ArrowDown />
      </Button>
    </div>
  )
}

function Text({
  label,
  value,
  onChange,
  placeholder,
  optional,
}: {
  label: string
  value: string
  onChange: (v: string) => void
  placeholder?: string
  optional?: boolean
}) {
  const id = useId()
  return (
    <Field id={id} label={label} optional={optional}>
      <Input
        id={id}
        value={value}
        placeholder={placeholder}
        maxLength={200}
        onChange={(e) => onChange(e.target.value)}
      />
    </Field>
  )
}

function Chips({
  label,
  value,
  onChange,
  max = 20,
  hideLabel,
}: {
  label: string
  value: string[]
  onChange: (v: string[]) => void
  max?: number
  hideLabel?: boolean
}) {
  const id = useId()
  const input = <ChipInput id={id} value={value} onChange={onChange} max={max} placeholder="Type and press Enter" />
  return hideLabel ? (
    <div>
      <label htmlFor={id} className="sr-only">
        {label}
      </label>
      {input}
    </div>
  ) : (
    <Field id={id} label={label} optional>
      {input}
    </Field>
  )
}
