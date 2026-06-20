import { defineStore } from 'pinia'
import axios from 'axios'
import { i18n } from '../plugins/i18n'

const STORAGE_KEY = 'pyramid_locale'

export const useLocaleStore = defineStore('locale', {
  state: () => ({
    locale: i18n.global.locale.value,
  }),

  actions: {
    setLocale(locale) {
      if (locale !== 'sq' && locale !== 'en') return
      this.locale = locale
      i18n.global.locale.value = locale
      localStorage.setItem(STORAGE_KEY, locale)
      document.documentElement.lang = locale
      axios.defaults.headers.common['Accept-Language'] = locale
    },

    init() {
      document.documentElement.lang = this.locale
      axios.defaults.headers.common['Accept-Language'] = this.locale
    },
  },
})
