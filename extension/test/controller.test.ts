import { afterEach, beforeAll, describe, expect, it } from 'vitest'

import { Controller, mergeAnswers, submitPending } from '../src/controller'
import { timing } from '../src/workday/fill'
import type { ManualItem, Request, TabState } from '../src/types'
import { installDataTransfer, page, text, textarea } from './fake-workday'
import { lever } from './fake-boards'

beforeAll(() => {
  installDataTransfer()
  Object.assign(timing, { searchMs: 200, pickedMs: 100, listCloseMs: 100 })
})

const item: ManualItem = {
  id: 'item1',
  status: 'PENDING',
  job: {
    id: 'j1',
    title: 'Software Engineer',
    company: 'Acme',
    applyUrl: 'https://acme.wd3.myworkdayjobs.com/External/job/Pune/SE_R1',
  },
  resume: { id: 'r1', name: 'Backend' },
  matchScore: 72,
}

const appUrl = 'https://acme.wd3.myworkdayjobs.com/External/job/Pune/SE_R1/apply/applyManually'

function backend(opts: { hasKey?: boolean; listed?: boolean; state?: TabState } = {}) {
  let state: TabState | null = opts.state ?? null
  const sent: Request[] = []
  const ask = async (r: Request): Promise<unknown> => {
    sent.push(r)
    switch (r.type) {
      case 'status':
        return { ok: true, data: { server: 'https://vx', hasKey: opts.hasKey ?? true } }
      case 'getTabState':
        return { ok: true, data: state }
      case 'setTabState':
        state = r.state
        return { ok: true, data: null }
      case 'lookup':
        return { ok: true, data: opts.listed === false ? { item: null, sameSite: [item] } : { item, sameSite: [] } }
      case 'resolve':
        return {
          ok: true,
          data: {
            fields: r.fields.map((f) =>
              f.label === 'Given Name(s)'
                ? { ref: f.ref, status: 'FILLED', text: 'Asha' }
                : { ref: f.ref, status: 'NEEDS_YOU' },
            ),
            resumeName: 'Asha Rao.pdf',
            resumeUrl: '',
          },
        }
      case 'complete':
        return { ok: true, data: item }
      default:
        return { ok: true, data: null }
    }
  }
  return { ask: ask as never, raw: ask, sent, state: () => state }
}

const panelText = () => document.querySelector('[data-jobstride-panel]')!.shadowRoot!.textContent ?? ''
const panelButton = (label: string) =>
  [...document.querySelector('[data-jobstride-panel]')!.shadowRoot!.querySelectorAll('button')].find(
    (b) => b.textContent === label,
  )!
const tick = () => new Promise((r) => setTimeout(r, 20))

let controller: Controller | null = null
afterEach(() => {
  controller?.stop()
  controller = null
})

describe('Controller', () => {
  it('fills a step, keeps typed answers, and marks the job applied after the user submits', async () => {
    const b = backend()
    page(text('legalNameSection_firstName', 'Given Name(s)') + textarea('why', 'Why do you want to work here?'))
    controller = new Controller({ ask: b.ask, doc: document, url: () => appUrl, now: () => Date.now(), testing: true })
    await controller.start()

    expect(panelText()).toContain('Software Engineer')
    expect(panelText()).toContain('Step: My Information')

    panelButton('Fill this step').click()
    await new Promise((r) => setTimeout(r, 300))
    expect(document.querySelector<HTMLInputElement>('[data-automation-id="legalNameSection_firstName"]')!.value).toBe(
      'Asha',
    )
    expect(panelText()).toContain('1 filled')
    expect(panelText()).toContain('1 need you')

    document.querySelector<HTMLTextAreaElement>('textarea')!.value = 'Your payments platform'
    document.querySelector<HTMLButtonElement>('[data-automation-id="pageFooterNextButton"]')!.click()
    await tick()
    expect(b.state()?.answers).toEqual([{ question: 'Why do you want to work here?', value: 'Your payments platform' }])

    page('<p>All your answers</p>', { step: 'Review', next: 'Submit' })
    ;(controller as unknown as { watch: () => void }).watch()
    expect(panelText()).toContain('click Submit on the page yourself')

    document.querySelector<HTMLButtonElement>('[data-automation-id="pageFooterNextButton"]')!.click()
    await tick()
    expect(b.state()?.submitClickedAt).toBeTypeOf('number')

    document.body.innerHTML = '<main><h2>Application Submitted</h2><p>Thank you for applying!</p></main>'
    ;(controller as unknown as { watch: () => void }).watch()
    await tick()
    await tick()

    const complete = b.sent.find((r) => r.type === 'complete')
    expect(complete).toEqual({
      type: 'complete',
      itemId: 'item1',
      answers: [{ question: 'Why do you want to work here?', value: 'Your payments platform' }],
    })
    expect(panelText()).toContain('Marked as applied in JobStride.')
    expect(b.state()?.completed).toBe(true)
  })

  it('asks for the key when there is none', async () => {
    const b = backend({ hasKey: false })
    page(text('a', 'A'))
    controller = new Controller({ ask: b.ask, doc: document, url: () => appUrl, now: () => Date.now(), testing: true })
    await controller.start()
    expect(panelText()).toContain('paste your extension key')
    expect(b.sent.some((r) => r.type === 'lookup')).toBe(false)
  })

  it('offers the open jobs on the site when this page is not in the list', async () => {
    const b = backend({ listed: false })
    page(text('a', 'A'))
    controller = new Controller({ ask: b.ask, doc: document, url: () => appUrl, now: () => Date.now(), testing: true })
    await controller.start()
    expect(panelText()).toContain('not one of your JobStride manual jobs')

    ;[...document.querySelector('[data-jobstride-panel]')!.shadowRoot!.querySelectorAll('li button')][0]!.dispatchEvent(
      new MouseEvent('click'),
    )
    await tick()
    expect(panelText()).toContain('Fill this step')
    expect(b.state()?.item.id).toBe('item1')
  })

  it('does not mark a job applied on a confirmation it did not see submitted, but offers the button', async () => {
    const b = backend()
    document.body.innerHTML = '<main><p>Thank you for applying!</p></main>'
    controller = new Controller({ ask: b.ask, doc: document, url: () => appUrl, now: () => Date.now(), testing: true })
    await controller.start()
    expect(b.sent.some((r) => r.type === 'complete')).toBe(false)
    expect(panelText()).toContain('Mark as applied in JobStride')
  })

  it('never puts page or server text into the panel as HTML', async () => {
    const b = backend()
    const evil = { ...item, job: { ...item.job, title: '<img src=x onerror=alert(1)>' } }
    const ask = (async (r: Request) =>
      r.type === 'lookup' ? { ok: true, data: { item: evil, sameSite: [] } } : b.raw(r)) as never
    page(text('a', 'A'))
    controller = new Controller({ ask, doc: document, url: () => appUrl, now: () => Date.now(), testing: true })
    await controller.start()
    const root = document.querySelector('[data-jobstride-panel]')!.shadowRoot!
    expect(root.querySelector('img')).toBeNull()
    expect(root.textContent).toContain('<img src=x onerror=alert(1)>')
  })
})

describe('Controller safety', () => {
  const otherJobUrl = 'https://acme.wd3.myworkdayjobs.com/External/job/Mumbai/Data-Analyst_R9/apply/applyManually'

  it("does not carry another job's application over to this page", async () => {
    const b = backend({
      listed: false,
      state: { item, answers: [{ question: 'Why us?', value: 'x' }], submitClickedAt: undefined },
    })
    page(text('a', 'A'))
    controller = new Controller({
      ask: b.ask,
      doc: document,
      url: () => otherJobUrl,
      now: () => Date.now(),
      testing: true,
    })
    await controller.start()
    expect(panelText()).toContain('not one of your JobStride manual jobs')

    page('<p>Review</p>', { step: 'Review', next: 'Submit' })
    document.querySelector<HTMLButtonElement>('[data-automation-id="pageFooterNextButton"]')!.click()
    document.body.innerHTML = '<main><p>Thank you for applying!</p></main>'
    ;(controller as unknown as { watch: () => void }).watch()
    await tick()
    expect(b.sent.some((r) => r.type === 'complete')).toBe(false)
  })

  it('follows a Submit to a confirmation on another page', async () => {
    const b = backend({ listed: false, state: { item, answers: [], submitClickedAt: Date.now() - 5000 } })
    document.body.innerHTML = '<main><h2>Application Submitted</h2></main>'
    controller = new Controller({
      ask: b.ask,
      doc: document,
      url: () => 'https://acme.wd3.myworkdayjobs.com/External/userHome',
      now: () => Date.now(),
      testing: true,
    })
    await controller.start()
    await tick()
    expect(b.sent.find((r) => r.type === 'complete')).toMatchObject({ itemId: 'item1' })
  })

  it("ignores clicks made by the page's own scripts", async () => {
    const b = backend()
    page('<p>Review</p>', { step: 'Review', next: 'Submit' })
    controller = new Controller({ ask: b.ask, doc: document, url: () => appUrl, now: () => Date.now() })
    await controller.start()
    document.querySelector<HTMLButtonElement>('[data-automation-id="pageFooterNextButton"]')!.click()
    await tick()
    expect(b.state()?.submitClickedAt).toBeUndefined()
    expect(document.querySelector('[data-jobstride-panel]')!.shadowRoot).toBeNull() // closed to the page
  })

  it('never fills a sign-in page', async () => {
    const b = backend()
    document.body.innerHTML = `<div data-automation-id="signInContent">
      <div data-automation-id="formField-email"><label>Email</label><input type="text"></div>
      <div data-automation-id="formField-password"><label>Password</label><input type="password"></div></div>`
    controller = new Controller({ ask: b.ask, doc: document, url: () => appUrl, now: () => Date.now(), testing: true })
    await controller.start()
    expect(panelText()).toContain('Sign in, or create your account')
    await (controller as unknown as { fill: () => Promise<void> }).fill()
    expect(b.sent.some((r) => r.type === 'resolve')).toBe(false)
  })
})

describe('Controller on other job boards', () => {
  it('fills a Lever form, keeps typed answers, and marks the job applied after the thank-you page', async () => {
    const leverUrl = 'https://jobs.lever.co/acme/d0704c83-8c0f-4545-8a40-eb48bcfec299/apply'
    const b = backend()
    lever()
    let url = leverUrl
    controller = new Controller({ ask: b.ask, doc: document, url: () => url, now: () => Date.now(), testing: true })
    await controller.start()
    expect(panelText()).toContain('Software Engineer')

    panelButton('Fill this step').click()
    await new Promise((r) => setTimeout(r, 300))
    expect(b.sent.find((r) => r.type === 'resolve')).toMatchObject({ itemId: 'item1' })
    expect(panelText()).toContain('then click Submit on the page yourself')

    document.querySelector<HTMLTextAreaElement>('textarea')!.value = '30 days'
    document.querySelector<HTMLButtonElement>('#btn-submit')!.click()
    await tick()
    expect(b.state()?.submitClickedAt).toBeTypeOf('number')
    expect(b.state()?.answers).toEqual([{ question: 'Notice Period', value: '30 days' }])

    url = 'https://jobs.lever.co/acme/d0704c83-8c0f-4545-8a40-eb48bcfec299/thanks'
    document.body.innerHTML = '<main><h2>Application submitted!</h2></main>'
    ;(controller as unknown as { watch: () => void }).watch()
    await tick()
    await tick()
    expect(b.sent.find((r) => r.type === 'complete')).toMatchObject({
      itemId: 'item1',
      answers: [{ question: 'Notice Period', value: '30 days' }],
    })
    expect(panelText()).toContain('Marked as applied in JobStride.')
  })

  it('offers every open job when an application lives on another site (Amazon)', async () => {
    const other: ManualItem = {
      ...item,
      id: 'item2',
      job: { ...item.job, id: 'j2', company: 'Amazon', title: 'SDE I' },
    }
    const b = backend()
    const ask = (async (r: Request) =>
      r.type === 'lookup' ? { ok: true, data: { item: null, sameSite: [], open: [other] } } : b.raw(r)) as never
    document.body.innerHTML = '<form><input name="a"><input name="b"></form>'
    controller = new Controller({
      ask,
      doc: document,
      url: () => 'https://account.amazon.jobs/en-US/applicant/jobs/123/apply',
      now: () => Date.now(),
      testing: true,
    })
    await controller.start()
    expect(panelText()).toContain('If this is the application for one of your jobs, pick it')
    expect(panelText()).toContain('Amazon · SDE I')
  })
})

describe('submits and frames on other sites', () => {
  it('counts a Submit only on the site it was clicked on, and only for a while', () => {
    const now = Date.now()
    const state = { item, answers: [], submitClickedAt: now - 60_000, submitHost: 'jobs.lever.co' }
    expect(submitPending(state, now, 'https://jobs.lever.co/acme/1/thanks')).toBe(true)
    expect(submitPending(state, now, 'https://www.acme.com/success')).toBe(false)
    expect(
      submitPending({ ...state, submitClickedAt: now - 11 * 60_000 }, now, 'https://jobs.lever.co/acme/1/thanks'),
    ).toBe(false)
    expect(
      submitPending(
        { ...state, submitHost: 'acme.wd3.myworkdayjobs.com' },
        now,
        'https://acme.wd3.myworkdayjobs.com/userHome',
      ),
    ).toBe(true)
  })

  it('points to an application embedded from a job board in a frame', async () => {
    const b = backend({ listed: false })
    document.body.innerHTML =
      '<main><h1>Careers</h1><iframe src="https://job-boards.greenhouse.io/embed/job_app?for=acme&token=1"></iframe></main>'
    controller = new Controller({
      ask: b.ask,
      doc: document,
      url: () => 'https://www.acme.com/careers/1',
      now: () => Date.now(),
      testing: true,
    })
    await controller.start()
    expect(panelText()).toContain('embedded from a job site')
    const link = document.querySelector('[data-jobstride-panel]')!.shadowRoot!.querySelector('a')!
    expect(link.getAttribute('href')).toBe('https://job-boards.greenhouse.io/embed/job_app?for=acme&token=1')
  })
})

describe('mergeAnswers', () => {
  it('keeps the latest answer per question', () => {
    expect(
      mergeAnswers(
        [{ question: 'Why us?', value: 'a' }],
        [
          { question: 'why us?', value: 'b' },
          { question: 'Notice?', value: '30' },
        ],
      ),
    ).toEqual([
      { question: 'why us?', value: 'b' },
      { question: 'Notice?', value: '30' },
    ])
  })
})
