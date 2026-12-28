// Load the Telegram SDK only inside Telegram, so the PWA does not depend on telegram.org.
// document.write keeps the order: the SDK is ready before the app starts.
if (location.hash.includes('tgWebApp') || sessionStorage.getItem('__telegram__initParams')) {
  document.write('<script src="https://telegram.org/js/telegram-web-app.js"></script>')
}
