// Workday as a Site: its own scanner, filler and step detection.

import { isVisible } from './dom'
import { fillField } from './fill'
import { scanStep } from './scan'
import { SEL } from './selectors'
import { nextButton, pageKind, stepName } from './steps'
import type { Site } from '../site'

export const workdaySite: Site = {
  name: 'workday',
  scan: (doc) => scanStep(doc),
  fill: (container, field, answer, resume, doc) => fillField(container, field, answer, resume, doc),
  pageKind: (doc) => pageKind(doc),
  stepName: (doc) => stepName(doc),
  nextButton: (doc) => nextButton(doc),
  submits: (_button, doc) => pageKind(doc) === 'review',
  autofillButton: (doc) => {
    const el = doc.querySelector<HTMLElement>(SEL.autofillWithResume)
    return isVisible(el) ? el : null
  },
}
