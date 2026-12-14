// Where in the Workday application the page is: signing in, choosing how to start, a form step, the review
// page, or the page shown once the application went through.

import { isVisible, visibleText } from './dom'
import { SEL, SUBMITTED_TEXT } from './selectors'

export type PageKind = 'signin' | 'start' | 'form' | 'review' | 'submitted' | 'other'

/** isApplicationPage: Workday's application flow lives under ".../apply" on the job's own site. */
export function isApplicationPage(url: string): boolean {
  try {
    return /\/apply(\/|$)/i.test(new URL(url).pathname)
  } catch {
    return false
  }
}

export function pageKind(doc: Document = document): PageKind {
  // a confirmation dialog can sit on top of the review page, so dialogs are checked first
  for (const dialog of doc.querySelectorAll('[role="dialog"], [role="alertdialog"]')) {
    if (isVisible(dialog) && SUBMITTED_TEXT.test(visibleText(dialog))) return 'submitted'
  }
  if (visibleSome(doc, SEL.signIn) || visibleSome(doc, SEL.password)) return 'signin'
  if (visibleSome(doc, SEL.autofillWithResume) || visibleSome(doc, SEL.applyManually)) return 'start'
  if (isReview(doc)) return 'review'
  if (visibleSome(doc, SEL.field) || visibleSome(doc, SEL.fileInput)) return 'form'
  if (SUBMITTED_TEXT.test(visibleText(doc.body))) return 'submitted'
  return 'other'
}

/** stepName is the current step's title ("My Information"), from the active progress step or the page heading. */
export function stepName(doc: Document = document): string {
  const active = doc.querySelector(SEL.activeStep)
  if (active) {
    const label = active.querySelector('label, [data-automation-id="progressBarActiveStepLabel"]')
    const text = visibleText(label ?? active)
      .replace(/^current step \d+ of \d+\s*/i, '')
      .trim()
    if (text) return text
  }
  for (const el of doc.querySelectorAll<HTMLElement>(SEL.currentStep)) {
    const text = visibleText(el)
      .replace(/^current step \d+ of \d+\s*/i, '')
      .trim()
    if (isVisible(el) && text && text.length < 80) return text
  }
  return headingBeforeFields(doc)
}

/**
 * headingBeforeFields is the last page heading above the first question: the step's own title ("My Experience"),
 * not the job title Workday shows at the top.
 */
export function headingBeforeFields(doc: Document = document): string {
  const headings = [...doc.querySelectorAll<HTMLElement>(SEL.pageHeading)].filter(
    (h) => isVisible(h) && !h.closest('[data-jobstride-panel]') && !h.closest(SEL.field) && visibleText(h),
  )
  const firstField = [...doc.querySelectorAll(`${SEL.field}, ${SEL.fileInput}`)].find((f) => isVisible(f))
  if (firstField) {
    const before = headings.filter((h) => h.compareDocumentPosition(firstField) & Node.DOCUMENT_POSITION_FOLLOWING)
    const last = before.at(-1)
    if (last) return visibleText(last)
  }
  return headings[0] ? visibleText(headings[0]) : ''
}

export function nextButton(doc: Document = document): HTMLElement | null {
  for (const b of doc.querySelectorAll<HTMLElement>(SEL.next)) if (isVisible(b)) return b
  return null
}

function isReview(doc: Document): boolean {
  if (/^review/i.test(stepName(doc))) return true
  return /^submit$/i.test(visibleText(nextButton(doc)))
}

function visibleSome(doc: Document, selector: string): boolean {
  for (const el of doc.querySelectorAll(selector)) if (isVisible(el)) return true
  return false
}

/** errorsOnPage lists the error messages Workday shows next to fields after Next. */
export function errorsOnPage(doc: Document = document): string[] {
  return [...doc.querySelectorAll(SEL.errorMessage)]
    .filter(isVisible)
    .map((e) => visibleText(e))
    .filter(Boolean)
}

/** jobPageKey is a page's host and path without the language segment and anything from "/apply" on. */
export function jobPageKey(url: string): string {
  try {
    const u = new URL(url)
    const segments: string[] = []
    for (const seg of u.pathname.toLowerCase().split('/')) {
      if (!seg) continue
      if (seg === 'apply') break
      segments.push(seg)
    }
    if (segments.length && /^[a-z]{2}(-[a-z]{2})?$/.test(segments[0]!)) segments.shift()
    return `${u.hostname.toLowerCase().replace(/^www\./, '')}/${segments.join('/')}`
  } catch {
    return ''
  }
}

/** sameJobPage: an application page and a job page of the same job ("…/Title_R1/apply/…" and "…/en-US/…/Title_R1"). */
export function sameJobPage(a: string, b: string): boolean {
  const ka = jobPageKey(a)
  const kb = jobPageKey(b)
  if (!ka || !kb || ka.split('/')[0] !== kb.split('/')[0]) return false
  if (ka === kb) return true
  const last = (k: string) => k.split('/').at(-1) ?? ''
  return last(ka).includes('_') && last(ka) === last(kb)
}
