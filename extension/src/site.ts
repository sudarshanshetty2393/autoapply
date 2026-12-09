// A site is how the extension reads and fills one kind of application page: Workday's multi-step flow, or the
// general filler for every other job board and career page. The controller and panel work the same on both.

import type { FillResult } from './workday/fill'
import type { Scanned } from './workday/scan'
import type { PageKind } from './workday/steps'
import type { ResolvedField, ResumeFile, ScannedField } from './types'

export interface Site {
  name: 'workday' | 'generic'
  scan(doc: Document): Promise<Scanned[]>
  fill(
    container: HTMLElement,
    field: ScannedField,
    answer: ResolvedField,
    resume: () => Promise<ResumeFile | null>,
    doc: Document,
  ): Promise<FillResult>
  pageKind(doc: Document): PageKind
  stepName(doc: Document): string
  /** nextButton is the page's own Next (Workday) or Submit (one-page forms) button */
  nextButton(doc: Document): HTMLElement | null
  /** submits: clicking this button sends the application (Workday's Submit on Review, a form's Submit) */
  submits(button: HTMLElement, doc: Document): boolean
  autofillButton(doc: Document): HTMLElement | null
}

export function isWorkdayHost(host: string): boolean {
  return /(^|\.)(myworkdayjobs|myworkdaysite)\.com$/i.test(host)
}
