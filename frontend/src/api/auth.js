import { fromBase64Url, toBase64Url } from '../utils/base64url'

async function request(path, body) {
  const response = await fetch(`/api/auth/${path}`, {
    method: body === undefined ? 'GET' : 'POST',
    cache: 'no-store',
    headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body)
  })
  const data = await response.json().catch(() => ({}))
  if (!response.ok) throw new Error(data.error || `HTTP ${response.status}`)
  return data
}

function friendlyError(error) {
  if (error.name === 'NotAllowedError') return new Error('Підтвердження скасовано')
  if (error.name === 'InvalidStateError') return new Error('Цей пристрій уже додано, просто увійди')
  return error
}

const withId = (item) => ({ ...item, id: fromBase64Url(item.id) })

export async function isAuthenticated() {
  return (await request('status')).authenticated
}

export async function register(code) {
  const { publicKey } = await request('register/begin', { code })

  let credential
  try {
    credential = await navigator.credentials.create({
      publicKey: {
        ...publicKey,
        challenge: fromBase64Url(publicKey.challenge),
        user: withId(publicKey.user),
        excludeCredentials: (publicKey.excludeCredentials ?? []).map(withId)
      }
    })
  } catch (error) {
    throw friendlyError(error)
  }

  await request('register/finish', {
    id: credential.id,
    rawId: toBase64Url(credential.rawId),
    type: credential.type,
    response: {
      clientDataJSON: toBase64Url(credential.response.clientDataJSON),
      attestationObject: toBase64Url(credential.response.attestationObject),
      transports: credential.response.getTransports?.() ?? []
    }
  })
}

export async function login() {
  const { publicKey } = await request('login/begin', {})

  let credential
  try {
    credential = await navigator.credentials.get({
      publicKey: {
        ...publicKey,
        challenge: fromBase64Url(publicKey.challenge),
        allowCredentials: (publicKey.allowCredentials ?? []).map(withId)
      }
    })
  } catch (error) {
    throw friendlyError(error)
  }

  const { response } = credential
  await request('login/finish', {
    id: credential.id,
    rawId: toBase64Url(credential.rawId),
    type: credential.type,
    response: {
      clientDataJSON: toBase64Url(response.clientDataJSON),
      authenticatorData: toBase64Url(response.authenticatorData),
      signature: toBase64Url(response.signature),
      userHandle: response.userHandle ? toBase64Url(response.userHandle) : undefined
    }
  })
}

export const logout = () => request('logout', {})
