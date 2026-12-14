// Calls to the JobStride extension API, made from the background worker with the extension key.

import type {
  ErrorCode,
  LookupResponse,
  ManualItem,
  Reply,
  ResolveResponse,
  ResumeFile,
  ScannedField,
  TypedAnswer,
} from './types'
import type { Settings } from './settings'

const API = '/api/v1/extension'

export class Api {
  constructor(
    private readonly settings: Settings,
    // called through a wrapper: the browser's fetch throws "Illegal invocation" when called as a method of this class
    private readonly fetchFn: typeof fetch = (input, init) => fetch(input, init),
  ) {}

  /** queue lists the open manual items; the options page uses it to test the connection. */
  queue(): Promise<Reply<{ items: ManualItem[]; pendingCount: number }>> {
    return this.json(`${API}/queue`)
  }

  lookup(url: string): Promise<Reply<LookupResponse>> {
    return this.json(`${API}/lookup?url=${encodeURIComponent(url)}`)
  }

  resolve(itemId: string, step: string, fields: ScannedField[]): Promise<Reply<ResolveResponse>> {
    return this.json(`${API}/queue/${encodeURIComponent(itemId)}/resolve`, { method: 'POST', body: { step, fields } })
  }

  complete(itemId: string, answers: TypedAnswer[]): Promise<Reply<ManualItem>> {
    return this.json(`${API}/queue/${encodeURIComponent(itemId)}/complete`, { method: 'POST', body: { answers } })
  }

  async resume(itemId: string): Promise<Reply<ResumeFile>> {
    const res = await this.send(`${API}/queue/${encodeURIComponent(itemId)}/resume`)
    if (!res.ok) return res
    const blob = await res.data.blob()
    return {
      ok: true,
      data: {
        name: fileName(res.data.headers.get('Content-Disposition')) || 'resume.pdf',
        type: blob.type || 'application/pdf',
        base64: toBase64(new Uint8Array(await blob.arrayBuffer())),
      },
    }
  }

  private async json<T>(path: string, init: { method?: string; body?: unknown } = {}): Promise<Reply<T>> {
    const res = await this.send(path, init)
    if (!res.ok) return res
    return { ok: true, data: (await res.data.json()) as T }
  }

  private async send(path: string, init: { method?: string; body?: unknown } = {}): Promise<Reply<Response>> {
    if (!this.settings.key) return fail('NO_KEY', 'Add your extension key in the JobStride extension options.')

    let res: Response
    try {
      res = await this.fetchFn(this.settings.server + path, {
        method: init.method ?? 'GET',
        headers: {
          Authorization: `Bearer ${this.settings.key}`,
          ...(init.body === undefined ? {} : { 'Content-Type': 'application/json' }),
        },
        body: init.body === undefined ? undefined : JSON.stringify(init.body),
        credentials: 'omit',
      })
    } catch {
      return fail('OFFLINE', `Can't reach JobStride at ${this.settings.server}. Check your connection.`)
    }

    if (res.ok) return { ok: true, data: res }
    return fail(codeFor(res.status), await messageOf(res))
  }
}

function codeFor(status: number): ErrorCode {
  if (status === 401 || status === 403) return 'BAD_KEY'
  if (status === 404) return 'NOT_FOUND'
  if (status === 409) return 'CLOSED'
  return 'SERVER'
}

async function messageOf(res: Response): Promise<string> {
  if (res.status === 401 || res.status === 403) {
    return 'Your extension key was not accepted. Create a new one in JobStride Settings → Extension.'
  }
  try {
    const body = (await res.json()) as { message?: unknown }
    if (typeof body.message === 'string' && body.message) return body.message
  } catch {
    // not JSON
  }
  return `JobStride answered ${res.status}. Try again in a moment.`
}

function fail(code: ErrorCode, message: string): { ok: false; code: ErrorCode; message: string } {
  return { ok: false, code, message }
}

export function fileName(disposition: string | null): string {
  if (!disposition) return ''
  const star = /filename\*=UTF-8''([^;]+)/i.exec(disposition)
  if (star?.[1]) {
    try {
      return decodeURIComponent(star[1])
    } catch {
      // fall back to the plain name
    }
  }
  const plain = /filename="?([^";]+)"?/i.exec(disposition)
  return plain?.[1]?.trim() ?? ''
}

export function toBase64(bytes: Uint8Array): string {
  let binary = ''
  const chunk = 0x8000
  for (let i = 0; i < bytes.length; i += chunk) {
    binary += String.fromCharCode(...bytes.subarray(i, i + chunk))
  }
  return btoa(binary)
}

export function fromBase64(base64: string): Uint8Array<ArrayBuffer> {
  const binary = atob(base64)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i)
  return bytes
}
