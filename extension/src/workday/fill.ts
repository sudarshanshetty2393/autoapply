// Putting answers into Workday's controls: text boxes, its own dropdowns, searchable multi-selects, radio and
// checkbox groups, split month/day/year dates and the resume upload.

import { fromBase64 } from '../api'
import { click, isVisible, leave, press, setValue, sleep, visibleText, waitFor } from './dom'
import { pickOption } from './match'
import { choiceLabel, closeList, listFor, openList } from './scan'
import { SEL } from './selectors'
import type { ResolvedField, ResumeFile, ScannedField } from '../types'

export interface FillResult {
  ok: boolean
  note?: string
}

/** How long to wait for Workday to show search results or close a list; tests shorten these. */
export const timing = { searchMs: 2500, pickedMs: 1000, listCloseMs: 1000 }

export async function fillField(
  container: HTMLElement,
  field: ScannedField,
  answer: ResolvedField,
  resume: () => Promise<ResumeFile | null>,
  doc: Document = document,
): Promise<FillResult> {
  switch (field.kind) {
    case 'text':
    case 'textarea':
      return fillText(container, answer.text ?? '')
    case 'select':
      return fillDropdown(container, answer.text ?? '', doc)
    case 'combobox':
    case 'multiselect':
      return answer.choices?.length
        ? fillMultiAll(container, answer.choices, doc)
        : fillMultiFirst(container, [answer.text ?? '', ...(answer.alternates ?? [])], doc)
    case 'radio':
      return fillRadio(container, answer.text ?? '')
    case 'checkbox':
      return fillCheckboxes(
        container,
        field.label,
        answer.choices?.length ? answer.choices : answer.text ? [answer.text] : [],
      )
    case 'date':
      return fillDate(container, answer.text ?? '')
    case 'file': {
      const file = await resume()
      return file ? fillFile(container, file) : { ok: false, note: 'Could not download your resume' }
    }
  }
}

function fillText(c: HTMLElement, text: string): FillResult {
  const input = c.querySelector<HTMLInputElement | HTMLTextAreaElement>(
    'textarea, input:not([type="hidden"]):not([type="file"])',
  )
  if (!input || !text) return { ok: false }
  if (input.type === 'password') return { ok: false }
  if (input.readOnly || input.disabled) return { ok: false, note: 'This box is locked by the site' }
  setValue(input, text)
  leave(input)
  return { ok: input.value === text }
}

async function fillDropdown(c: HTMLElement, text: string, doc: Document): Promise<FillResult> {
  if (!text) return { ok: false }

  const native = c.querySelector('select')
  if (native) {
    const option = pickOption(
      [...native.options].map((o) => o.text),
      text,
    )
    const index = [...native.options].findIndex((o) => o.text === option)
    if (index < 0) return { ok: false, note: `No option matches “${text}”` }
    native.selectedIndex = index
    native.dispatchEvent(new Event('change', { bubbles: true }))
    return { ok: true }
  }

  const button = c.querySelector<HTMLElement>(SEL.dropdownButton)
  if (!button) return { ok: false }

  const list = await openList(button, doc)
  if (!list) return { ok: false, note: 'The list did not open' }

  const options = [...list.querySelectorAll<HTMLElement>(SEL.listOption)]
  const want = pickOption(
    options.map((o) => visibleText(o)),
    text,
  )
  const option = options.find((o) => visibleText(o) === want)
  if (!option) {
    await closeList(button, doc)
    return { ok: false, note: `No option matches “${text}”` }
  }

  click(option)
  await waitFor(() => !listFor(button, doc), timing.listCloseMs)
  return { ok: true }
}

/** fillMultiFirst searches a Workday prompt for the first answer it has an option for. */
async function fillMultiFirst(c: HTMLElement, answers: string[], doc: Document): Promise<FillResult> {
  for (const a of answers.filter((x) => x.trim())) {
    if (await searchAndPick(c, a, doc)) return { ok: true }
  }
  return { ok: false, note: answers[0] ? `No option matches “${answers[0]}”` : undefined }
}

/** fillMultiAll adds each answer that the prompt has an option for (skills); the rest are skipped. */
async function fillMultiAll(c: HTMLElement, answers: string[], doc: Document): Promise<FillResult> {
  const have = new Set([...c.querySelectorAll(SEL.selectedItem)].map((s) => visibleText(s).toLowerCase()))
  let added = 0
  for (const a of answers) {
    if (have.has(a.toLowerCase())) continue
    if (await searchAndPick(c, a, doc)) added++
  }
  return {
    ok: added > 0 || have.size > 0,
    note: added < answers.length ? `Added ${added} of ${answers.length}` : undefined,
  }
}

async function searchAndPick(c: HTMLElement, text: string, doc: Document): Promise<boolean> {
  const input = c.querySelector<HTMLInputElement>(SEL.multiselectInput)
  if (!input) return false

  const before = c.querySelectorAll(SEL.selectedItem).length
  setValue(input, text)
  press(input, 'Enter')

  for (let depth = 0; depth < 3; depth++) {
    const options = await waitFor(() => promptOptions(doc), timing.searchMs)
    if (!options) break

    const want = pickOption(
      options.map((o) => optionText(o)),
      text,
    )
    const chosen = options.find((o) => optionText(o) === want) ?? (options.length === 1 ? options[0] : undefined)
    if (!chosen) break

    const leaf =
      chosen.querySelector(SEL.promptLeaf) !== null ||
      !chosen.querySelector('[aria-expanded], svg[data-automation-id*="chevron"]')
    click((chosen.querySelector('input, [role="radio"], [role="checkbox"]') as HTMLElement | null) ?? chosen)
    if (leaf) break
    await sleep(150) // a category opens its own list
  }

  const picked =
    (await waitFor(() => c.querySelectorAll(SEL.selectedItem).length > before || null, timing.pickedMs)) !== null
  if (!picked) {
    setValue(input, '')
    press(input, 'Escape')
  }
  leave(input)
  return picked
}

function promptOptions(doc: Document): HTMLElement[] | null {
  const options = [...doc.querySelectorAll<HTMLElement>(SEL.promptOption)].filter(isVisible)
  if (options.length) return options
  const listOptions = [...doc.querySelectorAll<HTMLElement>(`${SEL.listbox} ${SEL.listOption}`)].filter(isVisible)
  return listOptions.length ? listOptions : null
}

function optionText(o: HTMLElement): string {
  return o.getAttribute('data-automation-label') || visibleText(o)
}

function fillRadio(c: HTMLElement, text: string): FillResult {
  const inputs = [...c.querySelectorAll<HTMLInputElement>('input[type="radio"]')]
  const want = pickOption(
    inputs.map((i) => choiceLabel(i)),
    text,
  )
  const input = inputs.find((i) => choiceLabel(i) === want)
  if (!input) return { ok: false, note: text ? `No option matches “${text}”` : undefined }
  if (!input.checked) click(input)
  return { ok: input.checked }
}

/** A single checkbox is a statement the user makes; only these are ever ticked for them. */
export const HARMLESS_CHECKBOX = /^i (currently|still) work here$|^current(ly)? (job|employer|position)$|^same as /i

function fillCheckboxes(c: HTMLElement, label: string, choices: string[]): FillResult {
  const inputs = [...c.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')]
  if (!choices.length) return { ok: false }
  if (inputs.length === 1 && !HARMLESS_CHECKBOX.test(label.trim())) return { ok: false, note: 'Tick this yourself' }

  let done = 0
  for (const choice of choices) {
    const want = pickOption(
      inputs.map((i) => choiceLabel(i)),
      choice,
    )
    const input = inputs.length === 1 ? inputs[0] : inputs.find((i) => choiceLabel(i) === want)
    if (!input) continue
    if (!input.checked) click(input)
    if (input.checked) done++
  }
  return { ok: done > 0 }
}

/** fillDate types "MM/DD/YYYY", "MM/YYYY" or "YYYY" into Workday's separate month, day and year boxes. */
function fillDate(c: HTMLElement, text: string): FillResult {
  const parts = parseDate(text)
  if (!parts) return { ok: false }

  const month = c.querySelector<HTMLInputElement>(SEL.dateMonth)
  const day = c.querySelector<HTMLInputElement>(SEL.dateDay)
  const year = c.querySelector<HTMLInputElement>(SEL.dateYear)
  if (!year) return fillText(c, text)

  if (month && parts.month) setValue(month, parts.month)
  if (day && parts.day) setValue(day, parts.day)
  setValue(year, parts.year)
  leave(year)

  const missingMonth = month !== null && !parts.month
  const missingDay = day !== null && !parts.day
  return missingMonth || missingDay ? { ok: true, note: 'Only the year is known: add the month' } : { ok: true }
}

export function parseDate(text: string): { month?: string; day?: string; year: string } | null {
  const t = text.trim()
  let m = /^(\d{1,2})\/(\d{1,2})\/(\d{4})$/.exec(t)
  if (m) return { month: m[1]!.padStart(2, '0'), day: m[2]!.padStart(2, '0'), year: m[3]! }
  m = /^(\d{1,2})\/(\d{4})$/.exec(t)
  if (m) return { month: m[1]!.padStart(2, '0'), year: m[2]! }
  m = /^(\d{4})-(\d{2})(?:-(\d{2}))?$/.exec(t)
  if (m) return { month: m[2]!, day: m[3], year: m[1]! }
  m = /^(\d{4})$/.exec(t)
  if (m) return { year: m[1]! }
  return null
}

function fillFile(c: HTMLElement, resume: ResumeFile): FillResult {
  const input = c.querySelector<HTMLInputElement>('input[type="file"]')
  return input ? putFile(input, resume) : { ok: false }
}

/** putFile hands the resume to a file input the way a drop or file picker does. */
export function putFile(input: HTMLInputElement, resume: ResumeFile): FillResult {
  const file = new File([fromBase64(resume.base64)], resume.name, { type: resume.type })
  const transfer = new DataTransfer()
  transfer.items.add(file)
  input.files = transfer.files
  input.dispatchEvent(new Event('input', { bubbles: true }))
  input.dispatchEvent(new Event('change', { bubbles: true }))
  return { ok: (input.files?.length ?? 0) > 0 }
}
