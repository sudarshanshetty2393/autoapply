// The options page: where JobStride is and the extension key. Saving also tests the connection.

import { Api } from './api'
import { DEFAULT_SERVER, loadSettings, looksLikeKey, normalizeServer, saveSettings } from './settings'

const form = document.getElementById('settings') as HTMLFormElement
const serverInput = document.getElementById('server') as HTMLInputElement
const keyInput = document.getElementById('key') as HTMLInputElement
const result = document.getElementById('result') as HTMLParagraphElement
const show = document.getElementById('show') as HTMLButtonElement

function say(text: string, ok: boolean): void {
  result.textContent = text
  result.className = ok ? 'ok' : 'err'
  result.hidden = false
}

show.addEventListener('click', () => {
  const hidden = keyInput.type === 'password'
  keyInput.type = hidden ? 'text' : 'password'
  show.textContent = hidden ? 'Hide key' : 'Show key'
})

form.addEventListener('submit', async (e) => {
  e.preventDefault()

  const server = normalizeServer(serverInput.value)
  if (!server) return say('Enter the full https:// address of JobStride.', false)
  const key = keyInput.value.trim()
  if (!looksLikeKey(key)) return say('That does not look like an extension key. It starts with aaext_.', false)

  // a JobStride address other than the built-in ones needs the browser's permission to be reached
  if (server !== DEFAULT_SERVER && !server.startsWith('http://localhost')) {
    const granted = await chrome.permissions.request({ origins: [`${server}/*`] })
    if (!granted) return say(`The extension needs permission to reach ${server}.`, false)
  }

  await saveSettings({ server, key })
  serverInput.value = server

  const reply = await new Api({ server, key }).queue()
  if (!reply.ok) return say(reply.message, false)
  const n = reply.data.pendingCount
  say(`Connected. ${n} ${n === 1 ? 'job is' : 'jobs are'} waiting in your manual list.`, true)
})

void loadSettings().then((s) => {
  serverInput.value = s.server
  keyInput.value = s.key
})
