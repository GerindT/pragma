const MOVED_THRESHOLD = 15

function parseItems(raw) {
  if (!raw || raw === '{}' || raw === '[]') return []
  try {
    const v = JSON.parse(raw)
    return Array.isArray(v) ? v : []
  } catch {
    return []
  }
}

function qtyByAsset(items) {
  const m = {}
  for (const it of items) {
    const q = it.quantity > 0 ? it.quantity : 1
    m[it.assetId] = (m[it.assetId] || 0) + q
  }
  return m
}

function posByAsset(items) {
  const m = {}
  for (const it of items) {
    if (m[it.assetId] == null) {
      m[it.assetId] = { x: it.x || 0, y: it.y || 0 }
    }
  }
  return m
}

function nameFor(items, id) {
  const hit = items.find((it) => it.assetId === id)
  return hit?.name || `Asset ${id}`
}

export function diffLayouts(defaultJson, customJson) {
  const defItems = parseItems(defaultJson)
  const custItems = parseItems(customJson)
  const defQty = qtyByAsset(defItems)
  const custQty = qtyByAsset(custItems)
  const defPos = posByAsset(defItems)
  const custPos = posByAsset(custItems)

  const added = []
  const removed = []
  const moved = []

  for (const [idStr, cq] of Object.entries(custQty)) {
    const id = Number(idStr)
    const dq = defQty[id] || 0
    if (cq > dq) {
      added.push(`${nameFor(custItems, id)} (+${cq - dq})`)
    }
  }
  for (const [idStr, dq] of Object.entries(defQty)) {
    const id = Number(idStr)
    const cq = custQty[id] || 0
    if (cq < dq) {
      removed.push(`${nameFor(defItems, id)} (-${dq - cq})`)
    }
    if (cq > 0 && dq > 0) {
      const dp = defPos[id]
      const cp = custPos[id]
      if (dp && cp) {
        const dx = Math.abs(dp.x - cp.x)
        const dy = Math.abs(dp.y - cp.y)
        if (dx >= MOVED_THRESHOLD || dy >= MOVED_THRESHOLD) {
          moved.push(nameFor(custItems, id))
        }
      }
    }
  }

  return { added, removed, moved }
}

export function hasCustomLayout(defaultJson, customJson) {
  const custom = parseItems(customJson)
  if (!custom.length) return false
  const def = parseItems(defaultJson)
  if (def.length !== custom.length) return true
  return JSON.stringify(def) !== JSON.stringify(custom)
}

export function parseLayoutItems(raw) {
  return parseItems(raw)
}
