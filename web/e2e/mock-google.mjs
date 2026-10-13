// A stand-in for Google sign-in, for the end-to-end tests only. It speaks the same OpenID Connect flow as
// Google (discovery, consent page, code exchange, signed ID token, keys), so the backend runs its real login
// path; the backend accepts it only with ENV=local and GOOGLE_ISSUERURL pointing here.
//
//   node e2e/mock-google.mjs            # listens on http://localhost:9100 (MOCK_GOOGLE_PORT to change)
//
// The consent page asks which email to sign in as; tests skip it by adding &email=<address> to its URL.
import { createSign, generateKeyPairSync, randomBytes } from 'node:crypto'
import { createServer } from 'node:http'

const port = Number(process.env.MOCK_GOOGLE_PORT || 9100)
const issuer = `http://localhost:${port}`
const { privateKey, publicKey } = generateKeyPairSync('rsa', { modulusLength: 2048 })
const jwk = { ...publicKey.export({ format: 'jwk' }), kid: 'e2e', alg: 'RS256', use: 'sig' }
const codes = new Map() // one-time code → { email, nonce, clientId }

const b64url = (v) => Buffer.from(typeof v === 'string' ? v : JSON.stringify(v)).toString('base64url')

function idToken(claims) {
  const unsigned = `${b64url({ alg: 'RS256', kid: 'e2e', typ: 'JWT' })}.${b64url(claims)}`
  const signature = createSign('RSA-SHA256').update(unsigned).sign(privateKey).toString('base64url')
  return `${unsigned}.${signature}`
}

const json = (res, status, body) => {
  res.writeHead(status, { 'Content-Type': 'application/json' })
  res.end(JSON.stringify(body))
}

const escape = (s) => String(s).replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`)

function consent(res, params) {
  const hidden = [...params].map(([k, v]) => `<input type="hidden" name="${escape(k)}" value="${escape(v)}">`)
  res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' })
  res.end(`<!doctype html><meta charset="utf-8"><title>Sign in (test Google)</title>
<form method="get" style="font:16px system-ui;max-width:360px;margin:15vh auto;display:grid;gap:12px">
  <h1 style="font-size:20px">Choose an account</h1>
  <label>Email <input name="email" type="email" required autofocus style="width:100%"></label>
  ${hidden.join('')}
  <button>Continue</button>
</form>`)
}

async function readForm(req) {
  let body = ''
  for await (const chunk of req) body += chunk
  return new URLSearchParams(body)
}

createServer(async (req, res) => {
  const url = new URL(req.url, issuer)

  if (url.pathname === '/.well-known/openid-configuration') {
    return json(res, 200, {
      issuer,
      authorization_endpoint: `${issuer}/o/oauth2/auth`,
      token_endpoint: `${issuer}/token`,
      jwks_uri: `${issuer}/jwks`,
      response_types_supported: ['code'],
      subject_types_supported: ['public'],
      id_token_signing_alg_values_supported: ['RS256'],
    })
  }

  if (url.pathname === '/jwks') return json(res, 200, { keys: [jwk] })

  if (url.pathname === '/o/oauth2/auth') {
    const p = url.searchParams
    const email = p.get('email')
    if (!email) return consent(res, p)

    const code = randomBytes(16).toString('hex')
    codes.set(code, { email: email.trim(), nonce: p.get('nonce'), clientId: p.get('client_id') })
    const back = new URL(p.get('redirect_uri'))
    back.searchParams.set('code', code)
    back.searchParams.set('state', p.get('state') ?? '')
    res.writeHead(302, { Location: back.toString() })
    return res.end()
  }

  if (url.pathname === '/token' && req.method === 'POST') {
    const form = await readForm(req)
    const grant = codes.get(form.get('code'))
    codes.delete(form.get('code'))
    if (!grant) return json(res, 400, { error: 'invalid_grant' })

    const now = Math.floor(Date.now() / 1000)
    const email = grant.email.toLowerCase()
    return json(res, 200, {
      access_token: randomBytes(16).toString('hex'),
      token_type: 'Bearer',
      expires_in: 3600,
      id_token: idToken({
        iss: issuer,
        aud: grant.clientId,
        sub: `e2e-${email}`,
        email: grant.email,
        email_verified: true,
        name: email.split('@')[0],
        nonce: grant.nonce,
        iat: now,
        exp: now + 3600,
      }),
    })
  }

  json(res, 404, { error: 'not_found' })
}).listen(port, () => console.log(`stand-in Google on ${issuer}`))
