// Reading the questions on the current Workday step: label, kind, options, whether it's required and what it
// holds already. Each field's container gets a data-jobstride-ref so the filler finds it again.

import { click, isVisible, labelFor, press, sleep, visibleText, waitFor } from './dom'
import { EMPTY_CHOICES, SEL } from './selectors'
import type { FieldKind, ScannedField } from '../types'

export const REF_ATTR = 'data-jobstride-ref'
const MAX_OPTIONS = 300

export interface Scanned {
  field: ScannedField
  container: HTMLElement
}

export function pageRoot(doc: Document = document): HTMLElement {
  for (const el of doc.querySelectorAll<HTMLElement>(SEL.page)) {
    if (isVisible(el) && el.querySelector(SEL.field)) return el
  }
  return doc.body
}

/** scanStep reads every visible question on the step; dropdowns are opened briefly to read their options. */
export async function scanStep(doc: Document = document): Promise<Scanned[]> {
  const root = pageRoot(doc)
  const found: Scanned[] = []
  let n = 0

  for (const container of root.querySelectorAll<HTMLElement>(SEL.field)) {
    if (!isVisible(container) || container.closest('[data-jobstride-panel]')) continue
    // sign-in and account fields are never read or filled
    if (container.closest(SEL.signIn) || container.querySelector(SEL.password)) continue
    // a field inside another field (a date inside a group) is read with its parent
    if (container.parentElement?.closest(SEL.field)) continue

    const kind = kindOf(container)
    if (!kind) continue

    const ref = container.getAttribute(REF_ATTR) || `f${++n}-${Date.now().toString(36)}`
    container.setAttribute(REF_ATTR, ref)

    const field: ScannedField = {
      ref,
      label: labelOf(container),
      section: sectionOf(container, root),
      kind,
      inputType: inputTypeOf(container),
      required: isRequired(container),
      options: [],
      value: '',
    }

    if (kind === 'select') field.options = await readDropdownOptions(container, doc)
    else if (kind === 'radio' || kind === 'checkbox') field.options = choiceLabels(container)
    field.value = currentValue(container, kind)

    found.push({ field: withinLimits(field), container })
  }

  for (const input of root.querySelectorAll<HTMLInputElement>(SEL.fileInput)) {
    const container = (input.closest(SEL.field) as HTMLElement | null) ?? input.parentElement
    if (!container || container.hasAttribute(REF_ATTR)) continue
    const ref = `file${++n}-${Date.now().toString(36)}`
    container.setAttribute(REF_ATTR, ref)
    const uploaded = root.querySelector(SEL.fileUploaded) !== null
    found.push({
      container,
      field: withinLimits({
        ref,
        label: labelOf(container) || 'Resume/CV',
        section: sectionOf(container, root),
        kind: 'file',
        inputType: 'file',
        required: isRequired(container),
        options: [],
        value: uploaded ? 'uploaded' : '',
      }),
    })
  }

  return found
}

/** The server's limits on what it is sent (backend apply.ExtensionField). */
export const LIMITS = { label: 500, section: 120, option: 300, options: 300, value: 2000 }

/**
 * withinLimits shortens a field to what the server accepts. A long question keeps its start and its end, where
 * the actual question usually is ("…Barclays requires… Have you ever been dismissed?").
 */
export function withinLimits(f: ScannedField): ScannedField {
  return {
    ...f,
    label: shorten(f.label, LIMITS.label),
    section: shorten(f.section, LIMITS.section),
    options: f.options.slice(0, LIMITS.options).map((o) => shorten(o, LIMITS.option)),
    value: f.value.slice(0, LIMITS.value),
  }
}

export function shorten(s: string, max: number): string {
  if (s.length <= max) return s
  const gap = ' … '
  const head = Math.floor((max - gap.length) * 0.4)
  const tail = max - gap.length - head
  return s.slice(0, head).trimEnd() + gap + s.slice(s.length - tail).trimStart()
}

export function kindOf(c: HTMLElement): FieldKind | null {
  if (c.querySelector('input[type="file"]')) return 'file'
  if (c.querySelector(SEL.dateAny)) return 'date'
  if (c.querySelector(SEL.multiselect)) return 'multiselect'
  if (c.querySelector(SEL.dropdownButton)) return 'select'
  if (c.querySelector('input[type="radio"]')) return 'radio'
  if (c.querySelector('input[type="checkbox"]')) return 'checkbox'
  if (c.querySelector('textarea')) return 'textarea'
  if (c.querySelector('input:not([type="hidden"])')) return 'text'
  if (c.querySelector('select')) return 'select'
  return null
}

export function labelOf(c: HTMLElement): string {
  const label =
    c.querySelector('legend, label') ??
    (c.getAttribute('aria-labelledby') ? c.ownerDocument.getElementById(c.getAttribute('aria-labelledby')!) : null)
  if (!label) {
    const input = c.querySelector('input, textarea, button')
    return cleanLabel(input?.getAttribute('aria-label') ?? '')
  }
  const copy = label.cloneNode(true) as HTMLElement
  copy.querySelectorAll(SEL.required).forEach((r) => r.remove())
  return cleanLabel(visibleText(copy))
}

function cleanLabel(s: string): string {
  return s
    .replace(/\s*\*+\s*$/, '')
    .replace(/\s+/g, ' ')
    .trim()
}

export function isRequired(c: HTMLElement): boolean {
  if (c.querySelector(SEL.required)) return true
  if (c.querySelector('[aria-required="true"], [required]')) return true
  const label = c.querySelector('legend, label')
  return /\*\s*$/.test(visibleText(label))
}

/** sectionOf names the group a field sits in ("Work Experience 1", "Education 1"), or "". */
export function sectionOf(c: HTMLElement, root: HTMLElement): string {
  for (let el = c.parentElement; el && el !== root.parentElement; el = el.parentElement) {
    const labelledBy = el.getAttribute('role') === 'group' ? el.getAttribute('aria-labelledby') : null
    if (labelledBy) {
      const heading = el.ownerDocument.getElementById(labelledBy)
      if (heading) return visibleText(heading)
    }
    // a heading directly inside a container, before the field, names the group ("Education 1")
    const heading = el.querySelector(':scope > h3, :scope > h4, :scope > h5')
    if (heading && heading.compareDocumentPosition(c) & Node.DOCUMENT_POSITION_FOLLOWING) return visibleText(heading)
    if (el === root) break
  }
  return ''
}

function inputTypeOf(c: HTMLElement): string {
  const input = c.querySelector<HTMLInputElement>('input:not([type="hidden"])')
  return input?.type ?? (c.querySelector('textarea') ? 'textarea' : '')
}

export function choiceLabels(c: HTMLElement): string[] {
  const inputs = c.querySelectorAll<HTMLInputElement>('input[type="radio"], input[type="checkbox"]')
  return [...inputs].map((i) => choiceLabel(i)).filter((t) => t !== '')
}

export function choiceLabel(input: HTMLInputElement): string {
  const byFor = labelFor(input)
  const wrapping = input.closest('label')
  const text = visibleText(byFor ?? wrapping) || input.getAttribute('aria-label') || input.value
  return text.trim()
}

export function currentValue(c: HTMLElement, kind: FieldKind): string {
  switch (kind) {
    case 'text':
    case 'textarea': {
      const el = c.querySelector<HTMLInputElement | HTMLTextAreaElement>('textarea, input:not([type="hidden"])')
      return el?.value.trim() ?? ''
    }
    case 'select': {
      const native = c.querySelector('select')
      if (native) return native.selectedOptions[0]?.textContent?.trim() ?? ''
      const text = visibleText(c.querySelector(SEL.dropdownButton))
      return EMPTY_CHOICES.test(text) ? '' : text
    }
    case 'combobox':
    case 'multiselect':
      return [...c.querySelectorAll(SEL.selectedItem)].map((s) => visibleText(s)).join(', ')
    case 'radio':
    case 'checkbox':
      return [...c.querySelectorAll<HTMLInputElement>('input:checked')].map((i) => choiceLabel(i)).join(', ')
    case 'date':
      return [SEL.dateMonth, SEL.dateDay, SEL.dateYear]
        .map((s) => c.querySelector<HTMLInputElement>(s)?.value.trim() ?? '')
        .filter((v) => v !== '')
        .join('/')
    case 'file':
      return ''
  }
}

/** readDropdownOptions opens a Workday dropdown, reads its options and closes it again. */
export async function readDropdownOptions(c: HTMLElement, doc: Document = document): Promise<string[]> {
  const native = c.querySelector('select')
  if (native) return [...native.options].map((o) => o.text.trim()).filter((t) => !EMPTY_CHOICES.test(t))

  const button = c.querySelector<HTMLElement>(SEL.dropdownButton)
  if (!button) return []

  const list = await openList(button, doc)
  if (!list) return []
  const options = [...list.querySelectorAll(SEL.listOption)]
    .map((o) => visibleText(o))
    .filter((t) => !EMPTY_CHOICES.test(t))
    .slice(0, MAX_OPTIONS)
  await closeList(button, doc)

  return options
}

/** openList clicks a dropdown button and waits for its list, which Workday renders at the end of the page. */
export async function openList(button: HTMLElement, doc: Document = document): Promise<HTMLElement | null> {
  click(button)
  return waitFor(() => listFor(button, doc), 2000)
}

export function listFor(button: HTMLElement, doc: Document = document): HTMLElement | null {
  const owned = button.getAttribute('aria-controls') || button.getAttribute('aria-owns')
  if (owned) {
    const el = doc.getElementById(owned)
    if (isVisible(el) && el.querySelector(SEL.listOption)) return el
  }
  const lists = [...doc.querySelectorAll<HTMLElement>(SEL.listbox)].filter(
    (l) => isVisible(l) && l.querySelector(SEL.listOption),
  )
  return lists.at(-1) ?? null
}

export async function closeList(button: HTMLElement, doc: Document = document): Promise<void> {
  press(button, 'Escape')
  await sleep(30)
  if (listFor(button, doc)) {
    press(doc.activeElement instanceof HTMLElement ? doc.activeElement : button, 'Escape')
    await sleep(30)
  }
}
