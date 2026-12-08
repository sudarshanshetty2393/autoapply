import { describe, expect, it } from 'vitest'

import { Api, fileName, fromBase64, toBase64 } from '../src/api'
import { looksLikeKey, normalizeServer } from '../src/settings'

const key = 'aaext_abcdefghijklmnopqrstuvwxyz012345'

function fakeFetch(respond: (url: string, init: RequestInit) => Response) {
  const calls: { url: string; init: RequestInit }[] = []
  const fn = (async (url: string, init: RequestInit) => {
    calls.push({ url, init })
    return respond(url, init)
  }) as unknown as typeof fetch
  return { fn, calls }
}

describe('Api', () => {
  it('sends the key, never cookies, and posts JSON', async () => {
    const f = fakeFetch(() => Response.json({ fields: [], resumeName: 'r.pdf', resumeUrl: '/x' }))
    const api = new Api({ server: 'https://vx.example', key }, f.fn)

    const reply = await api.resolve('item/1', 'My Information', [])
    expect(reply).toEqual({ ok: true, data: { fields: [], resumeName: 'r.pdf', resumeUrl: '/x' } })
    expect(f.calls[0]!.url).toBe('https://vx.example/api/v1/extension/queue/item%2F1/resolve')
    expect(f.calls[0]!.init).toMatchObject({ method: 'POST', credentials: 'omit' })
    expect((f.calls[0]!.init.headers as Record<string, string>).Authorization).toBe(`Bearer ${key}`)
    expect(JSON.parse(f.calls[0]!.init.body as string)).toEqual({ step: 'My Information', fields: [] })
  })

  it('turns failures into clear messages', async () => {
    const status = (code: number, body: unknown = {}) =>
      new Api({ server: 'https://vx.example', key }, fakeFetch(() => Response.json(body, { status: code })).fn)

    expect(await status(401).lookup('https://a')).toMatchObject({ ok: false, code: 'BAD_KEY' })
    expect(await status(409, { message: 'this item is already closed' }).complete('1', [])).toEqual({
      ok: false,
      code: 'CLOSED',
      message: 'this item is already closed',
    })
    expect(await status(500).lookup('https://a')).toMatchObject({
      ok: false,
      code: 'SERVER',
      message: 'VighnaX answered 500. Try again in a moment.',
    })

    const offline = new Api({ server: 'https://vx.example', key }, (async () => {
      throw new TypeError('Failed to fetch')
    }) as unknown as typeof fetch)
    expect(await offline.lookup('https://a')).toMatchObject({ ok: false, code: 'OFFLINE' })

    expect(await new Api({ server: 'https://vx.example', key: '' }).lookup('https://a')).toMatchObject({
      ok: false,
      code: 'NO_KEY',
    })
  })

  it('downloads the resume with its name', async () => {
    const f = fakeFetch(
      () =>
        new Response('%PDF-1.4', {
          headers: {
            'Content-Type': 'application/pdf',
            'Content-Disposition': "attachment; filename*=UTF-8''Asha%20Rao.pdf",
          },
        }),
    )
    const reply = await new Api({ server: 'https://vx.example', key }, f.fn).resume('1')
    expect(reply.ok && reply.data.name).toBe('Asha Rao.pdf')
    expect(reply.ok && new TextDecoder().decode(fromBase64(reply.data.base64))).toBe('%PDF-1.4')
  })
})

describe('the default fetch', () => {
  it('is called as a plain function, never as a method of the client', async () => {
    const real = globalThis.fetch
    let receiver: unknown = 'unset'
    globalThis.fetch = function (this: unknown) {
      receiver = this
      return Promise.resolve(Response.json({ item: null, sameSite: [] }))
    } as typeof fetch
    try {
      const reply = await new Api({ server: 'https://vx.example', key }).lookup('https://a')
      expect(reply.ok).toBe(true)
      expect(receiver).not.toBeInstanceOf(Api)
    } finally {
      globalThis.fetch = real
    }
  })
})

describe('helpers', () => {
  it('reads file names from Content-Disposition', () => {
    expect(fileName('attachment; filename="Resume v2.pdf"')).toBe('Resume v2.pdf')
    expect(fileName(null)).toBe('')
  })

  it('round-trips base64', () => {
    const bytes = new Uint8Array([0, 1, 2, 250, 255])
    expect([...fromBase64(toBase64(bytes))]).toEqual([...bytes])
  })

  it('accepts only https servers (or localhost) and real keys', () => {
    expect(normalizeServer('https://vighnax.duckdns.org/settings')).toBe('https://vighnax.duckdns.org')
    expect(normalizeServer('http://localhost:8090')).toBe('http://localhost:8090')
    expect(normalizeServer('http://evil.example')).toBe('')
    expect(normalizeServer('not a url')).toBe('')
    expect(looksLikeKey(key)).toBe(true)
    expect(looksLikeKey('sk-something')).toBe(false)
  })
})
