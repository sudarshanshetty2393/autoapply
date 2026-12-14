import { beforeAll, describe, expect, it } from 'vitest'

import { scanGeneric } from '../src/generic/scan'
import { formButton, genericPageKind, genericSite } from '../src/generic/site'
import { timing } from '../src/workday/fill'
import { fillStep, typedAnswers } from '../src/workday/step'
import type { ResolvedField, ScannedField } from '../src/types'
import { ashby, greenhouse, keka, lever } from './fake-boards'
import { installDataTransfer } from './fake-workday'

beforeAll(() => {
  installDataTransfer()
  Object.assign(timing, { searchMs: 300, pickedMs: 200, listCloseMs: 200 })
})

const summary = async () =>
  (await scanGeneric()).map(({ field: f }) => ({
    label: f.label,
    kind: f.kind,
    required: f.required,
    options: f.options,
    section: f.section,
  }))

/** answer fills every question with a fixed answer per label (undefined = nothing to say). */
function answering(byLabel: Record<string, Omit<ResolvedField, 'ref'> | undefined>) {
  return {
    resolve: async (_step: string, fields: ScannedField[]) => ({
      ok: true as const,
      data: {
        fields: fields.map((f) => ({
          ref: f.ref,
          ...(byLabel[f.label] ?? { status: f.required ? ('NEEDS_YOU' as const) : ('SKIPPED' as const) }),
        })),
        resumeName: 'Asha Rao.pdf',
        resumeUrl: '',
      },
    }),
    resume: async () => ({ name: 'Asha Rao.pdf', type: 'application/pdf', base64: btoa('%PDF-1.4') }),
  }
}

describe('reading other boards', () => {
  it('reads Lever forms: label boxes, the resume upload and custom questions', async () => {
    lever()
    expect(await summary()).toEqual([
      { label: 'Resume', kind: 'file', required: true, options: [], section: '' },
      { label: 'Full name', kind: 'text', required: true, options: [], section: '' },
      { label: 'Email', kind: 'text', required: true, options: [], section: '' },
      { label: 'Phone', kind: 'text', required: true, options: [], section: '' },
      { label: 'Notice Period', kind: 'textarea', required: true, options: [], section: '' },
    ])
    expect(formButton(document)?.textContent).toBe('Submit application')
  })

  it("reads Greenhouse forms: searchable dropdowns, the phone's country picker, attachments and checkbox groups", async () => {
    greenhouse()
    const fields = await summary()
    expect(fields.map((f) => [f.label, f.kind])).toEqual([
      ['First Name', 'text'],
      ['Country', 'combobox'],
      ['Country Phone Code', 'combobox'],
      ['Phone', 'text'],
      ['Resume', 'file'],
      ['Cover Letter', 'file'],
      ['How did you hear about Twilio?', 'checkbox'],
      ['By checking this box, I confirm I have read the notice', 'checkbox'],
    ])
    expect(fields[6]!.options).toEqual(['Careers Website', 'LinkedIn'])
    expect(fields.filter((f) => f.required).map((f) => f.label)).toContain('Resume')
  })

  it("reads Ashby forms: Yes/No buttons as one question, never Ashby's own autofill upload or hidden inputs", async () => {
    ashby()
    expect(await summary()).toEqual([
      { label: 'Full Name', kind: 'text', required: true, options: [], section: '' },
      {
        label: 'Have you worked at Snowflake in the past?',
        kind: 'radio',
        required: true,
        options: ['Yes', 'No'],
        section: '',
      },
      { label: 'Location', kind: 'combobox', required: false, options: [], section: '' },
    ])
  })

  it('reads Keka forms: hidden select2 dropdowns, phone code and currency boxes, education entries; never the CAPTCHA', async () => {
    keka()
    const fields = await summary()
    expect(fields.map((f) => [f.label, f.kind, f.section])).toEqual([
      ['First Name', 'text', ''],
      ['Country Phone Code', 'select', ''],
      ['Mobile Phone', 'text', ''],
      ['Currency', 'select', ''],
      ['Current Salary', 'text', ''],
      ['Course', 'text', 'Education 1'],
      ['Resume', 'file', ''],
      ['', 'checkbox', ''],
    ])
    expect(formButton(document)?.textContent).toBe('Apply Now')
  })
})

describe('filling other boards', () => {
  it('fills Greenhouse: text, searchable dropdowns with alternates, checkbox groups and the resume; never the acknowledgement', async () => {
    greenhouse()
    const report = await fillStep(
      answering({
        'First Name': { status: 'FILLED', text: 'Asha' },
        Country: { status: 'FILLED', text: 'Bharat', alternates: ['India'] },
        'Country Phone Code': { status: 'FILLED', text: 'India' },
        Phone: { status: 'FILLED', text: '9000000000' },
        Resume: { status: 'FILLED', text: 'Asha Rao.pdf' },
        'Cover Letter': { status: 'SKIPPED' },
        'How did you hear about Twilio?': { status: 'CHECK', text: 'Careers Website' },
        'By checking this box, I confirm I have read the notice': { status: 'FILLED', choices: ['Acknowledge'] },
      }),
      document,
      genericSite,
    )

    expect((document.getElementById('first_name') as HTMLInputElement).value).toBe('Asha')
    expect((document.getElementById('phone') as HTMLInputElement).value).toBe('9000000000')
    expect([...document.querySelectorAll('.select__single-value')].map((e) => e.textContent)).toEqual([
      'India',
      'India +91',
    ])
    expect((document.getElementById('q1_a') as HTMLInputElement).checked).toBe(true)
    expect((document.getElementById('q2_a') as HTMLInputElement).checked).toBe(false)
    expect((document.getElementById('resume') as HTMLInputElement).files?.[0]?.name).toBe('Asha Rao.pdf')
    expect((document.getElementById('cover_letter') as HTMLInputElement).files ?? null).toBeNull()
    expect(report.fields.find((f) => f.label.startsWith('By checking'))).toMatchObject({
      status: 'FAILED',
      note: 'Tick this yourself',
    })
  })

  it('presses Ashby Yes/No buttons and picks from its location search', async () => {
    ashby()
    await fillStep(
      answering({
        'Full Name': { status: 'FILLED', text: 'Asha Rao' },
        'Have you worked at Snowflake in the past?': { status: 'CHECK', text: 'No' },
        Location: { status: 'FILLED', text: 'Bengaluru' },
      }),
      document,
      genericSite,
    )
    const pressed = [...document.querySelectorAll('._yesno_1 button')].filter((b) => b.classList.contains('_active_1'))
    expect(pressed.map((b) => b.textContent)).toEqual(['No'])
    expect(document.querySelector('.select__single-value')?.textContent).toBe('Bengaluru Rural')
  })

  it("chooses Keka's hidden select2 dropdowns by their real select, and leaves its consent box alone", async () => {
    keka()
    const report = await fillStep(
      answering({
        'First Name': { status: 'FILLED', text: 'Asha' },
        'Country Phone Code': { status: 'FILLED', text: '+91' },
        'Mobile Phone': { status: 'FILLED', text: '9000000000' },
        Currency: { status: 'FILLED', text: 'INR' },
        '': { status: 'YOURS' },
      }),
      document,
      genericSite,
    )
    expect((document.getElementById('mobilePhone.countryCode') as HTMLSelectElement).value).toBe('+91')
    expect((document.getElementById('mobilePhone.number') as HTMLInputElement).value).toBe('9000000000')
    expect((document.getElementById('currentSalary.currency') as HTMLSelectElement).value).toBe('INR')
    expect((document.getElementById('candidateConsent') as HTMLInputElement).checked).toBe(false)
    expect((document.getElementById('captcha') as HTMLInputElement).value).toBe('')
    expect(report.fields.find((f) => f.label === 'Country Phone Code')).toMatchObject({
      status: 'CHECK',
      note: 'Check the box shows it',
    })
  })

  it("keeps the answer the user typed into a question JobStride couldn't answer", async () => {
    lever()
    const report = await fillStep(
      answering({ 'Full name': { status: 'FILLED', text: 'Asha Rao' } }),
      document,
      genericSite,
    )
    document.querySelector<HTMLTextAreaElement>('textarea')!.value = '30 days'
    expect(typedAnswers(report)).toEqual([{ question: 'Notice Period', value: '30 days' }])
  })
})

describe('where a general page is', () => {
  it('tells sign-in, form and submitted apart', () => {
    document.body.innerHTML = '<form><input type="email"><input type="password"><button>Sign in</button></form>'
    expect(genericPageKind(document, 'https://x.example/login')).toBe('signin')

    lever()
    expect(genericPageKind(document, 'https://jobs.lever.co/acme/1/apply')).toBe('form')
    expect(genericSite.submits(formButton(document)!, document)).toBe(true)

    document.body.innerHTML = '<main><h2>Application submitted!</h2></main>'
    expect(genericPageKind(document, 'https://jobs.lever.co/acme/1/apply')).toBe('submitted')

    document.body.innerHTML = '<main><h2>Thanks</h2></main>'
    expect(genericPageKind(document, 'https://jobs.lever.co/acme/1/thanks')).toBe('submitted')
  })

  it('tells Next from Submit on multi-step forms', () => {
    document.body.innerHTML = '<form><input name="a"><input name="b"><button type="button">Continue</button></form>'
    const next = formButton(document)!
    expect(next.textContent).toBe('Continue')
    expect(genericSite.submits(next, document)).toBe(false)
  })
})

describe('safety on other boards', () => {
  it('never submits the form when pressing a Yes/No <button> that has no type', async () => {
    document.body.innerHTML = `<form>
      <div class="field"><label>Full name *</label><input name="n" required></div>
      <div class="field"><label>Email *</label><input name="e" type="email" required></div>
      <div class="field"><label>Are you willing to relocate?</label><div><button>Yes</button><button>No</button></div></div>
      <button>Submit application</button></form>`
    let submitted = 0
    document.querySelector('form')!.addEventListener('submit', (e) => {
      submitted++
      e.preventDefault()
    })
    await fillStep(
      answering({ 'Are you willing to relocate?': { status: 'FILLED', text: 'Yes' } }),
      document,
      genericSite,
    )
    expect(submitted).toBe(0)
  })

  it('counts only a real Submit inside the application form, never Next or a search button', () => {
    document.body.innerHTML = `<header><form role="search"><input name="q"><button type="submit">Search</button></form></header>
      <form><input name="a"><input name="b"><input name="c"><button type="submit">Next</button><button>Submit application</button></form>`
    const [search, next, submit] = [...document.querySelectorAll('button')]
    expect(genericSite.submits(search!, document)).toBe(false)
    expect(genericSite.submits(next!, document)).toBe(false)
    expect(genericSite.submits(submit!, document)).toBe(true)
  })

  it('ignores Yes/No buttons in cookie banners and pop-ups, and search forms', async () => {
    document.body.innerHTML = `<div class="cookie-banner"><p>Allow cookies?</p><div><button>Yes</button><button>No</button></div></div>
      <form role="search"><input name="q"><input name="where"><input name="type"></form>
      <form><div class="field"><label>Full name</label><input name="n"></div><div class="field"><label>Email</label><input name="e"></div>
      <div class="field"><label>City</label><input name="c"></div></form>`
    expect((await scanGeneric()).map((s) => s.field.label)).toEqual(['Full name', 'Email', 'City'])
  })

  it('takes a confirmation only from a heading or notice, never a footer or a thank-you address alone', () => {
    document.body.innerHTML =
      '<main><h1>Our culture</h1></main><footer><p>Thank you for applying to great jobs!</p></footer>'
    expect(genericPageKind(document, 'https://acme.example/careers')).toBe('other')
    document.body.innerHTML = '<main><h1>Open roles</h1></main>'
    expect(genericPageKind(document, 'https://acme.example/success')).toBe('other')
  })

  it('names a dropdown the phone country code only when it shares its box with the phone alone', async () => {
    document.body.innerHTML = `<form><fieldset><legend>Contact</legend>
      <label for="loc">Location</label><select id="loc" name="loc"><option>Bengaluru</option><option>Pune</option></select>
      <label for="ph">Phone</label><input id="ph" type="tel" name="ph"></fieldset>
      <div class="field"><label>Name</label><input name="n"></div></form>`
    const labels = (await scanGeneric()).map((s) => s.field.label)
    expect(labels).toContain('Location')
    expect(labels).not.toContain('Country Phone Code')
  })

  it('recognises currency dropdowns that spell the currency out', async () => {
    document.body.innerHTML = `<form><div class="form-group"><label>Expected CTC</label>
      <select name="ctc_cur">${['INR - Indian Rupee', 'USD - US Dollar', 'EUR - Euro', 'GBP - Pound', 'SGD - Dollar', 'AED - Dirham'].map((o) => `<option>${o}</option>`).join('')}</select>
      <input name="ctc_amount"></div><div class="field"><label>Name</label><input name="n"></div><div class="field"><label>City</label><input name="c"></div></form>`
    const fields = (await scanGeneric()).map((s) => s.field.label)
    expect(fields.slice(0, 2)).toEqual(['Currency', 'Expected CTC'])
  })

  it('never keeps demographic answers typed on one-page forms', async () => {
    document.body.innerHTML = `<form><div class="field"><label>Are you Hispanic/Latino?</label><input name="h" required></div>
      <div class="field"><label>Category / Caste</label><input name="c" required></div>
      <div class="field"><label>Why this role?</label><textarea name="w" required></textarea></div></form>`
    const report = await fillStep(answering({}), document, genericSite)
    for (const el of document.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>('input, textarea'))
      el.value = 'typed'
    expect(typedAnswers(report).map((a) => a.question)).toEqual(['Why this role?'])
  })
})
