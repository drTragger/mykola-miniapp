// The Mini App in Telegram is the fallback for the PWA.
export const telegram = window.Telegram?.WebApp
export const inTelegram = Boolean(telegram?.initData)

export function confirmAction(text) {
  if (!inTelegram || !telegram.showConfirm) return Promise.resolve(window.confirm(text))
  return new Promise((resolve) => telegram.showConfirm(text, (ok) => resolve(Boolean(ok))))
}
