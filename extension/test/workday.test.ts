import { beforeAll, describe, expect, it } from 'vitest'

import { timing } from '../src/workday/fill'
import { LIMITS, scanStep, shorten } from '../src/workday/scan'
import { pageDetails } from '../src/workday/details'
import { clearMarks, fillStep, typedAnswers, STATUS_ATTR } from '../src/workday/step'
import { isApplicationPage, nextButton, pageKind, sameJobPage, stepName } from '../src/workday/steps'
import { byRef } from '../src/workday/dom'
import type { ResolvedField, ScannedField } from '../src/types'
import {
  checkbox,
  date,
  dropdown,
  file,
  group,
  installDataTransfer,
  page,
  prompt,
  radios,
  text,
  textarea,
} from './fake-workday'

beforeAll(() => {
  installDataTransfer()
  Object.assign(timing, { searchMs: 300, pickedMs: 200, listCloseMs: 200 })
})

function myInformation(): void {
  page(
    [
      prompt('source', 'How Did You Hear About Us?', ['Company Website', 'Job Board > LinkedIn', 'Referral']),
      radios('previousWorker', 'Have you previously worked for Acme?', ['Yes', 'No']),
      text('legalNameSection_firstName', 'Given Name(s)'),
      text('legalNameSection_lastName', 'Family Name'),
      text('email', 'Email Address', true, 'asha@example.test'),
      dropdown('phoneType', 'Phone Device Type', ['Landline', 'Mobile']),
      prompt('countryPhoneCode', 'Country Phone Code', ['India (+91)', 'Indonesia (+62)']),
      text('phoneNumber', 'Phone Number'),
      textarea('why', 'Why do you want to work here?'),
      text('nickname', 'Nickname', false),
      checkbox('agree', 'I have read and agree to the terms and conditions'),
    ].join(''),
  )
}

const byLabel = (fields: ScannedField[], label: string) => fields.find((f) => f.label === label)!

describe('scanning a step', () => {
  it('reads labels, kinds, required marks, options and what fields hold', async () => {
    myInformation()
    const fields = (await scanStep()).map((s) => s.field)

    expect(fields.map((f) => f.label)).toEqual([
      'How Did You Hear About Us?',
      'Have you previously worked for Acme?',
      'Given Name(s)',
      'Family Name',
      'Email Address',
      'Phone Device Type',
      'Country Phone Code',
      'Phone Number',
      'Why do you want to work here?',
      'Nickname',
      'I have read and agree to the terms and conditions',
    ])
    expect(byLabel(fields, 'How Did You Hear About Us?')).toMatchObject({
      kind: 'multiselect',
      required: true,
      options: [],
    })
    expect(byLabel(fields, 'Have you previously worked for Acme?')).toMatchObject({
      kind: 'radio',
      options: ['Yes', 'No'],
    })
    expect(byLabel(fields, 'Phone Device Type')).toMatchObject({
      kind: 'select',
      options: ['Landline', 'Mobile'],
      value: '',
    })
    expect(byLabel(fields, 'Email Address')).toMatchObject({ kind: 'text', value: 'asha@example.test' })
    expect(byLabel(fields, 'Nickname').required).toBe(false)
    expect(byLabel(fields, 'Why do you want to work here?').kind).toBe('textarea')
    expect(byLabel(fields, 'I have read and agree to the terms and conditions').kind).toBe('checkbox')
    expect(document.querySelector('[role="listbox"]')).toBeNull() // dropdowns are closed again after reading
  })

  it('names the group a field sits in and finds the resume upload', async () => {
    page(
      file() +
        group('Work Experience 1', text('jobTitle', 'Job Title') + date('startDate', 'From', ['month', 'year'])) +
        group('Education 1', prompt('school', 'School or University', ['RV College of Engineering', 'Other'])),
      { step: 'My Experience' },
    )
    const fields = (await scanStep()).map((s) => s.field)

    expect(fields.find((f) => f.kind === 'file')).toMatchObject({ label: 'Upload a file', value: '' })
    expect(byLabel(fields, 'Job Title').section).toBe('Work Experience 1')
    expect(byLabel(fields, 'From')).toMatchObject({ kind: 'date', section: 'Work Experience 1' })
    expect(byLabel(fields, 'School or University').section).toBe('Education 1')
  })
})

describe('filling a step', () => {
  it('fills every kind of control and leaves consent boxes to the user', async () => {
    myInformation()
    const answers: Record<string, Omit<ResolvedField, 'ref'>> = {
      'How Did You Hear About Us?': { status: 'CHECK', text: 'LinkedIn', alternates: ['Company Website'] },
      'Have you previously worked for Acme?': { status: 'CHECK', text: 'No' },
      'Given Name(s)': { status: 'FILLED', text: 'Asha' },
      'Family Name': { status: 'FILLED', text: 'Rao' },
      'Email Address': { status: 'KEPT' },
      'Phone Device Type': { status: 'FILLED', text: 'Mobile' },
      'Country Phone Code': { status: 'FILLED', text: 'India' },
      'Phone Number': { status: 'FILLED', text: '9000000000' },
      'Why do you want to work here?': { status: 'NEEDS_YOU', note: 'Nothing in your profile fits this' },
      Nickname: { status: 'SKIPPED' },
      'I have read and agree to the terms and conditions': { status: 'YOURS', note: 'Read it and tick it yourself' },
    }

    let asked: ScannedField[] = []
    const report = await fillStep({
      resolve: async (_step, fields) => {
        asked = fields
        return {
          ok: true,
          data: { fields: fields.map((f) => ({ ref: f.ref, ...answers[f.label]! })), resumeName: '', resumeUrl: '' },
        }
      },
      resume: async () => null,
    })

    expect(report.step).toBe('My Information')
    expect(asked).toHaveLength(11)
    const status = Object.fromEntries(report.fields.map((f) => [f.label, f.status]))
    expect(status).toMatchObject({
      'How Did You Hear About Us?': 'CHECK',
      'Given Name(s)': 'FILLED',
      'Phone Device Type': 'FILLED',
      'Country Phone Code': 'FILLED',
      'Why do you want to work here?': 'NEEDS_YOU',
      'I have read and agree to the terms and conditions': 'YOURS',
    })

    const input = (aid: string) => document.querySelector<HTMLInputElement>(`[data-automation-id="${aid}"]`)!
    expect(input('legalNameSection_firstName').value).toBe('Asha')
    expect(input('phoneNumber').value).toBe('9000000000')
    expect(input('email').value).toBe('asha@example.test')
    expect(document.querySelector('[data-automation-id="phoneType"]')!.textContent).toBe('Mobile')

    const selected = (aid: string) =>
      [...document.querySelectorAll(`[data-automation-id="formField-${aid}"] [data-automation-id="selectedItem"]`)].map(
        (s) => s.textContent,
      )
    expect(selected('source')).toEqual(['Job Board > LinkedIn'])
    expect(selected('countryPhoneCode')).toEqual(['India (+91)'])

    const radiosChecked = [
      ...document.querySelectorAll<HTMLInputElement>('[data-automation-id="formField-previousWorker"] input:checked'),
    ]
    expect(radiosChecked.map((r) => r.nextElementSibling?.textContent)).toEqual(['No'])
    expect(document.querySelector<HTMLInputElement>('[data-automation-id="formField-agree"] input')!.checked).toBe(
      false,
    )

    const marks = [...document.querySelectorAll(`[${STATUS_ATTR}]`)].map((e) => e.getAttribute(STATUS_ATTR))
    expect(marks.sort()).toEqual(['check', 'check', 'needs', 'yours'])
    clearMarks()
    expect(document.querySelectorAll(`[${STATUS_ATTR}]`)).toHaveLength(0)
  })

  it('tries the next answer when a search finds nothing, and reports what it could not fill', async () => {
    page(
      prompt('school', 'School or University', ['Other', 'IIT Bombay']) +
        dropdown('degree', 'Degree', ['B.Tech', 'M.Tech']),
      {
        step: 'My Experience',
      },
    )
    const report = await fillStep({
      resolve: async (_s, fields) => ({
        ok: true,
        data: {
          fields: fields.map((f) =>
            f.label === 'Degree'
              ? { ref: f.ref, status: 'FILLED' as const, text: 'B.E.' }
              : {
                  ref: f.ref,
                  status: 'FILLED' as const,
                  text: 'RV College of Engineering',
                  alternates: ['Visvesvaraya Technological University', 'Other'],
                },
          ),
          resumeName: '',
          resumeUrl: '',
        },
      }),
      resume: async () => null,
    })

    const school = report.fields.find((f) => f.label === 'School or University')!
    expect(school.status).toBe('FILLED')
    expect(document.querySelector('[data-automation-id="selectedItem"]')!.textContent).toBe('Other')

    const degree = report.fields.find((f) => f.label === 'Degree')!
    expect(degree).toMatchObject({ status: 'FAILED', note: 'No option matches “B.E.”' })
    expect(document.querySelector('[role="listbox"]')).toBeNull()
  })

  it('types dates into the separate boxes, adds skills and uploads the resume', async () => {
    page(
      file() +
        date('endDate', 'To (Actual or Expected)', ['month', 'year']) +
        date('sigDate', 'Date', ['month', 'day', 'year']) +
        prompt('skills', 'Type to Add Skills', ['Go', 'Java', 'PostgreSQL'], false),
      { step: 'My Experience' },
    )
    const report = await fillStep({
      resolve: async (_s, fields) => ({
        ok: true,
        data: {
          fields: fields.map((f) => {
            if (f.kind === 'file') return { ref: f.ref, status: 'FILLED' as const, text: 'Asha Rao.pdf' }
            if (f.label === 'Date') return { ref: f.ref, status: 'FILLED' as const, text: '12/08/2026' }
            if (f.label.startsWith('To')) return { ref: f.ref, status: 'FILLED' as const, text: '2025' }
            return { ref: f.ref, status: 'FILLED' as const, choices: ['Go', 'Kubernetes', 'PostgreSQL'] }
          }),
          resumeName: 'Asha Rao.pdf',
          resumeUrl: '',
        },
      }),
      resume: async () => ({ name: 'Asha Rao.pdf', type: 'application/pdf', base64: btoa('%PDF-1.4') }),
    })

    const box = (aid: string, part: string) =>
      document.querySelector<HTMLInputElement>(
        `[data-automation-id="formField-${aid}"] [data-automation-id="dateSection${part}-input"]`,
      )!.value
    expect([box('sigDate', 'Month'), box('sigDate', 'Day'), box('sigDate', 'Year')]).toEqual(['12', '08', '2026'])
    expect([box('endDate', 'Month'), box('endDate', 'Year')]).toEqual(['', '2025'])
    expect(report.fields.find((f) => f.label.startsWith('To'))).toMatchObject({
      status: 'CHECK',
      note: 'Only the year is known: add the month',
    })

    const skills = [
      ...document.querySelectorAll('[data-automation-id="formField-skills"] [data-automation-id="selectedItem"]'),
    ].map((s) => s.textContent)
    expect(skills).toEqual(['Go', 'PostgreSQL'])

    const upload = document.querySelector<HTMLInputElement>('input[type="file"]')!
    expect(upload.files?.[0]?.name).toBe('Asha Rao.pdf')
    expect(report.fields.find((f) => f.kind === 'file')!.status).toBe('FILLED')
  })

  it('looks again for questions an answer revealed', async () => {
    page(radios('relative', 'Are you related to an employee?', ['Yes', 'No']))
    document.querySelectorAll('input[type="radio"]')[0]!.addEventListener('change', () => {
      document.querySelector('form')!.insertAdjacentHTML('beforeend', text('relativeName', 'Name of the employee'))
    })
    const asked: string[][] = []
    const report = await fillStep({
      resolve: async (_s, fields) => {
        asked.push(fields.map((f) => f.label))
        return {
          ok: true,
          data: {
            fields: fields.map((f) =>
              f.kind === 'radio'
                ? { ref: f.ref, status: 'FILLED' as const, text: 'Yes' }
                : { ref: f.ref, status: 'NEEDS_YOU' as const },
            ),
            resumeName: '',
            resumeUrl: '',
          },
        }
      },
      resume: async () => null,
    })
    expect(asked).toEqual([['Are you related to an employee?'], ['Name of the employee']])
    expect(report.fields.map((f) => f.status)).toEqual(['FILLED', 'NEEDS_YOU'])
  })

  it('shows the server error and fills nothing', async () => {
    myInformation()
    const report = await fillStep({
      resolve: async () => ({ ok: false, code: 'CLOSED', message: 'this item is already closed' }),
      resume: async () => null,
    })
    expect(report.error).toBe('this item is already closed')
    expect(document.querySelector<HTMLInputElement>('[data-automation-id="legalNameSection_firstName"]')!.value).toBe(
      '',
    )
  })
})

describe('typed answers', () => {
  it('keeps answers to questions JobStride could not answer, never personal group entries', async () => {
    page(
      textarea('why', 'Why do you want to work here?') +
        group('Work Experience 1', text('jobTitle', 'Job Title')) +
        text('city', 'City'),
    )
    const report = await fillStep({
      resolve: async (_s, fields) => ({
        ok: true,
        data: {
          fields: fields.map((f) => ({
            ref: f.ref,
            status: f.label === 'City' ? ('FILLED' as const) : ('NEEDS_YOU' as const),
            text: 'Bengaluru',
          })),
          resumeName: '',
          resumeUrl: '',
        },
      }),
      resume: async () => null,
    })

    for (const f of report.fields) {
      const input = byRef(document, f.ref)!.querySelector<HTMLInputElement | HTMLTextAreaElement>('input, textarea')!
      if (f.status === 'NEEDS_YOU')
        input.value = f.label === 'Job Title' ? 'Backend Developer' : 'The payments platform team'
    }
    expect(typedAnswers(report)).toEqual([
      { question: 'Why do you want to work here?', value: 'The payments platform team' },
    ])
  })
})

describe('real pages', () => {
  it('shortens very long questions to what the server accepts, keeping the question at the end', async () => {
    const intro = 'Barclays is required by regulators to ask the following of every applicant. '.repeat(20)
    page(radios('dismissed', `${intro}Have you ever been dismissed from employment?`, ['Yes', 'No']), {
      step: 'Application Questions',
    })
    const [field] = (await scanStep()).map((s) => s.field)
    expect(field!.label.length).toBeLessThanOrEqual(LIMITS.label)
    expect(field!.label.startsWith('Barclays is required')).toBe(true)
    expect(field!.label.endsWith('Have you ever been dismissed from employment?')).toBe(true)
    expect(shorten('short', 10)).toBe('short')
  })

  it('names the step from the heading above the questions, not the job title at the top', () => {
    document.body.innerHTML = `
      <header><h2>Java Kafka Developer</h2></header>
      <div data-automation-id="applyFlowPage">
        <h2>Application Questions</h2>
        <form>${text('q1', 'Notice period (days)')}</form>
        <button data-automation-id="pageFooterNextButton">Save and Continue</button>
      </div>`
    expect(stepName()).toBe('Application Questions')

    document.body.insertAdjacentHTML(
      'afterbegin',
      '<ol data-automation-id="progressBar"><li aria-current="step">Voluntary Disclosures</li></ol>',
    )
    expect(stepName()).toBe('Voluntary Disclosures')
  })

  it('copies the page structure for support without anything the fields hold', () => {
    page(
      text('legalNameSection_firstName', 'Given Name(s)', true, 'Asha') +
        dropdown('phoneType', 'Phone Device Type', ['Mobile']),
    )
    const details = pageDetails(
      document,
      'https://acme.wd3.myworkdayjobs.com/External/job/X_R1/apply/applyManually?token=secret',
    )
    const parsed = JSON.parse(details)
    expect(parsed.page).toBe('https://acme.wd3.myworkdayjobs.com/External/job/X_R1/apply/applyManually')
    expect(parsed.step).toBe('My Information')
    expect(parsed.fields.map((f: { label: string }) => f.label)).toEqual(['Given Name(s)', 'Phone Device Type'])
    expect(details).not.toContain('Asha')
    expect(details).not.toContain('secret')
  })
})

describe('safety', () => {
  it('never ticks a single checkbox the server did not leave as harmless, even when told to', async () => {
    page(
      checkbox('declare', 'I hereby declare the information is true') +
        checkbox('current', 'I currently work here', false),
    )
    const report = await fillStep({
      resolve: async (_s, fields) => ({
        ok: true,
        data: {
          fields: fields.map((f) => ({ ref: f.ref, status: 'FILLED' as const, choices: ['Yes'] })),
          resumeName: '',
          resumeUrl: '',
        },
      }),
      resume: async () => null,
    })
    const boxes = [...document.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')]
    expect(boxes.map((b) => b.checked)).toEqual([false, true])
    expect(report.fields[0]).toMatchObject({ status: 'FAILED', note: 'Tick this yourself' })
  })

  it('skips sign-in and password fields when scanning', async () => {
    page(
      text('first', 'Given Name(s)') +
        '<div data-automation-id="formField-pw"><label>Password</label><input type="password"></div>',
    )
    expect((await scanStep()).map((s) => s.field.label)).toEqual(['Given Name(s)'])
  })

  it('never keeps private answers for other forms', async () => {
    page(text('ssn', 'National ID number') + text('addr', 'Address Line 1') + textarea('why', 'Why this role?'), {
      step: 'My Information',
    })
    const resolveAll = {
      resolve: async (_s: string, fields: ScannedField[]) => ({
        ok: true as const,
        data: {
          fields: fields.map((f) => ({ ref: f.ref, status: 'NEEDS_YOU' as const })),
          resumeName: '',
          resumeUrl: '',
        },
      }),
      resume: async () => null,
    }
    const report = await fillStep(resolveAll)
    for (const el of document.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>('input, textarea'))
      el.value = 'typed'
    expect(typedAnswers(report).map((a) => a.question)).toEqual(['Why this role?'])

    page(textarea('lang', 'Preferred language for this form'), { step: 'Self Identify' })
    const private_ = await fillStep(resolveAll)
    document.querySelector('textarea')!.value = 'English'
    expect(typedAnswers(private_)).toEqual([])
  })
})

describe('where the page is', () => {
  it('knows the same job across application and job pages, like the server', () => {
    expect(
      sameJobPage(
        'https://x.wd5.myworkdayjobs.com/en-US/Site/job/City/Title_R1/apply',
        'https://x.wd5.myworkdayjobs.com/Site/job/City/Title_R1',
      ),
    ).toBe(true)
    expect(
      sameJobPage(
        'https://x.wd5.myworkdayjobs.com/Site/job/City/Title_R1/apply',
        'https://x.wd5.myworkdayjobs.com/Site/job/City/Title_R2',
      ),
    ).toBe(false)
    expect(
      sameJobPage(
        'https://x.wd5.myworkdayjobs.com/Site/job/City/Title_R1',
        'https://y.wd5.myworkdayjobs.com/Site/job/City/Title_R1',
      ),
    ).toBe(false)
  })

  it('knows application pages', () => {
    expect(
      isApplicationPage('https://acme.wd3.myworkdayjobs.com/en-US/External/job/Pune/SE_R1/apply/applyManually'),
    ).toBe(true)
    expect(isApplicationPage('https://acme.wd3.myworkdayjobs.com/en-US/External/job/Pune/SE_R1')).toBe(false)
  })

  it('tells sign-in, start, form, review and submitted apart', () => {
    document.body.innerHTML = '<div data-automation-id="signInContent"><input type="password"></div>'
    expect(pageKind()).toBe('signin')

    document.body.innerHTML =
      '<a data-automation-id="autofillWithResume">Autofill with Resume</a><a data-automation-id="applyManually">Apply Manually</a>'
    expect(pageKind()).toBe('start')

    myInformation()
    expect(pageKind()).toBe('form')
    expect(stepName()).toBe('My Information')
    expect(nextButton()?.textContent).toBe('Save and Continue')

    page('<p>Everything you entered</p>', { step: 'Review', next: 'Submit' })
    expect(pageKind()).toBe('review')

    document.body.insertAdjacentHTML(
      'beforeend',
      '<div role="dialog"><h2>Application Submitted</h2><p>Thank you for applying.</p></div>',
    )
    expect(pageKind()).toBe('submitted')
  })
})
