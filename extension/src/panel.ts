// The JobStride panel on Workday pages. It lives in a shadow root so the page's styles can't reach it, and builds
// every element with textContent: nothing from the page or the server is ever parsed as HTML.

import type { FieldReport, StepReport } from './workday/step'
import type { ManualItem } from './types'

export type View =
  | { kind: 'loading' }
  | { kind: 'noKey' }
  | { kind: 'error'; message: string }
  | { kind: 'notListed'; sameSite: ManualItem[]; open: ManualItem[] }
  | { kind: 'frame'; url: string }
  | { kind: 'signin'; item: ManualItem }
  | { kind: 'start'; item: ManualItem; canAutofill: boolean }
  | {
      kind: 'form'
      item: ManualItem
      step: string
      busy: boolean
      report?: StepReport
      submitHere?: boolean
      canMarkApplied?: boolean
    }
  | { kind: 'review'; item: ManualItem; report?: StepReport }
  | { kind: 'submitted'; item: ManualItem; state: 'saving' | 'saved' | 'failed' | 'unknown'; message?: string }

export interface PanelActions {
  fill: () => void
  pick: (item: ManualItem) => void
  openOptions: () => void
  markApplied: () => void
  autofillWithResume: () => void
  focusField: (ref: string) => void
  retry: () => void
  /** copyDetails copies the page's structure for support; it returns the text when the clipboard refused */
  copyDetails: () => Promise<string | null>
}

const STATUS_TEXT: Record<FieldReport['status'], string> = {
  FILLED: 'Filled',
  CHECK: 'Check',
  NEEDS_YOU: 'Needs you',
  FAILED: 'Needs you',
  YOURS: 'Yours to tick',
  KEPT: 'Kept',
  SKIPPED: 'Skipped',
}

const STYLE = `
:host { all: initial; }
.panel { position: fixed; right: 16px; bottom: 16px; z-index: 2147483000; width: 340px; max-width: calc(100vw - 32px);
  max-height: min(72vh, 640px); display: flex; flex-direction: column; background: #fffdf9; color: #141b2d;
  border: 1px solid #d3c9b4; border-radius: 12px; box-shadow: 0 14px 36px rgba(20, 27, 45, .18);
  font: 13px/1.45 system-ui, -apple-system, "Segoe UI", Roboto, sans-serif; }
.panel.collapsed { width: auto; }
header { display: flex; align-items: center; gap: 8px; padding: 10px 12px; border-bottom: 1px solid #e6e0d3; }
.brand { display: inline-flex; align-items: center; gap: 6px; font-weight: 700; letter-spacing: -.01em; color: #141b2d; }
.brand svg { width: 18px; height: 18px; }
.spacer { flex: 1; }
.icon { border: 0; background: transparent; color: #545a68; cursor: pointer; font: inherit; padding: 2px 6px; border-radius: 6px; }
.icon:hover { background: #f1ede3; }
.body { padding: 12px; overflow-y: auto; display: flex; flex-direction: column; gap: 10px; }
.collapsed .body, .collapsed .job { display: none; }
.collapsed header { border-bottom: 0; }
.job { padding: 10px 12px 0; display: flex; flex-direction: column; gap: 2px; }
.job .title { font-weight: 600; }
.muted { color: #545a68; }
p { margin: 0; }
button.primary, button.secondary { font: 600 13px/1 system-ui, sans-serif; border-radius: 8px; padding: 10px 12px; cursor: pointer; }
button.primary { background: #141b2d; color: #fbf9f4; border: 1px solid #141b2d; }
button.primary:disabled { opacity: .6; cursor: progress; }
button.secondary { background: #fffdf9; color: #141b2d; border: 1px solid #d3c9b4; }
button:focus-visible { outline: 2px solid #c9a14a; outline-offset: 2px; }
.row { display: flex; gap: 8px; flex-wrap: wrap; }
.counts { display: flex; gap: 6px; flex-wrap: wrap; }
.chip { font: 600 11px/1 system-ui, sans-serif; padding: 5px 8px; border-radius: 999px; }
.chip.ok { background: #e3f3ea; color: #1f6d45; }
.chip.check { background: #fbf0dc; color: #8a5300; }
.chip.needs { background: #fde7e4; color: #a3271b; }
.chip.yours { background: #e5eefc; color: #2457b0; }
ul { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 4px; }
li button { width: 100%; text-align: left; display: grid; grid-template-columns: 1fr auto; gap: 2px 8px; border: 1px solid #e6e0d3;
  background: #f6f3ec; border-radius: 8px; padding: 7px 9px; cursor: pointer; font: inherit; color: inherit; }
li button:hover { border-color: #d3c9b4; }
li .label { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
li .note { grid-column: 1 / -1; color: #545a68; font-size: 12px; }
.error { background: #fde7e4; color: #8f2318; border-radius: 8px; padding: 8px 10px; }
.success { background: #e3f3ea; color: #1f6d45; border-radius: 8px; padding: 8px 10px; font-weight: 600; }
.link { border: 0; background: transparent; color: #7a5d2e; cursor: pointer; padding: 0; font: inherit; text-decoration: underline; }
`

const OUTLINES = `
[data-jobstride-status="check"] { outline: 2px solid #d18b00 !important; outline-offset: 4px; border-radius: 4px; }
[data-jobstride-status="needs"] { outline: 2px solid #d33a2c !important; outline-offset: 4px; border-radius: 4px; }
[data-jobstride-status="yours"] { outline: 2px dashed #2a6fdb !important; outline-offset: 4px; border-radius: 4px; }
`

export class Panel {
  private readonly host: HTMLElement
  private readonly root: ShadowRoot
  private collapsed = false
  private view: View = { kind: 'loading' }

  /** mode is "closed" so the page's own scripts can't reach the panel's buttons; tests open it. */
  constructor(
    private readonly actions: PanelActions,
    private readonly doc: Document = document,
    mode: ShadowRootMode = 'closed',
  ) {
    this.host = doc.createElement('div')
    this.host.setAttribute('data-jobstride-panel', '')
    this.root = this.host.attachShadow({ mode })
    const style = doc.createElement('style')
    style.textContent = STYLE
    this.root.append(style)
    doc.documentElement.append(this.host)

    if (!doc.getElementById('jobstride-outlines')) {
      const outlines = doc.createElement('style')
      outlines.id = 'jobstride-outlines'
      outlines.textContent = OUTLINES
      doc.head.append(outlines)
    }
  }

  show(view: View): void {
    this.view = view
    this.ensureAttached()
    this.render()
  }

  /**
   * ensureAttached puts the panel back when the page removed it: sites built with React (Greenhouse, Ashby) rebuild
   * the whole page after it loads, which drops anything added to it.
   */
  ensureAttached(): void {
    if (!this.host.isConnected) (this.doc.body ?? this.doc.documentElement).append(this.host)
    if (!this.doc.getElementById('jobstride-outlines') && this.doc.head) {
      const outlines = this.doc.createElement('style')
      outlines.id = 'jobstride-outlines'
      outlines.textContent = OUTLINES
      this.doc.head.append(outlines)
    }
  }

  remove(): void {
    this.host.remove()
  }

  private render(): void {
    this.root.querySelector('.panel')?.remove()
    const panel = this.el('section', { class: `panel${this.collapsed ? ' collapsed' : ''}`, 'aria-label': 'JobStride' })

    const header = this.el('header')
    const brand = this.el('span', { class: 'brand' })
    brand.append(logoMark(this.doc), 'JobStride')
    header.append(brand, this.el('span', { class: 'spacer' }))
    const settings = this.el('button', { class: 'icon', type: 'button', title: 'Extension settings' }, 'Settings')
    settings.addEventListener('click', this.actions.openOptions)
    header.append(settings)
    const toggle = this.el(
      'button',
      { class: 'icon', 'aria-expanded': String(!this.collapsed) },
      this.collapsed ? 'Open' : 'Hide',
    )
    toggle.addEventListener('click', () => {
      this.collapsed = !this.collapsed
      this.render()
    })
    header.append(toggle)
    panel.append(header)

    const item = 'item' in this.view ? this.view.item : null
    if (item) {
      const job = this.el('div', { class: 'job' })
      job.append(
        this.el('span', { class: 'title' }, item.job.title),
        this.el('span', { class: 'muted' }, `${item.job.company} · resume: ${item.resume.name}`),
      )
      panel.append(job)
    }

    const body = this.el('div', { class: 'body' })
    this.renderBody(body)
    panel.append(body)
    this.root.append(panel)
  }

  private renderBody(body: HTMLElement): void {
    const v = this.view
    switch (v.kind) {
      case 'loading':
        body.append(this.el('p', { class: 'muted' }, 'Looking this job up in JobStride…'))
        return
      case 'noKey':
        body.append(
          this.el('p', {}, 'Connect the extension to JobStride first: paste your extension key in the options.'),
        )
        body.append(this.button('Open options', 'primary', this.actions.openOptions))
        return
      case 'error':
        body.append(this.el('p', { class: 'error', role: 'alert' }, v.message))
        body.append(
          this.row(
            this.button('Try again', 'secondary', this.actions.retry),
            this.button('Options', 'secondary', this.actions.openOptions),
          ),
        )
        return
      case 'notListed':
        this.renderNotListed(body, v.sameSite, v.open)
        return
      case 'frame': {
        body.append(
          this.el('p', {}, 'The application form is embedded from a job site, where the extension can’t reach it.'),
        )
        const open = this.el(
          'a',
          { class: 'link', target: '_blank', rel: 'noopener noreferrer' },
          'Open the form on its own page',
        )
        if (/^https:\/\//.test(v.url)) open.setAttribute('href', v.url)
        body.append(open, this.el('p', { class: 'muted' }, 'Then click the JobStride icon there.'))
        return
      }
      case 'signin':
        body.append(
          this.el(
            'p',
            {},
            'Sign in, or create your account for this company. Your browser can remember the password; JobStride never sees it.',
          ),
        )
        body.append(this.el('p', { class: 'muted' }, 'Once you are in, the form steps get a Fill button here.'))
        return
      case 'start':
        body.append(
          this.el(
            'p',
            {},
            'Choose “Autofill with Resume”. Workday reads your work history from the resume, and JobStride uploads the resume picked for this job.',
          ),
        )
        if (v.canAutofill)
          body.append(this.button('Use Autofill with Resume', 'primary', this.actions.autofillWithResume))
        return
      case 'form':
        this.renderForm(body, v.step, v.busy, v.report, v.submitHere)
        if (v.canMarkApplied && !v.busy)
          body.append(this.button('Submitted already? Mark as applied', 'secondary', this.actions.markApplied))
        return
      case 'review':
        body.append(
          this.el(
            'p',
            {},
            'Review the whole application. When everything is right, click Submit on the page yourself.',
          ),
        )
        body.append(this.el('p', { class: 'muted' }, 'JobStride marks the job applied once Workday confirms it.'))
        body.append(this.button('Already submitted? Mark as applied', 'secondary', this.actions.markApplied))
        return
      case 'submitted':
        this.renderSubmitted(body, v.state, v.message)
        return
    }
  }

  private renderNotListed(body: HTMLElement, sameSite: ManualItem[], open: ManualItem[]): void {
    body.append(this.el('p', {}, 'This page is not one of your JobStride manual jobs.'))
    const offer = sameSite.length ? sameSite : open
    if (!offer.length) {
      body.append(
        this.el('p', { class: 'muted' }, 'Open a job from the Manual apply page in JobStride, then come back here.'),
      )
      return
    }
    body.append(
      this.el(
        'p',
        { class: 'muted' },
        sameSite.length ? 'Your open jobs on this site:' : 'If this is the application for one of your jobs, pick it:',
      ),
    )
    const list = this.el('ul')
    for (const item of offer.slice(0, 8)) {
      const li = this.el('li')
      const b = this.el('button', { type: 'button' })
      b.append(
        this.el(
          'span',
          { class: 'label' },
          sameSite.length ? item.job.title : `${item.job.company} · ${item.job.title}`,
        ),
        this.el('span', { class: 'muted' }, 'Use'),
      )
      b.addEventListener('click', () => this.actions.pick(item))
      li.append(b)
      list.append(li)
    }
    body.append(list)
  }

  private renderForm(body: HTMLElement, step: string, busy: boolean, report?: StepReport, submitHere = false): void {
    const after = submitHere ? 'then click Submit on the page yourself' : 'then click Next on the page'
    body.append(this.el('p', {}, step ? `Step: ${step}` : 'Application form'))
    const fill = this.button(busy ? 'Filling…' : report ? 'Fill again' : 'Fill this step', 'primary', this.actions.fill)
    fill.disabled = busy
    body.append(fill)

    if (!report) return
    if (report.error) {
      body.append(this.el('p', { class: 'error', role: 'alert' }, report.error))
      this.appendDetailsButton(body)
      return
    }

    const count = (statuses: FieldReport['status'][]) => report.fields.filter((f) => statuses.includes(f.status)).length
    const counts = this.el('div', { class: 'counts', role: 'status' })
    const filled = count(['FILLED', 'KEPT'])
    const check = count(['CHECK'])
    const needs = count(['NEEDS_YOU', 'FAILED'])
    const yours = count(['YOURS'])
    if (filled) counts.append(this.el('span', { class: 'chip ok' }, `${filled} filled`))
    if (check) counts.append(this.el('span', { class: 'chip check' }, `${check} to check`))
    if (needs) counts.append(this.el('span', { class: 'chip needs' }, `${needs} need you`))
    if (yours) counts.append(this.el('span', { class: 'chip yours' }, `${yours} for you to tick`))
    if (!report.fields.length) counts.append(this.el('span', { class: 'muted' }, 'No questions found on this step.'))
    body.append(counts)

    const attention = report.fields.filter((f) => ['NEEDS_YOU', 'FAILED', 'CHECK', 'YOURS'].includes(f.status))
    if (attention.length) {
      const list = this.el('ul')
      for (const f of attention) {
        const li = this.el('li')
        const b = this.el('button', { type: 'button' })
        b.append(
          this.el('span', { class: 'label' }, (f.section ? `${f.section} · ` : '') + (f.label || 'Unnamed question')),
        )
        b.append(this.el('span', { class: `chip ${chipClass(f.status)}` }, STATUS_TEXT[f.status]))
        if (f.note) b.append(this.el('span', { class: 'note' }, f.note))
        b.addEventListener('click', () => this.actions.focusField(f.ref))
        li.append(b)
        list.append(li)
      }
      body.append(list)
    }
    body.append(
      this.el(
        'p',
        { class: 'muted' },
        needs ? `Fill the questions marked in red, ${after}.` : `Check the page, ${after}.`,
      ),
    )
    this.appendDetailsButton(body)
  }

  /** Something not filled right? The page's structure (never your answers) can be copied and sent to support. */
  private appendDetailsButton(body: HTMLElement): void {
    const copy = this.el(
      'button',
      { type: 'button', class: 'link' },
      'Copy page details for support',
    ) as HTMLButtonElement
    copy.addEventListener('click', async () => {
      const refused = await this.actions.copyDetails()
      if (refused === null) {
        copy.textContent = 'Copied. Paste it to JobStride support.'
        return
      }
      const box = this.el('textarea', { readonly: '', rows: '6', 'aria-label': 'Page details' }) as HTMLTextAreaElement
      box.value = refused
      box.style.cssText = 'width:100%;font:11px ui-monospace,monospace;box-sizing:border-box'
      copy.replaceWith(this.el('p', { class: 'muted' }, 'Copy this text:'), box)
      box.select()
    })
    body.append(copy)
  }

  private renderSubmitted(body: HTMLElement, state: 'saving' | 'saved' | 'failed' | 'unknown', message?: string): void {
    switch (state) {
      case 'saving':
        body.append(this.el('p', { class: 'muted' }, 'Application submitted. Saving it in JobStride…'))
        return
      case 'saved':
        body.append(this.el('p', { class: 'success', role: 'status' }, 'Marked as applied in JobStride.'))
        body.append(this.el('p', { class: 'muted' }, 'Answers you typed are saved for the next application.'))
        return
      case 'failed':
        body.append(this.el('p', { class: 'error', role: 'alert' }, message ?? 'Could not save it in JobStride.'))
        body.append(this.button('Mark as applied', 'primary', this.actions.markApplied))
        return
      case 'unknown':
        body.append(this.el('p', {}, 'Looks like the application went through.'))
        body.append(this.button('Mark as applied in JobStride', 'primary', this.actions.markApplied))
        return
    }
  }

  private button(text: string, kind: 'primary' | 'secondary', onClick: () => void): HTMLButtonElement {
    const b = this.el('button', { type: 'button', class: kind }, text) as HTMLButtonElement
    b.addEventListener('click', onClick)
    return b
  }

  private row(...children: HTMLElement[]): HTMLElement {
    const r = this.el('div', { class: 'row' })
    r.append(...children)
    return r
  }

  private el(tag: string, attrs: Record<string, string> = {}, text?: string): HTMLElement {
    const e = this.doc.createElement(tag)
    for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v)
    if (text !== undefined) e.textContent = text
    return e
  }
}

function chipClass(status: FieldReport['status']): string {
  if (status === 'CHECK') return 'check'
  if (status === 'YOURS') return 'yours'
  if (status === 'NEEDS_YOU' || status === 'FAILED') return 'needs'
  return 'ok'
}

const SVG = 'http://www.w3.org/2000/svg'

/** logoMark draws the JobStride mark (a navy J with a gold J and arrow behind it), as in the web app's logo. */
function logoMark(doc: Document): SVGSVGElement {
  const svg = doc.createElementNS(SVG, 'svg')
  svg.setAttribute('viewBox', '15 9 76 76')
  svg.setAttribute('aria-hidden', 'true')
  const parts: [string, string, boolean][] = [
    ['M48 17H85L78.5 29H48z', '#c9a14a', true],
    ['M72.5 28V49A16.5 16.5 0 0 1 39.5 49', '#c9a14a', false],
    ['M34 30H71L64.5 42H34z', '#141b2d', true],
    ['M58.5 41V62A16.5 16.5 0 0 1 25.5 62', '#141b2d', false],
  ]
  for (const [d, color, filled] of parts) {
    const path = doc.createElementNS(SVG, 'path')
    path.setAttribute('d', d)
    if (filled) {
      path.setAttribute('fill', color)
    } else {
      path.setAttribute('fill', 'none')
      path.setAttribute('stroke', color)
      path.setAttribute('stroke-width', '12')
    }
    svg.append(path)
  }
  return svg
}
