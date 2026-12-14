// "Copy page details": the structure of the current Workday step (question labels, kinds, Workday's
// automation ids, headings) so a field the extension misses can be fixed exactly. It never includes what
// any field holds.

import { isVisible, visibleText } from './dom'
import { kindOf, labelOf, sectionOf, pageRoot, isRequired } from './scan'
import { SEL } from './selectors'
import { nextButton, pageKind, stepName } from './steps'

export function pageDetails(doc: Document = document, url: string = location.href): string {
  const root = pageRoot(doc)
  const clip = (s: string, n = 150) => (s.length > n ? `${s.slice(0, n)}… (${s.length} chars)` : s)
  const u = new URL(url)

  const fields = [...root.querySelectorAll<HTMLElement>(SEL.field)].filter(isVisible).map((c) => ({
    id: c.getAttribute('data-automation-id'),
    kind: kindOf(c),
    label: clip(labelOf(c)),
    section: sectionOf(c, root),
    required: isRequired(c),
    controls: [...c.querySelectorAll('input, textarea, select, button, [role="combobox"], [role="listbox"]')]
      .slice(0, 6)
      .map((el) =>
        [
          el.tagName.toLowerCase(),
          el.getAttribute('type'),
          el.getAttribute('role'),
          el.getAttribute('aria-haspopup') && `haspopup=${el.getAttribute('aria-haspopup')}`,
          el.getAttribute('data-automation-id') && `aid=${el.getAttribute('data-automation-id')}`,
          el.getAttribute('data-uxi-widget-type') && `uxi=${el.getAttribute('data-uxi-widget-type')}`,
        ]
          .filter(Boolean)
          .join(' '),
      ),
  }))

  const details = {
    extension: typeof chrome === 'undefined' ? 'test' : chrome.runtime.getManifest().version,
    page: u.origin + u.pathname,
    kind: pageKind(doc),
    step: stepName(doc),
    activeStep: visibleText(doc.querySelector(SEL.activeStep)) || null,
    currentStep: visibleText(doc.querySelector(SEL.currentStep)) || null,
    headings: [...doc.querySelectorAll<HTMLElement>(SEL.pageHeading)]
      .filter((h) => isVisible(h) && !h.closest('[data-jobstride-panel]'))
      .slice(0, 12)
      .map((h) => `${h.tagName.toLowerCase()}: ${clip(visibleText(h), 80)}`),
    automationIds: [
      ...new Set([...doc.querySelectorAll('[data-automation-id]')].map((e) => e.getAttribute('data-automation-id'))),
    ]
      .filter((a): a is string => !!a && !a.startsWith('formField-'))
      .slice(0, 80),
    next: visibleText(nextButton(doc)) || null,
    fields,
  }
  return JSON.stringify(details, null, 1)
}
