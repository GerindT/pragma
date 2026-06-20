import { ref, reactive, computed } from 'vue'

export const ASSET_HIT_W = 40
export const ASSET_HIT_H = 44
const MOVE_THRESHOLD = 4

function isInputFocused() {
  const el = document.activeElement
  if (!el) return false
  const tag = el.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || el.isContentEditable
}

function rectsIntersect(ax, ay, aw, ah, bx, by, bw, bh) {
  return ax < bx + bw && ax + aw > bx && ay < by + bh && ay + ah > by
}

export function useLayoutCanvasSelection({
  placedAssets,
  getCanvasW,
  getCanvasH,
  genId,
  getAvailableCount,
  onLayoutChange,
  onRedraw,
  enabled = () => true,
  onPasteSkipped,
}) {
  const selectedIds = ref(new Set())
  const primaryId = ref(null)
  const showSelectedPanel = ref(false)
  const marquee = reactive({ active: false, x0: 0, y0: 0, x1: 0, y1: 0 })
  const clipboard = ref([])

  const drag = reactive({
    active: false,
    mode: null,
    moved: false,
    startX: 0,
    startY: 0,
    origins: null,
    anchorId: null,
    anchorOffsetX: 0,
    anchorOffsetY: 0,
    shiftKey: false,
    marqueeBaseIds: null,
  })

  const selectedItems = computed(() => placedAssets.filter((p) => selectedIds.value.has(p.id)))
  const primaryAsset = computed(() => placedAssets.find((p) => p.id === primaryId.value) || null)
  const selectionCount = computed(() => selectedIds.value.size)

  function isSelected(id) {
    return selectedIds.value.has(id)
  }

  function selectOnly(id) {
    selectedIds.value = new Set([id])
    primaryId.value = id
  }

  function toggleInSelection(id) {
    const next = new Set(selectedIds.value)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    selectedIds.value = next
    primaryId.value = id
  }

  function selectAll() {
    selectedIds.value = new Set(placedAssets.map((p) => p.id))
    primaryId.value = placedAssets.length ? placedAssets[placedAssets.length - 1].id : null
  }

  function clearSelection() {
    selectedIds.value = new Set()
    primaryId.value = null
    showSelectedPanel.value = false
  }

  function clampPosition(x, y) {
    const w = getCanvasW()
    const h = getCanvasH()
    return {
      x: Math.max(5, Math.min(Math.round(x), w - 45)),
      y: Math.max(5, Math.min(Math.round(y), h - 49)),
    }
  }

  function hitTestAsset(px, py) {
    for (let i = placedAssets.length - 1; i >= 0; i--) {
      const a = placedAssets[i]
      if (px >= a.x && px <= a.x + ASSET_HIT_W && py >= a.y && py <= a.y + ASSET_HIT_H) return a
    }
    return null
  }

  function idsInMarquee(x0, y0, x1, y1) {
    const left = Math.min(x0, x1)
    const top = Math.min(y0, y1)
    const right = Math.max(x0, x1)
    const bottom = Math.max(y0, y1)
    return placedAssets
      .filter((a) => rectsIntersect(a.x, a.y, ASSET_HIT_W, ASSET_HIT_H, left, top, right - left, bottom - top))
      .map((a) => a.id)
  }

  function applyMarqueeSelection(shiftKey) {
    const ids = idsInMarquee(marquee.x0, marquee.y0, marquee.x1, marquee.y1)
    if (shiftKey && drag.marqueeBaseIds) {
      const next = new Set(drag.marqueeBaseIds)
      ids.forEach((id) => next.add(id))
      selectedIds.value = next
    } else {
      selectedIds.value = new Set(ids)
    }
    if (ids.length) primaryId.value = ids[ids.length - 1]
  }

  function onCanvasMouseDown(e, getCanvasPos) {
    if (!enabled() || e.button !== 0) return
    const pos = getCanvasPos(e)
    const hit = hitTestAsset(pos.x, pos.y)

    if (hit) {
      if (e.shiftKey) {
        toggleInSelection(hit.id)
      } else if (!isSelected(hit.id)) {
        selectOnly(hit.id)
      } else {
        primaryId.value = hit.id
      }
      showSelectedPanel.value = false
      drag.active = true
      drag.mode = 'group'
      drag.moved = false
      drag.shiftKey = e.shiftKey
      drag.startX = pos.x
      drag.startY = pos.y
      drag.origins = new Map(selectedItems.value.map((a) => [a.id, { x: a.x, y: a.y }]))
      drag.anchorId = hit.id
      drag.anchorOffsetX = pos.x - hit.x
      drag.anchorOffsetY = pos.y - hit.y
    } else {
      if (!e.shiftKey) clearSelection()
      drag.active = true
      drag.mode = 'marquee'
      drag.moved = false
      drag.shiftKey = e.shiftKey
      drag.startX = pos.x
      drag.startY = pos.y
      drag.marqueeBaseIds = e.shiftKey ? new Set(selectedIds.value) : null
      marquee.active = false
      marquee.x0 = pos.x
      marquee.y0 = pos.y
      marquee.x1 = pos.x
      marquee.y1 = pos.y
    }
    onRedraw()
  }

  function onCanvasMouseMove(e, getCanvasPos) {
    if (!enabled() || !drag.active) return
    const pos = getCanvasPos(e)

    if (drag.mode === 'marquee') {
      if (!drag.moved && (Math.abs(pos.x - drag.startX) > MOVE_THRESHOLD || Math.abs(pos.y - drag.startY) > MOVE_THRESHOLD)) {
        drag.moved = true
        marquee.active = true
      }
      if (marquee.active) {
        marquee.x1 = pos.x
        marquee.y1 = pos.y
        applyMarqueeSelection(drag.shiftKey)
      }
      onRedraw()
      return
    }

    if (drag.mode === 'group') {
      if (!drag.moved && (Math.abs(pos.x - drag.startX) > MOVE_THRESHOLD || Math.abs(pos.y - drag.startY) > MOVE_THRESHOLD)) {
        drag.moved = true
      }
      const anchor = placedAssets.find((p) => p.id === drag.anchorId)
      const originAnchor = drag.origins?.get(drag.anchorId)
      if (anchor && originAnchor) {
        const newAx = pos.x - drag.anchorOffsetX
        const newAy = pos.y - drag.anchorOffsetY
        const dx = newAx - originAnchor.x
        const dy = newAy - originAnchor.y
        for (const item of selectedItems.value) {
          const origin = drag.origins.get(item.id)
          if (!origin) continue
          const clamped = clampPosition(origin.x + dx, origin.y + dy)
          item.x = clamped.x
          item.y = clamped.y
        }
      }
      onRedraw()
    }
  }

  function onCanvasMouseUp() {
    if (!drag.active) return

    const wasGroupMove = drag.mode === 'group' && drag.moved

    if (drag.mode === 'marquee') {
      if (marquee.active) {
        applyMarqueeSelection(drag.shiftKey)
      }
      marquee.active = false
    }

    if (wasGroupMove) {
      onLayoutChange()
    } else if (drag.mode === 'group' && !drag.moved && selectionCount.value === 1) {
      showSelectedPanel.value = true
    }

    drag.active = false
    drag.mode = null
    drag.moved = false
    drag.origins = null
    drag.anchorId = null
    drag.marqueeBaseIds = null
    onRedraw()
  }

  function selectHitForContext(hit) {
    if (!hit) return
    if (!isSelected(hit.id)) selectOnly(hit.id)
    else primaryId.value = hit.id
  }

  function copySelection() {
    if (!selectedItems.value.length) return
    clipboard.value = selectedItems.value.map((item) => ({
      assetId: item.assetId,
      name: item.name,
      category: item.category,
      x: item.x,
      y: item.y,
      notes: item.notes || '',
      quantity: item.quantity || 1,
    }))
  }

  function pasteClipboard(offsetX = 20, offsetY = 20) {
    if (!clipboard.value.length) return { pasted: 0, skipped: [] }
    const skipped = []
    const newIds = []

    for (const snap of clipboard.value) {
      const avail = getAvailableCount(snap.assetId)
      if (avail <= 0) {
        skipped.push(snap.name)
        continue
      }
      const id = genId()
      const pos = clampPosition(snap.x + offsetX, snap.y + offsetY)
      placedAssets.push({
        id,
        assetId: snap.assetId,
        name: snap.name,
        category: snap.category,
        x: pos.x,
        y: pos.y,
        notes: snap.notes || '',
        quantity: snap.quantity || 1,
      })
      newIds.push(id)
    }

    if (newIds.length) {
      selectedIds.value = new Set(newIds)
      primaryId.value = newIds[0]
      onLayoutChange()
    }
    if (skipped.length && onPasteSkipped) onPasteSkipped(skipped)
    onRedraw()
    return { pasted: newIds.length, skipped }
  }

  function duplicateSelection(offsetX = 10, offsetY = 10) {
    copySelection()
    return pasteClipboard(offsetX, offsetY)
  }

  function removeSelection() {
    if (!selectionCount.value) return
    const ids = selectedIds.value
    for (let i = placedAssets.length - 1; i >= 0; i--) {
      if (ids.has(placedAssets[i].id)) placedAssets.splice(i, 1)
    }
    clearSelection()
    onLayoutChange()
    onRedraw()
  }

  function drawMarquee(ctx) {
    if (!marquee.active) return
    const x = Math.min(marquee.x0, marquee.x1)
    const y = Math.min(marquee.y0, marquee.y1)
    const w = Math.abs(marquee.x1 - marquee.x0)
    const h = Math.abs(marquee.y1 - marquee.y0)
    ctx.save()
    ctx.fillStyle = 'rgba(37, 99, 235, 0.12)'
    ctx.strokeStyle = '#2563EB'
    ctx.lineWidth = 1
    ctx.setLineDash([4, 3])
    ctx.fillRect(x, y, w, h)
    ctx.strokeRect(x, y, w, h)
    ctx.setLineDash([])
    ctx.restore()
  }

  function onKeyDown(e) {
    if (!enabled()) return
    if (isInputFocused()) return
    const mod = e.ctrlKey || e.metaKey

    if (mod && e.key.toLowerCase() === 'a') {
      e.preventDefault()
      selectAll()
      onRedraw()
    } else if (mod && e.key.toLowerCase() === 'c') {
      if (selectionCount.value) {
        e.preventDefault()
        copySelection()
      }
    } else if (mod && e.key.toLowerCase() === 'v') {
      e.preventDefault()
      pasteClipboard()
    } else if (e.key === 'Delete' || e.key === 'Backspace') {
      if (selectionCount.value) {
        e.preventDefault()
        removeSelection()
      }
    } else if (e.key === 'Escape') {
      clearSelection()
      onRedraw()
    }
  }

  function mount() {
    window.addEventListener('keydown', onKeyDown)
  }

  function unmount() {
    window.removeEventListener('keydown', onKeyDown)
  }

  return {
    selectedIds,
    primaryId,
    primaryAsset,
    selectedItems,
    selectionCount,
    showSelectedPanel,
    marquee,
    isSelected,
    selectOnly,
    toggleInSelection,
    selectAll,
    clearSelection,
    hitTestAsset,
    onCanvasMouseDown,
    onCanvasMouseMove,
    onCanvasMouseUp,
    copySelection,
    pasteClipboard,
    duplicateSelection,
    removeSelection,
    drawMarquee,
    selectHitForContext,
    mount,
    unmount,
    clipboard,
  }
}
