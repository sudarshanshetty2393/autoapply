// A small stand-in for Workday's application pages, built from the same data-automation-id markup, with
// Workday's behaviour for its own dropdowns (the list renders at the end of the page when opened) and its
// searchable prompts (options appear after typing and Enter; choosing adds a "selected item").
// It follows Workday's structure as published by its pages; real-site trials check it against the real thing.

export interface FakeOptions {
  step?: string
  next?: string
}

let uid = 0
const id = (p: string) => `${p}-${++uid}`

export function page(fields: string, opts: FakeOptions = {}): void {
  document.body.innerHTML = `
    <div data-automation-id="applyFlowPage">
      <div data-automation-id="progressBar">
        <div data-automation-id="progressBarActiveStep"><label>current step 2 of 6 ${opts.step ?? 'My Information'}</label></div>
      </div>
      <h2>${opts.step ?? 'My Information'}</h2>
      <form>${fields}</form>
      <button data-automation-id="pageFooterNextButton" type="button">${opts.next ?? 'Save and Continue'}</button>
    </div>`
  wire()
}

export function text(automationId: string, label: string, required = true, value = ''): string {
  const i = id('t')
  return `<div data-automation-id="formField-${automationId}">
    <label for="${i}">${label}${required ? '<abbr title="required">*</abbr>' : ''}</label>
    <input id="${i}" type="text" data-automation-id="${automationId}" value="${value}">
  </div>`
}

export function textarea(automationId: string, label: string, required = true): string {
  const i = id('ta')
  return `<div data-automation-id="formField-${automationId}">
    <label for="${i}">${label}${required ? '<abbr title="required">*</abbr>' : ''}</label>
    <textarea id="${i}" data-automation-id="${automationId}"></textarea>
  </div>`
}

/** dropdown is Workday's single-choice button; its options only exist while it is open. */
export function dropdown(automationId: string, label: string, options: string[], required = true): string {
  const i = id('dd')
  return `<div data-automation-id="formField-${automationId}">
    <label id="${i}-l">${label}${required ? '<abbr title="required">*</abbr>' : ''}</label>
    <button type="button" aria-haspopup="listbox" data-automation-id="${automationId}" data-options="${encodeURIComponent(JSON.stringify(options))}">Select One</button>
  </div>`
}

/** prompt is Workday's searchable multi-select; type and press Enter to see options. */
export function prompt(automationId: string, label: string, options: string[], required = true): string {
  return `<div data-automation-id="formField-${automationId}">
    <label>${label}${required ? '<abbr title="required">*</abbr>' : ''}</label>
    <div data-automation-id="multiselectInputContainer" data-options="${encodeURIComponent(JSON.stringify(options))}">
      <ul data-automation-id="selectedItemList"></ul>
      <input data-uxi-widget-type="selectinput" type="text">
    </div>
  </div>`
}

export function radios(automationId: string, label: string, options: string[], required = true): string {
  const name = id('r')
  return `<div data-automation-id="formField-${automationId}">
    <fieldset><legend>${label}${required ? '<abbr title="required">*</abbr>' : ''}</legend>
    ${options.map((o, n) => `<div><input type="radio" id="${name}-${n}" name="${name}" value="${n}"><label for="${name}-${n}">${o}</label></div>`).join('')}
    </fieldset>
  </div>`
}

export function checkbox(automationId: string, label: string, required = true): string {
  const i = id('cb')
  return `<div data-automation-id="formField-${automationId}">
    <label for="${i}">${label}${required ? '<abbr title="required">*</abbr>' : ''}</label>
    <input type="checkbox" id="${i}">
  </div>`
}

export function date(
  automationId: string,
  label: string,
  parts: ('month' | 'day' | 'year')[],
  required = true,
): string {
  const box = (p: string) =>
    `<input type="text" data-automation-id="dateSection${p[0]!.toUpperCase()}${p.slice(1)}-input" aria-label="${p}">`
  return `<div data-automation-id="formField-${automationId}">
    <label>${label}${required ? '<abbr title="required">*</abbr>' : ''}</label>
    <div data-automation-id="dateInputWrapper">${parts.map(box).join('')}</div>
  </div>`
}

export function file(): string {
  return `<div data-automation-id="formField-resume"><label>Upload a file</label>
    <div data-automation-id="file-upload-drop-zone"><input type="file" data-automation-id="file-upload-input-ref"></div>
  </div>`
}

/** group wraps fields in a labelled group like Workday's "Work Experience 1" panels. */
export function group(title: string, inner: string): string {
  const i = id('g')
  return `<div role="group" aria-labelledby="${i}"><h4 id="${i}">${title}</h4>${inner}</div>`
}

function wire(): void {
  for (const button of document.querySelectorAll<HTMLButtonElement>('button[aria-haspopup="listbox"]')) {
    button.addEventListener('click', () => {
      const open = document.querySelector('[data-fake-list]')
      if (open) {
        open.remove()
        return
      }
      const options = JSON.parse(decodeURIComponent(button.dataset.options ?? '[]')) as string[]
      const list = document.createElement('ul')
      list.setAttribute('role', 'listbox')
      list.setAttribute('data-fake-list', '')
      for (const o of ['Select One', ...options]) {
        const li = document.createElement('li')
        li.setAttribute('role', 'option')
        li.innerHTML = `<div>${o}</div>`
        li.addEventListener('click', () => {
          button.textContent = o
          list.remove()
        })
        list.append(li)
      }
      button.addEventListener('keydown', (e) => e.key === 'Escape' && list.remove(), { once: true })
      document.body.append(list)
    })
  }

  for (const box of document.querySelectorAll<HTMLElement>('[data-automation-id="multiselectInputContainer"]')) {
    const input = box.querySelector('input')!
    const selected = box.querySelector('[data-automation-id="selectedItemList"]')!
    input.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') document.querySelector('[data-fake-prompt]')?.remove()
      if (e.key !== 'Enter') return
      document.querySelector('[data-fake-prompt]')?.remove()
      const all = JSON.parse(decodeURIComponent(box.dataset.options ?? '[]')) as string[]
      const q = input.value.toLowerCase()
      const hits = all.filter((o) => o.toLowerCase().includes(q))
      const list = document.createElement('div')
      list.setAttribute('data-automation-id', 'activeListContainer')
      list.setAttribute('data-fake-prompt', '')
      for (const o of hits.length ? hits : []) {
        const opt = document.createElement('div')
        opt.setAttribute('data-automation-id', 'promptOption')
        opt.setAttribute('data-automation-label', o)
        opt.innerHTML = `<div data-automation-id="promptLeafNode">${o}</div>`
        opt.addEventListener('click', () => {
          const item = document.createElement('li')
          item.setAttribute('data-automation-id', 'selectedItem')
          item.textContent = o
          selected.append(item)
          input.value = ''
          list.remove()
        })
        list.append(opt)
      }
      document.body.append(list)
    })
  }
}

/** DataTransfer is missing in jsdom: a minimal one that carries files to an input. */
export function installDataTransfer(): void {
  class FakeDataTransfer {
    private list: File[] = []
    items = { add: (f: File) => this.list.push(f) }
    get files(): FileList {
      const files = this.list
      return Object.assign([...files], { item: (n: number) => files[n] ?? null }) as unknown as FileList
    }
  }
  ;(globalThis as unknown as { DataTransfer: unknown }).DataTransfer = FakeDataTransfer
  Object.defineProperty(HTMLInputElement.prototype, 'files', { configurable: true, writable: true, value: null })
}
