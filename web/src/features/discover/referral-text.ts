/** The most a free LinkedIn account may write in a connection note. */
export const NOTE_LIMIT = 200

export const messageFor = (firstName: string, message: string) => `Hi ${firstName},\n\n${message}`

/** The note with a greeting, or without when it wouldn't fit any more. */
export function noteFor(firstName: string, note: string): string {
  const greeted = `Hi ${firstName}, ${note}`
  return greeted.length <= NOTE_LIMIT ? greeted : note
}

/**
 * Copies before a link opens its page. The old way first: it is done when it returns, while the clipboard API may still
 * be waiting when the new tab takes the focus, and then fails. `near`: the box goes beside it, as an open dialog takes the
 * focus back from anything outside.
 */
export async function copyNow(text: string, near: HTMLElement): Promise<boolean> {
  const before = document.activeElement
  const box = document.createElement('textarea')
  box.value = text
  box.setAttribute('readonly', '')
  box.style.cssText = 'position:fixed;top:0;opacity:0'
  ;(near.parentElement ?? document.body).append(box)
  box.focus({ preventScroll: true })
  box.select()
  let done = false
  try {
    done = document.execCommand('copy')
  } catch {
    // not supported: the clipboard API below
  }
  box.remove()
  if (before instanceof HTMLElement) before.focus({ preventScroll: true })
  if (done) return true
  try {
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    return false
  }
}
