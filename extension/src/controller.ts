// Runs the panel on a Workday application: finds the VighnaX list item for the job, follows the user through
// sign-in, the start page, each form step and review, and marks the job applied once Workday confirms it.

import { ask as askBackground, type Answer } from './messages'
import { Panel, type PanelActions, type View } from './panel'
import { SEL } from './workday/selectors'
import { pageDetails } from './workday/details'
import { clearMarks, fillStep, typedAnswers, type StepReport } from './workday/step'
import { jobPageKey, nextButton, pageKind, sameJobPage, stepName, type PageKind } from './workday/steps'
import { byRef, click, isVisible } from './workday/dom'
import type { ManualItem, Reply, Request, ResumeFile, TabState, TypedAnswer } from './types'

const WATCH_MS = 700
const SUBMIT_WINDOW_MS = 30 * 60 * 1000
const MAX_ANSWERS = 50

type Ask = typeof askBackground

export interface ControllerDeps {
  ask: Ask
  doc: Document
  url: () => string
  now: () => number
  /** tests only: an open panel, and clicks made by script count as the user's */
  testing?: boolean
}

/** submitPending: the user clicked Submit a short while ago and the confirmation hasn't been seen yet. */
export function submitPending(state: TabState | null, now: number): boolean {
  return !!state && !state.completed && !!state.submitClickedAt && now - state.submitClickedAt < SUBMIT_WINDOW_MS
}

export class Controller {
  private readonly panel: Panel
  private item: ManualItem | null = null
  private state: TabState | null = null
  private report: StepReport | undefined
  private reportStep = ''
  private busy = false
  private blocked: View | null = null
  private submitted: { state: 'saving' | 'saved' | 'failed' | 'unknown'; message?: string } | null = null
  private resumeCache: Promise<ResumeFile | null> | null = null
  private signature = ''
  private timer: ReturnType<typeof setInterval> | undefined
  private readonly onClick = (e: Event) => this.clicked(e)

  constructor(private readonly deps: ControllerDeps) {
    const actions: PanelActions = {
      fill: () => void this.fill(),
      pick: (item) => void this.pick(item),
      openOptions: () => void this.deps.ask({ type: 'openOptions' }),
      markApplied: () => void this.complete(),
      autofillWithResume: () => this.autofillWithResume(),
      focusField: (ref) => this.focusField(ref),
      retry: () => void this.identify(),
      copyDetails: () => this.copyDetails(),
    }
    this.panel = new Panel(actions, deps.doc, deps.testing ? 'open' : 'closed')
  }

  async start(): Promise<void> {
    this.deps.doc.addEventListener('click', this.onClick, true)
    await this.identify()
    this.timer = setInterval(() => this.watch(), WATCH_MS)
  }

  stop(): void {
    clearInterval(this.timer)
    this.deps.doc.removeEventListener('click', this.onClick, true)
    clearMarks(this.deps.doc)
    this.panel.remove()
  }

  /** identify finds the list item for this page: by its address, else the one this tab was already working on. */
  async identify(): Promise<void> {
    this.blocked = null
    this.panel.show({ kind: 'loading' })

    const status = await this.call({ type: 'status' })
    if (!status) return
    if (!status.hasKey) {
      this.blocked = { kind: 'noKey' }
      return this.render()
    }

    const stored = await this.call({ type: 'getTabState' })
    const found = await this.call({ type: 'lookup', url: this.deps.url() })
    if (!found) return

    this.state = stored
    if (found.item) {
      await this.use(found.item)
    } else if (stored && this.belongsHere(stored)) {
      this.item = stored.item
    } else {
      // what this tab did before was for another job: it must not carry over to this one
      this.state = null
      this.blocked = { kind: 'notListed', sameSite: found.sameSite }
    }
    this.render()
  }

  /** belongsHere: the tab's saved application is for this page, or is waiting for this page to confirm its Submit. */
  private belongsHere(state: TabState): boolean {
    const url = this.deps.url()
    return (
      sameJobPage(url, state.item.job.applyUrl) ||
      (!!state.pageKey && state.pageKey === jobPageKey(url)) ||
      submitPending(state, this.deps.now())
    )
  }

  /** waitingForConfirmation keeps the panel running after Workday leaves the application pages. */
  waitingForConfirmation(): boolean {
    return submitPending(this.state, this.deps.now())
  }

  private async use(item: ManualItem): Promise<void> {
    this.item = item
    if (this.state?.item.id !== item.id) {
      this.state = { item, answers: [] }
      await this.saveState()
    }
  }

  private async pick(item: ManualItem): Promise<void> {
    this.blocked = null
    this.item = item
    this.state = { item, answers: [], pageKey: jobPageKey(this.deps.url()) }
    await this.saveState()
    this.render()
  }

  private watch(): void {
    const kind = pageKind(this.deps.doc)
    const signature = `${this.deps.url()}|${kind}|${kind === 'form' ? stepName(this.deps.doc) : ''}`
    if (signature === this.signature) return
    this.signature = signature
    this.render()
  }

  private render(): void {
    if (this.blocked) return this.panel.show(this.blocked)
    const item = this.item
    if (!item) return

    const kind = pageKind(this.deps.doc)
    this.signature = `${this.deps.url()}|${kind}|${kind === 'form' ? stepName(this.deps.doc) : ''}`

    switch (kind) {
      case 'signin':
        return this.panel.show({ kind: 'signin', item })
      case 'start':
        return this.panel.show({ kind: 'start', item, canAutofill: this.autofillButton() !== null })
      case 'review':
        return this.panel.show({ kind: 'review', item })
      case 'submitted':
        return this.onSubmitted(item)
      case 'form':
      case 'other': {
        const step = stepName(this.deps.doc)
        if (step !== this.reportStep) {
          this.report = undefined
          clearMarks(this.deps.doc)
        }
        return this.panel.show({ kind: 'form', item, step, busy: this.busy, report: this.report })
      }
    }
  }

  private async fill(): Promise<void> {
    const item = this.item
    // filling runs only on a form step: never on sign-in, account creation or review
    if (!item || this.busy || pageKind(this.deps.doc) !== 'form') return

    this.busy = true
    this.render()
    try {
      this.reportStep = stepName(this.deps.doc)
      this.report = await fillStep(
        {
          resolve: (step, fields) => this.deps.ask({ type: 'resolve', itemId: item.id, step, fields }),
          resume: () => this.resume(item.id),
        },
        this.deps.doc,
      )
    } finally {
      this.busy = false
    }
    this.render()
  }

  private resume(itemId: string): Promise<ResumeFile | null> {
    this.resumeCache ??= this.deps.ask({ type: 'resume', itemId }).then((r) => (r.ok ? r.data : null))
    return this.resumeCache
  }

  /** clicked notes the user's own Next and Submit clicks: typed answers are kept, and a Submit is remembered. */
  private clicked(e: Event): void {
    if (!e.isTrusted && !this.deps.testing) return // only the user's own clicks
    const next = nextButton(this.deps.doc)
    if (!next || !this.state || !(e.target instanceof Node) || !next.contains(e.target)) return

    const kind: PageKind = pageKind(this.deps.doc)
    if (kind === 'review') {
      this.state.submitClickedAt = this.deps.now()
    } else if (this.report) {
      this.state.answers = mergeAnswers(this.state.answers, typedAnswers(this.report, this.deps.doc))
    }
    void this.saveState()
  }

  private onSubmitted(item: ManualItem): void {
    if (this.state?.completed) this.submitted = { state: 'saved' }
    if (!this.submitted) {
      const clickedAt = this.state?.submitClickedAt
      if (clickedAt && this.deps.now() - clickedAt < SUBMIT_WINDOW_MS) {
        void this.complete()
        return
      }
      this.submitted = { state: 'unknown' }
    }
    this.panel.show({ kind: 'submitted', item, ...this.submitted })
  }

  /** complete records the application in VighnaX, with the answers the user typed along the way. */
  private async complete(): Promise<void> {
    const item = this.item
    if (!item || this.submitted?.state === 'saving' || this.state?.completed) return

    this.submitted = { state: 'saving' }
    this.panel.show({ kind: 'submitted', item, state: 'saving' })

    const reply = await this.deps.ask({
      type: 'complete',
      itemId: item.id,
      answers: (this.state?.answers ?? []).slice(0, MAX_ANSWERS),
    })
    if (reply.ok || reply.code === 'CLOSED') {
      this.submitted = { state: 'saved' }
      this.state = { ...(this.state ?? { item, answers: [] }), completed: true }
      await this.saveState()
    } else {
      this.submitted = { state: 'failed', message: reply.message }
    }
    this.panel.show({ kind: 'submitted', item, ...this.submitted })
  }

  /** copyDetails puts the page's structure on the clipboard; when the browser refuses, it returns the text. */
  private async copyDetails(): Promise<string | null> {
    const text = pageDetails(this.deps.doc, this.deps.url())
    try {
      await navigator.clipboard.writeText(text)
      return null
    } catch {
      return text
    }
  }

  private autofillWithResume(): void {
    const button = this.autofillButton()
    if (button) click(button)
  }

  private autofillButton(): HTMLElement | null {
    const el = this.deps.doc.querySelector<HTMLElement>(SEL.autofillWithResume)
    return isVisible(el) ? el : null
  }

  private focusField(ref: string): void {
    const container = byRef(this.deps.doc, ref)
    if (!container) return
    container.scrollIntoView?.({ block: 'center', behavior: 'smooth' })
    container.querySelector<HTMLElement>('input:not([type="hidden"]), textarea, button')?.focus({ preventScroll: true })
  }

  private async saveState(): Promise<void> {
    await this.deps.ask({ type: 'setTabState', state: this.state })
  }

  /** call asks the background worker; on failure the panel shows why and null is returned. */
  private async call<R extends Request>(request: R): Promise<Answer<R> | null> {
    const reply: Reply<Answer<R>> = await this.deps.ask(request)
    if (reply.ok) return reply.data
    this.blocked = reply.code === 'NO_KEY' ? { kind: 'noKey' } : { kind: 'error', message: reply.message }
    this.panel.show(this.blocked)
    return null
  }
}

export function mergeAnswers(had: TypedAnswer[], add: TypedAnswer[]): TypedAnswer[] {
  const byQuestion = new Map(had.map((a) => [a.question.toLowerCase(), a]))
  for (const a of add) byQuestion.set(a.question.toLowerCase(), a)
  return [...byQuestion.values()]
}
