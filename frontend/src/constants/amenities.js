import { i18n } from '../plugins/i18n'

// Predefined amenity catalog — mirrors backend db.AmenityLabels.
export const AMENITY_CATALOG = [
  { key: 'electricity', icon: '⚡' },
  { key: 'led_lighting', icon: '💡' },
  { key: 'ac', icon: '❄️' },
  { key: 'wifi', icon: '📶' },
  { key: 'projector', icon: '📽️' },
  { key: 'sound_system', icon: '🔊' },
  { key: 'stage', icon: '🎭' },
  { key: 'natural_light', icon: '🌞' },
  { key: 'heating', icon: '🔥' },
  { key: 'water', icon: '🚰' },
  { key: 'restrooms', icon: '🚻' },
  { key: 'wheelchair', icon: '♿' },
]

const ICON_BY_KEY = Object.fromEntries(AMENITY_CATALOG.map(a => [a.key, a.icon]))

export function amenityLabel(key) {
  const t = i18n.global.t
  return t(`amenities.${key}`, key)
}

export function amenityIcon(key) {
  return ICON_BY_KEY[key] || '✓'
}

export function parseAmenities(raw) {
  if (!raw) return []
  let arr = raw
  if (typeof raw === 'string') {
    try { arr = JSON.parse(raw) } catch { return [] }
  }
  if (!Array.isArray(arr)) return []
  return arr.filter(a => a && a.enabled !== false).map(a => ({
    ...a,
    label: a.label || amenityLabel(a.key),
  }))
}
