// One "Fill this step": read the questions, ask VighnaX for answers, fill them, and look once more for
// questions that appeared because of an answer (a "Yes" that opens a follow-up).

import { byRef, labelFor } from './dom'
import { fillField } from './fill'
import { scanStep, type Scanned } from './scan'
import { EMPTY_CHOICES, SEL } from './selectors'
import { stepName } from './steps'
import type {
  FieldStatus,
  Reply,
  ResolveResponse,
  ResolvedField,
  ResumeFile,
  ScannedField,
  TypedAnswer,
} from '../types'

export const STATUS_ATTR = 'data-vighnax-status'
const PASSES = 2

export type ReportStatus = FieldStatus | 'FAILED'

export interface FieldReport {
  ref: string
  label: string
  section: string
  kind: ScannedField['kind']
  inputType: string
  required: boolean
  status: ReportStatus
  note?: string
}

export interface StepReport {
  step: string
  fields: FieldReport[]
  error?: string
}

export interface StepDeps {
  resolve: (step: string, fields: ScannedField[]) => Promise<Reply<ResolveResponse>>
  resume: () => Promise<ResumeFile | null>
}

export async function fillStep(deps: StepDeps, doc: Document = document): Promise<StepReport> {
  const step = stepName(doc)
  const report: StepReport = { step, fields: [] }
  const done = new Set<string>()

  for (let pass = 0; pass < PASSES; pass++) {
    const scanned = (await scanStep(doc)).filter((s) => !done.has(s.field.ref))
    if (!scanned.length) break

    const reply = await deps.resolve(
      step,
      scanned.map((s) => s.field),
    )
    if (!reply.ok) {
      report.error = reply.message
      return report
    }

    const answers = new Map(reply.data.fields.map((f) => [f.ref, f]))
    for (const s of scanned) {
      done.add(s.field.ref)
      const answer = answers.get(s.field.ref)
      report.fields.push(await fillOne(s, answer, deps, doc))
    }
  }

  return report
}

async function fillOne(
  s: Scanned,
  answer: ResolvedField | undefined,
  deps: StepDeps,
  doc: Document,
): Promise<FieldReport> {
  const { field, container } = s
  const base = {
    ref: field.ref,
    label: field.label,
    section: field.section,
    kind: field.kind,
    inputType: field.inputType,
    required: field.required,
  }

  if (!answer) return mark(container, { ...base, status: field.required ? 'NEEDS_YOU' : 'SKIPPED' })
  if (answer.status !== 'FILLED' && answer.status !== 'CHECK') {
    return mark(container, { ...base, status: answer.status, note: answer.note })
  }
  if (field.kind === 'file' && field.value === 'uploaded') {
    return mark(container, { ...base, status: 'KEPT', note: 'A resume is already uploaded' })
  }
  if (alreadyHolds(field, answer)) return mark(container, { ...base, status: answer.status, note: answer.note })

  let result
  try {
    result = await fillField(container, field, answer, deps.resume, doc)
  } catch (err) {
    result = { ok: false, note: `Could not fill it: ${String(err)}` }
  }

  if (!result.ok) return mark(container, { ...base, status: 'FAILED', note: result.note ?? 'Could not fill it' })
  return mark(container, { ...base, status: result.note ? 'CHECK' : answer.status, note: result.note ?? answer.note })
}

/** alreadyHolds: the field shows the answer already, so it isn't touched (a dropdown isn't reopened). */
function alreadyHolds(field: ScannedField, answer: ResolvedField): boolean {
  if (!field.value || answer.choices?.length) return false
  return field.value.trim().toLowerCase() === (answer.text ?? '').trim().toLowerCase()
}

function mark(container: HTMLElement, r: FieldReport): FieldReport {
  const css: Partial<Record<ReportStatus, string>> = {
    CHECK: 'check',
    NEEDS_YOU: 'needs',
    FAILED: 'needs',
    YOURS: 'yours',
  }
  const value = css[r.status]
  if (value) container.setAttribute(STATUS_ATTR, value)
  else container.removeAttribute(STATUS_ATTR)
  return r
}

/** clearMarks removes the outlines from fields of an earlier step. */
export function clearMarks(doc: Document = document): void {
  doc.querySelectorAll(`[${STATUS_ATTR}]`).forEach((el) => el.removeAttribute(STATUS_ATTR))
}

/** Steps and questions whose answers are private to the user: never kept for other forms. */
const PRIVATE_STEP = /self.?identif|voluntary|disclosure/i
const PRIVATE_LABEL =
  /\b(ssn|social security|national id|aadhaa?r|pan( card| number)?|passport|tax|birth|address|postal|zip|pin ?code|gender|race|ethnic|veteran|disabilit|sexual|religio|marital|salary history|signature)\b/i

/**
 * typedAnswers reads what the user typed into questions VighnaX couldn't answer, so they are saved to the answer
 * bank. Entries of repeated groups (work history, education), dates, files and multi-selects are personal to this
 * form and never saved.
 */
export function typedAnswers(report: StepReport, doc: Document = document): TypedAnswer[] {
  if (PRIVATE_STEP.test(report.step)) return []
  const out: TypedAnswer[] = []
  for (const f of report.fields) {
    if ((f.status !== 'NEEDS_YOU' && f.status !== 'FAILED') || f.section || f.label.length < 4) continue
    if (!['text', 'textarea', 'select', 'radio'].includes(f.kind)) continue
    if (PRIVATE_LABEL.test(f.label) || ['password', 'email', 'tel'].includes(f.inputType)) continue
    const container = byRef(doc, f.ref)
    if (!container) continue
    const value = readTyped(container, f.kind)
    if (value) out.push({ question: f.label.slice(0, 500), value: value.slice(0, 5000) })
  }
  return out
}

function readTyped(c: HTMLElement, kind: FieldReport['kind']): string {
  if (kind === 'radio') {
    const checked = c.querySelector<HTMLInputElement>('input[type="radio"]:checked')
    if (!checked) return ''
    const label = labelFor(checked) ?? checked.closest('label')
    return (label?.textContent ?? checked.value).replace(/\s+/g, ' ').trim()
  }
  if (kind === 'select') {
    const text = (c.querySelector(SEL.dropdownButton)?.textContent ?? '').replace(/\s+/g, ' ').trim()
    return EMPTY_CHOICES.test(text) ? '' : text
  }
  const input = c.querySelector<HTMLInputElement | HTMLTextAreaElement>('textarea, input:not([type="hidden"])')
  return input?.value.trim() ?? ''
}
