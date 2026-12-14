// Putting answers into any application form: text boxes, native and select2 dropdowns, searchable dropdowns
// (react-select and similar: type, then pick the option), radio and checkbox groups, Yes/No buttons, date
// inputs and the resume upload.

import { click, isVisible, leave, setValue, sleep, visibleText, waitFor } from '../workday/dom'
import { HARMLESS_CHECKBOX, parseDate, putFile, timing, type FillResult } from '../workday/fill'
import { pickOption } from '../workday/match'
import { choiceLabel } from '../workday/scan'
import { CONTROL_ATTR, pressed } from './scan'
import type { ResolvedField, ResumeFile, ScannedField } from '../types'

export async function fillGeneric(
  _container: HTMLElement,
  field: ScannedField,
  answer: ResolvedField,
  resume: () => Promise<ResumeFile | null>,
  doc: Document = document,
): Promise<FillResult> {
  const controls = controlsOf(doc, field.ref)
  const first = controls[0]
  if (!first) return { ok: false, note: 'The question moved; scan again' }

  switch (field.kind) {
    case 'text':
    case 'textarea':
      return typeInto(first as HTMLInputElement, answer.text ?? '')
    case 'date':
      return fillDate(first as HTMLInputElement, answer.text ?? '')
    case 'select':
      return fillSelect(first as HTMLSelectElement, answer.text ?? '')
    case 'combobox':
    case 'multiselect':
      return answer.choices?.length
        ? fillComboboxAll(first as HTMLInputElement, answer.choices, doc)
        : fillComboboxFirst(first as HTMLInputElement, [answer.text ?? '', ...(answer.alternates ?? [])], doc)
    case 'radio':
      return field.inputType === 'buttons'
        ? pressButton(controls, answer.text ?? '')
        : pickRadio(controls as HTMLInputElement[], answer.text ?? '')
    case 'checkbox':
      return tickBoxes(
        controls as HTMLInputElement[],
        field.label,
        answer.choices?.length ? answer.choices : answer.text ? [answer.text] : [],
      )
    case 'file': {
      const file = await resume()
      return file ? putFile(first as HTMLInputElement, file) : { ok: false, note: 'Could not download your resume' }
    }
  }
}

export function controlsOf(doc: Document, ref: string): HTMLElement[] {
  return [...doc.querySelectorAll<HTMLElement>(`[${CONTROL_ATTR}]`)].filter(
    (el) => el.getAttribute(CONTROL_ATTR) === ref,
  )
}

function typeInto(input: HTMLInputElement | HTMLTextAreaElement, text: string): FillResult {
  if (!text) return { ok: false }
  if (input.readOnly || input.disabled) return { ok: false, note: 'This box is locked by the site' }
  setValue(input, text)
  leave(input)
  if (input.value === text) return { ok: true }
  // an autocomplete box (a city picker) may rewrite what was typed
  return input.value ? { ok: true, note: 'The site changed what was typed: check it' } : { ok: false }
}

/** fillDate writes a date input's yyyy-mm-dd, or types the text when the site uses a plain box. */
function fillDate(input: HTMLInputElement, text: string): FillResult {
  const parts = parseDate(text)
  if (!parts) return { ok: false }
  if (input.type !== 'date') return typeInto(input, text)
  if (!parts.month || !parts.day) return { ok: false, note: 'Only the year is known: pick the date' }
  setValue(input, `${parts.year}-${parts.month}-${parts.day}`)
  leave(input)
  return { ok: input.value !== '' }
}

function fillSelect(select: HTMLSelectElement, text: string): FillResult {
  const options = [...select.options].filter((o) => o.value !== '')
  const want = pickOption(
    options.map((o) => o.text.trim()),
    text,
  )
  const index = [...select.options].findIndex((o) => o.value !== '' && o.text.trim() === want)
  if (index < 0) return { ok: false, note: text ? `No option matches “${text}”` : undefined }
  select.selectedIndex = index
  select.dispatchEvent(new Event('input', { bubbles: true }))
  select.dispatchEvent(new Event('change', { bubbles: true }))
  // a select2 box shows its own copy of the choice; the form sends the select's value either way
  return select.classList.contains('select2-hidden-accessible')
    ? { ok: true, note: 'Check the box shows it' }
    : { ok: true }
}

async function fillComboboxFirst(input: HTMLInputElement, answers: string[], doc: Document): Promise<FillResult> {
  for (const a of answers.filter((x) => x.trim())) {
    if (await searchAndPick(input, a, doc)) return { ok: true }
  }
  return { ok: false, note: answers[0] ? `No option matches “${answers[0]}”` : undefined }
}

async function fillComboboxAll(input: HTMLInputElement, answers: string[], doc: Document): Promise<FillResult> {
  let added = 0
  for (const a of answers) if (await searchAndPick(input, a, doc)) added++
  return { ok: added > 0, note: added < answers.length ? `Added ${added} of ${answers.length}` : undefined }
}

/** searchAndPick types into a searchable dropdown and clicks the option that means the answer. */
async function searchAndPick(input: HTMLInputElement, text: string, doc: Document): Promise<boolean> {
  click(input)
  setValue(input, text)
  const options = await waitFor(() => optionsFor(input, doc), timing.searchMs)
  if (!options) {
    setValue(input, '')
    return false
  }
  const want = pickOption(
    options.map((o) => visibleText(o)),
    text,
  )
  const option = options.find((o) => visibleText(o) === want)
  if (!option) {
    setValue(input, '')
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    return false
  }
  click(option)
  await sleep(60)
  leave(input)
  return true
}

/** optionsFor finds the open option list of a searchable dropdown: the one it controls, else any open list. */
function optionsFor(input: HTMLInputElement, doc: Document): HTMLElement[] | null {
  const ids = [
    input.getAttribute('aria-controls'),
    input.getAttribute('aria-owns'),
    input.id ? `react-select-${input.id}-listbox` : null,
  ]
  for (const id of ids) {
    const list = id ? doc.getElementById(id) : null
    const options = list ? [...list.querySelectorAll<HTMLElement>('[role="option"]')].filter(isVisible) : []
    if (options.length) return options
  }
  const any = [
    ...doc.querySelectorAll<HTMLElement>('[role="listbox"] [role="option"], [class*="option" i][id*="option"]'),
  ].filter((o) => isVisible(o) && !o.closest('[data-jobstride-panel]'))
  return any.length ? any : null
}

function pickRadio(inputs: HTMLInputElement[], text: string): FillResult {
  const want = pickOption(
    inputs.map((i) => choiceLabel(i)),
    text,
  )
  const input = inputs.find((i) => choiceLabel(i) === want)
  if (!input) return { ok: false, note: text ? `No option matches “${text}”` : undefined }
  if (!input.checked) click(input)
  return { ok: input.checked }
}

function pressButton(buttons: HTMLElement[], text: string): FillResult {
  const want = pickOption(
    buttons.map((b) => visibleText(b)),
    text,
  )
  const button = buttons.find((b) => visibleText(b) === want)
  if (!button) return { ok: false, note: text ? `No option matches “${text}”` : undefined }
  if (!pressed(button)) click(button)
  return { ok: true }
}

function tickBoxes(inputs: HTMLInputElement[], label: string, choices: string[]): FillResult {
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
