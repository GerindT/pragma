import { createI18n } from 'vue-i18n'
import sq from '../locales/sq.json'
import en from '../locales/en.json'

const STORAGE_KEY = 'pyramid_locale'
const saved = localStorage.getItem(STORAGE_KEY)
const locale = saved === 'en' ? 'en' : 'sq'

export const i18n = createI18n({
  legacy: false,
  locale,
  fallbackLocale: 'en',
  messages: { sq, en },
})

export function getInitialLocale() {
  return locale
}
