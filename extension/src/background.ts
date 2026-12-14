// The background worker: the only part that holds the extension key and talks to JobStride. Content scripts on
// Workday pages ask it through messages; it also remembers each tab's application across Workday's page changes.

import { Api } from './api'
import { loadSettings } from './settings'
import type { Reply, Request, Status, TabState } from './types'

const tabKey = (tabId: number) => `tab:${tabId}`

chrome.runtime.onMessage.addListener((message: Request, sender, sendResponse) => {
  if (sender.id !== chrome.runtime.id || sender.tab?.id === undefined) return false

  handle(message, sender.tab.id)
    .then(sendResponse)
    .catch((err: unknown) => sendResponse({ ok: false, code: 'SERVER', message: String(err) } satisfies Reply<never>))

  return true // the answer comes asynchronously
})

chrome.tabs.onRemoved.addListener((tabId) => {
  void chrome.storage.session.remove(tabKey(tabId))
})

// The JobStride icon adds the panel to the page in this tab (Chrome lets it in for this tab only, because the user
// clicked); on pages it can't run in (chrome:// and the like) it opens the settings instead.
chrome.action.onClicked.addListener(async (tab) => {
  if (tab.id === undefined || !/^https?:/.test(tab.url ?? '')) {
    await chrome.runtime.openOptionsPage()
    return
  }
  try {
    await chrome.scripting.executeScript({ target: { tabId: tab.id }, files: ['content.js'] })
  } catch {
    await chrome.runtime.openOptionsPage()
  }
})

chrome.runtime.onInstalled.addListener(async ({ reason }) => {
  if (reason !== 'install') return
  const settings = await loadSettings()
  if (!settings.key) await chrome.runtime.openOptionsPage()
})

async function handle(message: Request, tabId: number): Promise<Reply<unknown>> {
  switch (message.type) {
    case 'status': {
      const s = await loadSettings()
      return { ok: true, data: { server: s.server, hasKey: s.key !== '' } satisfies Status }
    }
    case 'lookup':
      return (await api()).lookup(message.url)
    case 'resolve':
      return (await api()).resolve(message.itemId, message.step, message.fields)
    case 'resume':
      return (await api()).resume(message.itemId)
    case 'complete':
      return (await api()).complete(message.itemId, message.answers)
    case 'openOptions':
      await chrome.runtime.openOptionsPage()
      return { ok: true, data: null }
    case 'getTabState': {
      const stored = await chrome.storage.session.get(tabKey(tabId))
      return { ok: true, data: (stored[tabKey(tabId)] as TabState | undefined) ?? null }
    }
    case 'setTabState':
      if (message.state) await chrome.storage.session.set({ [tabKey(tabId)]: message.state })
      else await chrome.storage.session.remove(tabKey(tabId))
      return { ok: true, data: null }
  }
}

async function api(): Promise<Api> {
  return new Api(await loadSettings())
}
