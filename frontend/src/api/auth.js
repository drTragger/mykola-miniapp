import { inTelegram } from '../telegram'
import { fromBase64Url, toBase64Url } from '../utils/base64url'
import { apiDelete, apiGet, apiPost, request } from './client'

// The server accepts a passkey check for five minutes; ask again a little earlier.
const IDENTITY_MAX_AGE = 4 * 60 * 1000
let confirmedAt = 0

const call = (path, body) => request(body ? 'POST' : 'GET', `/api/auth/${path}`, body)

function friendlyError(error) {
  if (error.name === 'NotAllowedError') return new Error('Підтвердження скасовано')
  if (error.name === 'InvalidStateError') return new Error('Цей пристрій уже додано, просто увійди')
  return error
}

const withId = (item) => ({ ...item, id: fromBase64Url(item.id) })

export async function isAuthenticated() {
  return (await call('status')).authenticated
}

export async function register(code) {
  const { publicKey } = await call('register/begin', { code })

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

  await call('register/finish', {
    id: credential.id,
    rawId: toBase64Url(credential.rawId),
    type: credential.type,
    response: {
      clientDataJSON: toBase64Url(credential.response.clientDataJSON),
      attestationObject: toBase64Url(credential.response.attestationObject),
      transports: credential.response.getTransports?.() ?? []
    }
  })
  confirmedAt = Date.now()
}

export async function login() {
  const { publicKey } = await call('login/begin', {})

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
  await call('login/finish', {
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
  confirmedAt = Date.now()
}

// Asks for Face ID before an action that is hard to undo, unless it was just used.
export async function confirmIdentity() {
  if (inTelegram || import.meta.env.DEV || Date.now() - confirmedAt < IDENTITY_MAX_AGE) return
  await login()
}

export const logout = () => call('logout', {})

export const fetchDevices = async () => (await apiGet('/api/auth/devices')).devices

export async function removeDevice(id) {
  await confirmIdentity()
  await apiDelete(`/api/auth/devices/${id}`)
}

export async function logoutOthers() {
  await confirmIdentity()
  await apiPost('/api/auth/logout-others')
}
