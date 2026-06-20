/** Preset room layouts — asset names matched against catalog (case-insensitive). */

const CANVAS_W = 800
const CANVAS_H = 500

export const LAYOUT_TEMPLATE_IDS = ['theater', 'banquet', 'classroom', 'boardroom', 'exhibition']

/** @typedef {{ name: string, category: string, x: number, y: number, quantity?: number }} TemplateItem */

/** @type {Record<string, TemplateItem[]>} */
const TEMPLATE_ITEMS = {
  theater: (() => {
    const items = [{ name: 'Podiums', category: 'furniture', x: 370, y: 40, quantity: 1 }]
    for (let r = 0; r < 5; r++) {
      for (let c = 0; c < 8; c++) {
        items.push({ name: 'Chairs', category: 'furniture', x: 120 + c * 70, y: 140 + r * 60, quantity: 1 })
      }
    }
    return items
  })(),
  banquet: (() => {
    const items = []
    for (let tr = 0; tr < 2; tr++) {
      for (let tc = 0; tc < 3; tc++) {
        const cx = 180 + tc * 240
        const cy = 150 + tr * 180
        items.push({ name: 'Round Tables', category: 'furniture', x: cx, y: cy, quantity: 1 })
        items.push({ name: 'Chairs', category: 'furniture', x: cx - 55, y: cy, quantity: 4 })
        items.push({ name: 'Chairs', category: 'furniture', x: cx + 55, y: cy, quantity: 4 })
      }
    }
    return items
  })(),
  classroom: (() => {
    const items = [{ name: 'Whiteboards', category: 'office', x: 380, y: 30, quantity: 1 }]
    for (let r = 0; r < 4; r++) {
      for (let c = 0; c < 3; c++) {
        const cx = 160 + c * 180
        const cy = 130 + r * 80
        items.push({ name: 'Folding Tables', category: 'furniture', x: cx, y: cy, quantity: 1 })
        items.push({ name: 'Chairs', category: 'furniture', x: cx, y: cy + 36, quantity: 2 })
      }
    }
    return items
  })(),
  boardroom: (() => {
    const items = [
      { name: 'Folding Tables', category: 'furniture', x: 300, y: 210, quantity: 4 },
      { name: 'LED Screens', category: 'visual', x: 370, y: 40, quantity: 1 },
    ]
    for (let c = 0; c < 6; c++) {
      items.push({ name: 'Chairs', category: 'furniture', x: 230 + c * 60, y: 150, quantity: 1 })
      items.push({ name: 'Chairs', category: 'furniture', x: 230 + c * 60, y: 300, quantity: 1 })
    }
    return items
  })(),
  exhibition: (() => {
    const items = []
    for (let i = 0; i < 6; i++) {
      items.push({
        name: 'Whiteboards',
        category: 'office',
        x: 120 + (i % 3) * 220,
        y: 120 + Math.floor(i / 3) * 180,
        quantity: 1,
      })
    }
    items.push({ name: 'Podiums', category: 'furniture', x: 380, y: 380, quantity: 1 })
    return items
  })(),
}

function normalizeName(name) {
  return String(name || '')
    .toLowerCase()
    .replace(/\s+/g, ' ')
    .trim()
}

function findAsset(assets, name) {
  const target = normalizeName(name)
  if (!target) return null

  const exact = assets.find((a) => normalizeName(a.name) === target)
  if (exact) return exact

  const singular = target.endsWith('s') ? target.slice(0, -1) : `${target}s`
  const alt = assets.find((a) => {
    const n = normalizeName(a.name)
    return n === singular || n.startsWith(target) || target.startsWith(n)
  })
  if (alt) return alt

  return assets.find((a) => normalizeName(a.name).includes(target) || target.includes(normalizeName(a.name))) || null
}

/**
 * Build layout JSON from a template id and available assets.
 * @returns {{ layout: string, skipped: string[] }}
 */
export function buildLayoutFromTemplate(templateId, assets) {
  const items = TEMPLATE_ITEMS[templateId]
  if (!items) return { layout: '[]', skipped: [] }

  const placed = []
  const skipped = []

  for (const item of items) {
    const asset = findAsset(assets, item.name)
    if (!asset) {
      skipped.push(item.name)
      continue
    }
    placed.push({
      assetId: asset.id,
      name: asset.name,
      category: asset.category || item.category,
      x: Math.max(5, Math.min(item.x, CANVAS_W - 50)),
      y: Math.max(5, Math.min(item.y, CANVAS_H - 50)),
      notes: '',
      quantity: item.quantity || 1,
    })
  }

  return { layout: JSON.stringify(placed), skipped }
}

export function getTemplateItems(templateId) {
  return TEMPLATE_ITEMS[templateId] || []
}
