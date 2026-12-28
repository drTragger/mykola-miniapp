export class ApiError extends Error {
  constructor(message, status, code) {
    super(message)
    this.status = status
    this.code = code
  }
}

// The app is authenticated by its session cookie, the dev server by a header.
const authHeaders = import.meta.env.DEV ? { 'X-Debug-Dev-Access': '1' } : {}

export async function request(method, url, body) {
  let response
  try {
    response = await fetch(url, {
      method,
      cache: 'no-store',
      headers: { ...authHeaders, ...(body === undefined ? {} : { 'Content-Type': 'application/json' }) },
      body: body === undefined ? undefined : JSON.stringify(body)
    })
  } catch {
    throw new ApiError('Немає зв’язку з Миколою', 0)
  }

  const data = await response.json().catch(() => null)
  if (response.ok && data !== null) return data
  throw new ApiError(data?.error || `Помилка сервера (${response.status})`, response.status, data?.code)
}

async function authorized(method, url, body) {
  try {
    return await request(method, url, body)
  } catch (error) {
    if (error.status === 401) window.dispatchEvent(new Event('auth-required'))
    throw error
  }
}

export const apiGet = (url) => authorized('GET', url)
export const apiPost = (url, body = {}) => authorized('POST', url, body)
export const apiDelete = (url) => authorized('DELETE', url)
