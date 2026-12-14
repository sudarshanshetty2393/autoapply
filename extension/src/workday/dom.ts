// Small DOM helpers that fill a page the way a person does: focus, type, choose, leave the field.

export const sleep = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms))

/** waitFor polls until find() returns something, or gives up after timeoutMs. */
export async function waitFor<T>(find: () => T | null | undefined, timeoutMs = 3000, everyMs = 50): Promise<T | null> {
  const end = Date.now() + timeoutMs
  for (;;) {
    const found = find()
    if (found) return found
    if (Date.now() >= end) return null
    await sleep(everyMs)
  }
}

export function isVisible(el: Element | null): el is HTMLElement {
  if (!el || !el.isConnected) return false
  for (let e: Element | null = el; e; e = e.parentElement) {
    if (e instanceof HTMLElement && e.hidden) return false
    if (e.getAttribute('aria-hidden') === 'true' && e !== el.ownerDocument.body) return false
    const style = getComputedStyle(e)
    if (style.display === 'none' || style.visibility === 'hidden') return false
  }
  return true
}

/** visibleText is an element's text with whitespace collapsed. */
export function visibleText(el: Element | null | undefined): string {
  return (el?.textContent ?? '').replace(/\s+/g, ' ').trim()
}

/** setValue types into an input the way frameworks such as React notice: the native setter, then input/change. */
export function setValue(el: HTMLInputElement | HTMLTextAreaElement, value: string): void {
  el.focus()
  el.dispatchEvent(new FocusEvent('focusin', { bubbles: true }))
  const proto = el instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype
  const setter = Object.getOwnPropertyDescriptor(proto, 'value')?.set
  if (setter) setter.call(el, value)
  else el.value = value
  el.dispatchEvent(new InputEvent('input', { bubbles: true, data: value, inputType: 'insertText' }))
  el.dispatchEvent(new Event('change', { bubbles: true }))
}

/** leave blurs a field so the page validates it. */
export function leave(el: HTMLElement): void {
  el.dispatchEvent(new FocusEvent('focusout', { bubbles: true }))
  el.blur()
}

/** press sends a key press (keydown, keypress, keyup) to an element. */
export function press(el: HTMLElement, key: string): void {
  const code = key === 'Enter' ? 13 : key === 'Escape' ? 27 : key === 'ArrowDown' ? 40 : 0
  for (const type of ['keydown', 'keypress', 'keyup']) {
    el.dispatchEvent(
      new KeyboardEvent(type, { key, code: key, keyCode: code, which: code, bubbles: true, cancelable: true }),
    )
  }
}

/** click sends the pointer and mouse events of a real click. */
export function click(el: HTMLElement): void {
  el.scrollIntoView?.({ block: 'center' })
  const opts = { bubbles: true, cancelable: true, composed: true, button: 0 }
  const Pointer = typeof PointerEvent === 'function' ? PointerEvent : MouseEvent
  el.dispatchEvent(new Pointer('pointerdown', opts))
  el.dispatchEvent(new MouseEvent('mousedown', opts))
  el.dispatchEvent(new Pointer('pointerup', opts))
  el.dispatchEvent(new MouseEvent('mouseup', opts))
  el.click()
}

/** byRef finds the field container the scanner tagged with ref. */
export function byRef(doc: Document, ref: string): HTMLElement | null {
  for (const el of doc.querySelectorAll<HTMLElement>('[data-jobstride-ref]')) {
    if (el.getAttribute('data-jobstride-ref') === ref) return el
  }
  return null
}

/** labelFor finds the label element of an input by its id. */
export function labelFor(input: HTMLInputElement): HTMLLabelElement | null {
  if (!input.id) return null
  for (const l of input.ownerDocument.querySelectorAll('label')) if (l.htmlFor === input.id) return l
  return null
}
