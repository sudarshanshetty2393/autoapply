// Any job board or career page as a Site: one-page forms (Greenhouse, Lever, Ashby, Keka) and others.

import { isVisible, visibleText } from '../workday/dom'
import { SUBMITTED_TEXT } from '../workday/selectors'
import type { PageKind } from '../workday/steps'
import type { Site } from '../site'
import { fillGeneric } from './fill'
import { formRoot, scanGeneric } from './scan'

/** Words on the button that sends an application. */
const SUBMIT_TEXT = /^(submit( (your )?application)?|apply now|send( (my )?application)?|complete application)$/i
/** Words on a button that only moves to the next part of a multi-step form. */
const NEXT_TEXT = /^(next|continue|save (and|&) continue|proceed)$/i
/** Addresses sites go to after an application went through. */
const SUBMITTED_URL = /\/(thanks|thank-you|thankyou|success|confirmation|applied)(\/|$|\?)/i

export const genericSite: Site = {
  name: 'generic',
  scan: (doc) => scanGeneric(doc),
  fill: (container, field, answer, resume, doc) => fillGeneric(container, field, answer, resume, doc),
  pageKind: (doc) => genericPageKind(doc),
  stepName: (doc) => visibleText(doc.querySelector('h1')).slice(0, 80),
  nextButton: (doc) => formButton(doc),
  // only a button inside the application form whose words say it sends it; never Next, Continue or a page's search
  submits: (button, doc) =>
    formRoot(doc).contains(button) && SUBMIT_TEXT.test(label(button)) && !NEXT_TEXT.test(label(button)),
  autofillButton: () => null,
}

export function genericPageKind(doc: Document, url: string = doc.location?.href ?? ''): PageKind {
  for (const pw of doc.querySelectorAll('input[type="password"]')) if (isVisible(pw)) return 'signin'
  const root = formRoot(doc)
  const hasQuestions = [...root.querySelectorAll('input:not([type="hidden"]), select, textarea')].some(
    (el) => isVisible(el) && !el.closest('[data-jobstride-panel]'),
  )
  if (hasQuestions) return 'form'
  // a confirmation is a heading or notice that says so; a thank-you address alone, or words in a footer, isn't enough
  const notices = [...doc.querySelectorAll<HTMLElement>('h1, h2, h3, [role="alert"], [role="status"]')]
    .filter((el) => isVisible(el) && !el.closest('[data-jobstride-panel]'))
    .map((el) => visibleText(el))
    .join(' ')
  if (SUBMITTED_TEXT.test(notices)) return 'submitted'
  if (SUBMITTED_URL.test(url) && /thank|received|submitted|success/i.test(notices)) return 'submitted'
  return 'other'
}

/** formButton is the visible button that submits the form, or moves it on. */
export function formButton(doc: Document): HTMLElement | null {
  const root = formRoot(doc)
  const buttons = [...root.querySelectorAll<HTMLElement>('button, input[type="submit"]')].filter(
    (b) => isVisible(b) && !b.closest('[data-jobstride-panel]'),
  )
  return buttons.find((b) => SUBMIT_TEXT.test(label(b))) ?? buttons.find((b) => NEXT_TEXT.test(label(b))) ?? null
}

function label(b: HTMLElement): string {
  return b instanceof HTMLInputElement ? b.value.trim() : visibleText(b)
}
