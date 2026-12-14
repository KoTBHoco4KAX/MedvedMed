interface TelegramWebApp {
  initData: string
  ready(): void
  expand(): void
}

declare global {
  interface Window {
    Telegram?: { WebApp?: TelegramWebApp }
  }
}

export function initTelegram(): TelegramWebApp | null {
  const webApp = window.Telegram?.WebApp
  if (webApp) {
    webApp.ready()
    webApp.expand()
  }
  return webApp ?? null
}

export function telegramInitData(): string {
  return initTelegram()?.initData ?? ''
}
