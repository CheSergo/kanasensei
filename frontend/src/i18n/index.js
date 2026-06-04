import { createI18n } from 'vue-i18n'
import en from './locales/en.json'
import ru from './locales/ru.json'

export const LOCALE_STORAGE_KEY = 'hiragana-locale'

export function getInitialLocale() {
  try {
    const s = localStorage.getItem(LOCALE_STORAGE_KEY)
    if (s === 'en' || s === 'ru') return s
  } catch {
    /* ignore */
  }
  return 'ru'
}

export function createAppI18n() {
  return createI18n({
    legacy: false,
    locale: getInitialLocale(),
    fallbackLocale: 'en',
    messages: { en, ru },
    globalInjection: true,
    missingWarn: false,
    fallbackWarn: false,
  })
}
