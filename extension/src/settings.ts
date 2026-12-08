// Where the extension finds VighnaX and the key it signs in with, kept in chrome.storage.local. Web pages can't
// read it; only the background worker and the options page use it, and the content script never asks for it.

export const DEFAULT_SERVER = 'https://vighnax.duckdns.org'

export interface Settings {
  server: string
  key: string
}

export async function loadSettings(): Promise<Settings> {
  const stored = await chrome.storage.local.get(['server', 'key'])
  return {
    server: normalizeServer(typeof stored.server === 'string' ? stored.server : '') || DEFAULT_SERVER,
    key: typeof stored.key === 'string' ? stored.key.trim() : '',
  }
}

export async function saveSettings(s: Settings): Promise<void> {
  await chrome.storage.local.set({ server: normalizeServer(s.server) || DEFAULT_SERVER, key: s.key.trim() })
}

/** normalizeServer keeps the origin of an address ("https://host:port"), or "" when it isn't one. */
export function normalizeServer(raw: string): string {
  try {
    const u = new URL(raw.trim())
    if (u.protocol !== 'https:' && !(u.protocol === 'http:' && u.hostname === 'localhost')) return ''
    return u.origin
  } catch {
    return ''
  }
}

export function looksLikeKey(key: string): boolean {
  return /^aaext_[A-Za-z0-9_-]{20,}$/.test(key.trim())
}
