const tg = window.Telegram?.WebApp
const isDev = import.meta.env.DEV

function getHeaders(extra = {}) {
  const headers = { ...extra }

  if (tg?.initData) {
    headers['X-Telegram-Init-Data'] = tg.initData
    return headers
  }

  if (isDev) {
    headers['X-Debug-Dev-Access'] = '1'
    return headers
  }

  // The PWA is authenticated by its session cookie.
  return headers
}

function checkResponse(response) {
  if (response.status === 401) {
    window.dispatchEvent(new Event('auth-required'))
  }
  if (!response.ok) {
    throw new Error(`HTTP ${response.status}`)
  }
}

export async function apiGet(url) {
  const response = await fetch(url, {
    method: 'GET',
    cache: 'no-store',
    headers: getHeaders()
  })

  checkResponse(response)

  return response.json()
}

export async function apiPost(url, body) {
  const response = await fetch(url, {
    method: 'POST',
    cache: 'no-store',
    headers: getHeaders({
      'Content-Type': 'application/json'
    }),
    body: JSON.stringify(body)
  })

  checkResponse(response)

  return response.json()
}

export async function apiDelete(url) {
  const response = await fetch(url, {
    method: 'DELETE',
    cache: 'no-store',
    headers: getHeaders()
  })

  checkResponse(response)

  return response.json()
}
