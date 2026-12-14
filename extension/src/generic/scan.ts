// Reading the questions on any application form (Greenhouse, Lever, Ashby, Keka, career pages). Built on the
// server bot's form scanner, which fills Greenhouse and Lever forms every day, plus what other boards use: Ashby's
// yes/no buttons, searchable dropdowns (react-select and similar), and select2 dropdowns that hide the real select.
// Each question's box gets data-jobstride-ref; its controls get data-jobstride-control with the same ref.

import { isVisible, labelFor, visibleText } from '../workday/dom'
import { REF_ATTR, withinLimits, type Scanned } from '../workday/scan'
import type { FieldKind, ScannedField } from '../types'

export const CONTROL_ATTR = 'data-jobstride-control'

/** Boxes forms put around one question, most specific first. */
const QUESTION_BOX = [
  '.application-question',
  '.field-wrapper',
  '[class*="fieldEntry"]',
  '.form-group',
  'fieldset',
  '[class*="form-field"]',
  '[class*="FormField"]',
  '[class*="question"]',
  '.field',
].join(', ')

const SKIP_TYPES = new Set(['hidden', 'submit', 'button', 'reset', 'image', 'password'])
/** Dialling codes ("+91", "India (+91)") and currency codes ("INR") as dropdown options. */
const DIAL_CODE = /^\+\d{1,4}\b|\(\+\d{1,4}\)/
const CURRENCY_CODE = /^[A-Z]{3}\b/
/** A form with fewer visible questions than this is a search or newsletter box, not an application. */
const MIN_FORM_FIELDS = 3
const CAPTCHA = /captcha|turnstile/i
const YES_NO = /^(yes|no)$/i

/** requiredMark: the box marks its question required with a class (Ashby draws the star with CSS). */
const requiredMark = (box: HTMLElement) =>
  !!box.querySelector('label[class*="required" i], [class*="required" i]:not(input)')
const clean = (t: string) => t.replace(/[*✱]/g, ' ').replace(/\s+/g, ' ').trim()
const marked = (t: string) => /[*✱]/.test(t)

/** Containers that are never part of an application: search boxes, cookie banners, pop-ups, chat widgets. */
const NOT_APPLICATION =
  '[role="search"], [role="dialog"], [aria-modal="true"], [class*="cookie" i], [id*="cookie" i], [class*="consent-banner" i], [class*="chat" i], header, footer, nav'

const visibleFields = (root: ParentNode) =>
  [
    ...root.querySelectorAll<HTMLElement>(
      'input:not([type="hidden"]):not([type="submit"]):not([type="button"]), select, textarea',
    ),
  ].filter(
    (el) =>
      (el.getAttribute('type') === 'file' || isVisible(el as Element | null)) && !el.closest('[data-jobstride-panel]'),
  ).length

/** formRoot is the form with the most visible questions (never a search or newsletter form), or the page. */
export function formRoot(doc: Document): HTMLElement {
  let best: HTMLElement = doc.body
  let most = 0
  for (const form of doc.querySelectorAll<HTMLFormElement>('form')) {
    if (
      form.closest('[data-jobstride-panel]') ||
      form.closest(NOT_APPLICATION) ||
      /search|subscribe|newsletter/i.test(form.getAttribute('action') ?? '')
    )
      continue
    const n = visibleFields(form)
    if (n > most) {
      best = form
      most = n
    }
  }
  return most >= MIN_FORM_FIELDS ? best : doc.body
}

export async function scanGeneric(doc: Document = document): Promise<Scanned[]> {
  const root = formRoot(doc)
  const found: Scanned[] = []
  const groups = new Map<string, Scanned>()
  const usedBoxes = new Set<HTMLElement>()
  const seenYesNo = new Set<HTMLElement>()
  let n = 0
  const nextRef = () => `g${++n}-${Date.now().toString(36)}`

  /** labelBox is the question box whose label names the control; several controls may share it (code + number). */
  const labelBox = (el: HTMLElement): HTMLElement => {
    const box = el.closest<HTMLElement>(QUESTION_BOX)
    return box && root.contains(box) ? box : (el.parentElement ?? el)
  }
  /** boxFor is the element that carries the question's ref and outline: its own box, or its parent when shared. */
  const boxFor = (el: HTMLElement): HTMLElement => {
    const box = labelBox(el)
    if (!usedBoxes.has(box)) return box
    // the box is taken by another question: use the control's own wrapper, or the control itself
    const parent = el.parentElement
    return parent && parent !== box && !usedBoxes.has(parent) ? parent : el
  }

  const add = (field: ScannedField, box: HTMLElement, controls: HTMLElement[]) => {
    // a question found by an earlier scan keeps its ref, so a second look doesn't fill it again
    const earlier = controls.map((c) => c.getAttribute(CONTROL_ATTR)).find(Boolean)
    if (earlier) field.ref = earlier
    usedBoxes.add(box)
    box.setAttribute(REF_ATTR, field.ref)
    for (const c of controls) c.setAttribute(CONTROL_ATTR, field.ref)
    const scanned = { field: withinLimits(field), container: box }
    found.push(scanned)
    return scanned
  }

  for (const el of root.querySelectorAll<HTMLElement>('input, select, textarea, button')) {
    if (el.closest('[data-jobstride-panel]') || el.closest('[class*="autofill"]') || el.closest(NOT_APPLICATION))
      continue

    if (el instanceof HTMLButtonElement) {
      const yesNo = yesNoGroup(el)
      if (!yesNo || seenYesNo.has(yesNo)) continue
      seenYesNo.add(yesNo)
      yesNo.setAttribute(CONTROL_ATTR + '-group', '')
      const buttons = [...yesNo.querySelectorAll<HTMLButtonElement>('button')].filter((b) =>
        YES_NO.test(visibleText(b)),
      )
      const box = boxFor(yesNo)
      const raw = boxLabel(labelBox(yesNo), yesNo)
      add(
        {
          ref: nextRef(),
          label: clean(raw),
          section: '',
          kind: 'radio',
          inputType: 'buttons',
          required: marked(raw) || requiredMark(labelBox(yesNo)),
          options: buttons.map((b) => capitalize(visibleText(b))),
          value: buttons.filter(pressed).map((b) => capitalize(visibleText(b)))[0] ?? '',
        },
        box,
        buttons,
      )
      continue
    }

    const input = el as HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement
    const type = (input.getAttribute('type') || (input as HTMLInputElement).type || '').toLowerCase()
    if (SKIP_TYPES.has(type) || input.disabled || CAPTCHA.test(`${input.name} ${input.id} ${input.className}`)) continue
    if (input.getAttribute('aria-hidden') === 'true' && !(input instanceof HTMLSelectElement)) continue
    if (type !== 'file' && !shown(input)) continue
    // the hidden input behind a pair of Yes/No buttons is answered by the buttons
    if (
      (type === 'radio' || type === 'checkbox') &&
      !isVisible(input as Element | null) &&
      input.closest(QUESTION_BOX)?.querySelector(`[${CONTROL_ATTR}-group]`)
    )
      continue

    if (type === 'radio' || type === 'checkbox') {
      const key = input.name || input.closest('fieldset')?.id || ''
      const existing = key ? groups.get(key) : undefined
      if (existing) {
        existing.field.options.push(optionLabel(input as HTMLInputElement))
        input.setAttribute(CONTROL_ATTR, existing.field.ref)
        if ((input as HTMLInputElement).checked)
          existing.field.value = joinValue(existing.field.value, optionLabel(input as HTMLInputElement))
        if (input.required) existing.field.required = true
        continue
      }
      const group = input.closest<HTMLElement>('fieldset, [role="radiogroup"], [role="group"]')
      const box = group && root.contains(group) && !usedBoxes.has(group) ? boxFor(group) : boxFor(input)
      const raw = groupLabel(input, labelBox(input)) || (type === 'checkbox' ? labelOf(input, labelBox(input)) : '')
      const scanned = add(
        {
          ref: nextRef(),
          label: clean(raw),
          section: sectionOf(input),
          kind: type,
          inputType: type,
          required: input.required || input.getAttribute('aria-required') === 'true' || marked(raw),
          options: [optionLabel(input as HTMLInputElement)],
          value: (input as HTMLInputElement).checked ? optionLabel(input as HTMLInputElement) : '',
        },
        box,
        [input],
      )
      if (key) groups.set(key, scanned)
      continue
    }

    const kind = kindOf(input, type)
    const box = boxFor(input)
    const raw =
      specialLabel(input, kind) ||
      (kind === 'file' ? fileLabel(input as HTMLInputElement, labelBox(input)) : labelOf(input, labelBox(input)))
    if (!clean(raw) && !input.name && !input.id) continue

    add(
      {
        ref: nextRef(),
        label: clean(raw) || humanize(input.name || input.id),
        section: sectionOf(input),
        kind,
        inputType: type || input.tagName.toLowerCase(),
        required:
          input.required ||
          input.getAttribute('aria-required') === 'true' ||
          marked(raw) ||
          requiredMark(labelBox(input)),
        options: input instanceof HTMLSelectElement ? selectOptions(input) : [],
        value: currentValue(input, kind),
      },
      box,
      [input],
    )
  }

  return found
}

/**
 * specialLabel names the small boxes that sit next to a question and share its label: the country code next to a
 * phone number, the currency next to a salary. Without this the phone number would go into the code box.
 */
function specialLabel(el: HTMLElement, kind: FieldKind): string {
  const idName = `${el.id} ${el.getAttribute('name') ?? ''}`
  if (/currency/i.test(idName)) return 'Currency'
  if (el instanceof HTMLSelectElement) {
    const opts = [...el.options].map((o) => o.text.trim()).filter(Boolean)
    const share = (re: RegExp) => opts.length > 5 && opts.filter((o) => re.test(o)).length / opts.length > 0.6
    if (share(DIAL_CODE)) return 'Country Phone Code'
    if (share(CURRENCY_CODE)) return 'Currency'
  }
  if (/country.?code|dial.?code|phone.?code/i.test(idName)) return 'Country Phone Code'
  // a dropdown that shares its question box with a phone number, and with nothing else, is its country picker
  if (kind === 'combobox' || el instanceof HTMLSelectElement) {
    const box = el.closest<HTMLElement>(QUESTION_BOX)
    // a dropdown with a label of its own (Location, Gender) is its own question
    const own = el.id ? [...el.ownerDocument.querySelectorAll('label')].find((l) => l.htmlFor === el.id) : null
    const ownLabel = clean(visibleText(own) || el.getAttribute('aria-label') || '')
    const ownQuestion = ownLabel !== '' && !/phone|country|code|dial|search/i.test(ownLabel)
    if (!ownQuestion && box?.querySelector('input[type="tel"]')) {
      const others = [...box.querySelectorAll<HTMLElement>('input:not([type="hidden"]), select, textarea')].filter(
        (o) => o !== el && !(o instanceof HTMLInputElement && o.type === 'tel') && isVisible(o as Element | null),
      )
      if (others.length === 0) return 'Country Phone Code'
    }
  }
  return ''
}

const hiddenOrError = (el: HTMLElement) => !isVisible(el) || /error|invalid|warning/i.test(el.className)

function kindOf(el: HTMLElement, type: string): FieldKind {
  if (el instanceof HTMLSelectElement) return 'select'
  if (el instanceof HTMLTextAreaElement) return 'textarea'
  if (type === 'file') return 'file'
  if (type === 'date') return 'date'
  if (el.getAttribute('role') === 'combobox' || el.getAttribute('aria-autocomplete') === 'list') return 'combobox'
  return 'text'
}

/** shown: visible, or a select hidden behind a select2 / custom dropdown that still holds the value. */
function shown(el: HTMLElement): boolean {
  const visible: boolean = isVisible(el as Element | null)
  return visible || (el instanceof HTMLSelectElement && el.classList.contains('select2-hidden-accessible'))
}

function labelOf(el: HTMLElement, box: HTMLElement): string {
  const doc = el.ownerDocument
  if (el instanceof HTMLInputElement || el instanceof HTMLSelectElement || el instanceof HTMLTextAreaElement) {
    const byFor = el.id ? [...doc.querySelectorAll('label')].find((l) => l.htmlFor === el.id) : null
    if (byFor && clean(visibleText(byFor))) return visibleText(byFor)
  }
  const by = el.getAttribute('aria-labelledby')
  if (by) {
    const t = by
      .split(/\s+/)
      .map((id) => visibleText(doc.getElementById(id)))
      .join(' ')
    if (clean(t)) return t
  }
  const q = el.closest('.application-question')
  const lever = q?.querySelector('.application-label, .text')
  if (lever && clean(visibleText(lever))) return visibleText(lever)
  const wrapping = el.closest('label')
  if (wrapping && clean(visibleText(wrapping))) return visibleText(wrapping)
  return boxLabel(box, el) || el.getAttribute('aria-label') || el.getAttribute('placeholder') || ''
}

/** boxLabel is the label a question's box shows (its label, legend or label-like element). */
function boxLabel(box: HTMLElement, control: HTMLElement): string {
  for (const cand of box.querySelectorAll<HTMLElement>(
    'label, legend, .application-label, [class*="label" i], [class*="title" i]',
  )) {
    if (cand.contains(control) && cand.querySelector('input, select, textarea')) continue
    if (cand.closest('[data-jobstride-panel]') || hiddenOrError(cand)) continue
    const t = clean(visibleText(cand))
    if (t) return visibleText(cand)
  }
  return ''
}

function groupLabel(el: HTMLElement, box: HTMLElement): string {
  const fs = el.closest('fieldset')
  const legend = fs?.querySelector('legend')
  if (legend && clean(visibleText(legend))) return visibleText(legend)
  const q = el.closest('.application-question')?.querySelector('.application-label')
  if (q) return visibleText(q)
  const g = el.closest('[role="radiogroup"], [role="group"]')
  const by = g?.getAttribute('aria-labelledby')
  if (by) return visibleText(el.ownerDocument.getElementById(by))
  // a box label that isn't one of the options
  for (const cand of box.querySelectorAll<HTMLElement>('label, legend, [class*="label" i]')) {
    if (cand.querySelector('input')) continue
    const t = clean(visibleText(cand))
    if (
      t &&
      !box.querySelector(
        `input[id="${cand.getAttribute('for') ?? ''}"][type="radio"], input[id="${cand.getAttribute('for') ?? ''}"][type="checkbox"]`,
      )
    )
      return visibleText(cand)
  }
  return ''
}

/** fileLabel: file inputs are often labelled "Attach"; the section label around them says what they are for. */
function fileLabel(el: HTMLInputElement, box: HTMLElement): string {
  const byName = /resume|\bcv\b/i.test(`${el.id} ${el.name}`)
  let node: HTMLElement | null = el.parentElement
  for (let i = 0; i < 6 && node; i++, node = node.parentElement) {
    for (const cand of node.querySelectorAll<HTMLElement>('[class*="label" i], label, legend, h3, h4')) {
      if (hiddenOrError(cand)) continue
      const t = clean(visibleText(cand))
      if (t && !cand.contains(el) && !/^(attach|upload( file)?|enter manually|dropbox|google drive)$/i.test(t))
        return byName ? `Resume${marked(visibleText(cand)) ? ' *' : ''}` : visibleText(cand)
    }
  }
  return byName ? 'Resume' : labelOf(el, box) || humanize(el.id || el.name)
}

function optionLabel(el: HTMLInputElement): string {
  const byFor = labelFor(el)
  if (byFor) return clean(visibleText(byFor))
  const wrapping = el.closest('label')
  return wrapping ? clean(visibleText(wrapping)) : el.value
}

function selectOptions(el: HTMLSelectElement): string[] {
  return [...el.options].filter((o) => o.value !== '' && clean(o.text)).map((o) => clean(o.text))
}

/** sectionOf names a repeated entry the way the server expects ("Education 1") from names like Education[0].degree. */
function sectionOf(el: HTMLElement): string {
  const name = el.getAttribute('name') ?? ''
  const m = /(education|experience|employment|work)\w*\[(\d+)\]/i.exec(name)
  if (!m) return ''
  const n = Number(m[2]) + 1
  return /education/i.test(m[1]!) ? `Education ${n}` : `Work Experience ${n}`
}

/** yesNoGroup is the element holding a pair of Yes/No buttons that act as one question (Ashby). */
function yesNoGroup(button: HTMLButtonElement): HTMLElement | null {
  if (!YES_NO.test(visibleText(button))) return null
  const parent = button.parentElement
  if (!parent) return null
  const buttons = [...parent.querySelectorAll('button')]
  const texts = buttons.map((b) => visibleText(b).toLowerCase()).sort()
  return buttons.length === 2 && texts[0] === 'no' && texts[1] === 'yes' ? parent : null
}

export function pressed(b: HTMLElement): boolean {
  return b.getAttribute('aria-pressed') === 'true' || /(^|[_-])(active|selected|checked)([_-]|$)/i.test(b.className)
}

export function currentValue(el: HTMLElement, kind: FieldKind): string {
  if (el instanceof HTMLSelectElement) {
    const o = el.selectedOptions[0]
    return o && o.value !== '' ? clean(o.text) : ''
  }
  if (kind === 'combobox') {
    let node: HTMLElement | null = el.parentElement
    for (let i = 0; i < 6 && node; i++, node = node.parentElement) {
      const chosen = node.querySelector('[class*="single-value"], [class*="multi-value__label"]')
      if (chosen) return clean(visibleText(chosen))
    }
    return (el as HTMLInputElement).value?.trim() ?? ''
  }
  if (kind === 'file') {
    const files = (el as HTMLInputElement).files
    return files && files.length ? 'uploaded' : ''
  }
  return ((el as HTMLInputElement).value ?? '').trim()
}

function joinValue(had: string, add: string): string {
  return had ? `${had}, ${add}` : add
}

function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1).toLowerCase()
}

function humanize(s: string): string {
  return s
    .replace(/[_\-.[\]]+/g, ' ')
    .replace(/([a-z])([A-Z])/g, '$1 $2')
    .trim()
}
