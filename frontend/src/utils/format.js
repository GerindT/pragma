import { i18n } from '../plugins/i18n'

function intlLocale() {
  return i18n.global.locale.value === 'en' ? 'en-GB' : 'sq-AL'
}

export function formatDate(iso, options = {}) {
  if (!iso) return ''
  const d = iso.includes('T') ? new Date(iso) : new Date(iso + 'T00:00:00')
  return d.toLocaleDateString(intlLocale(), options)
}

export function formatDateTime(iso, options = {}) {
  if (!iso) return ''
  return new Date(iso).toLocaleString(intlLocale(), options)
}

export function formatNumber(value, options = {}) {
  return Number(value).toLocaleString(intlLocale(), options)
}

export function formatCurrency(value, currency = 'EUR') {
  return Number(value).toLocaleString(intlLocale(), { style: 'currency', currency })
}

export function formatMonthYear(year, month) {
  return new Date(year, month, 1).toLocaleDateString(intlLocale(), { month: 'long', year: 'numeric' })
}

export function formatDayShort(iso) {
  return formatDate(iso, { weekday: 'short', day: 'numeric', month: 'short' })
}

export function formatDayChip(iso) {
  return formatDate(iso, { day: 'numeric', month: 'short' })
}
