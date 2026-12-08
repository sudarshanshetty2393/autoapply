// The content script's side of talking to the background worker.

import type { LookupResponse, ManualItem, Reply, Request, ResolveResponse, ResumeFile, Status, TabState } from './types'

export type Answer<R extends Request> = R extends { type: 'status' }
  ? Status
  : R extends { type: 'lookup' }
    ? LookupResponse
    : R extends { type: 'resolve' }
      ? ResolveResponse
      : R extends { type: 'resume' }
        ? ResumeFile
        : R extends { type: 'complete' }
          ? ManualItem
          : R extends { type: 'getTabState' }
            ? TabState | null
            : null

export async function ask<R extends Request>(request: R): Promise<Reply<Answer<R>>> {
  try {
    const reply = (await chrome.runtime.sendMessage(request)) as Reply<Answer<R>> | undefined
    return reply ?? { ok: false, code: 'SERVER', message: 'The extension did not answer. Reload the page.' }
  } catch {
    return { ok: false, code: 'SERVER', message: 'The extension was updated. Reload this page to continue.' }
  }
}
