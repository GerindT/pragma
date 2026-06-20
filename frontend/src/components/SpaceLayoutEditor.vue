<template>
  <div class="layout-editor" @click="handleGlobalClick">
    <div class="editor-grid">
      <div v-if="!readonly" class="asset-sidebar card">
        <div class="templates-block">
          <h4>{{ t('layoutEditor.quickLayouts') }}</h4>
          <p class="hint">{{ t('layoutEditor.templatesHint') }}</p>
          <div class="template-btns">
            <button
              v-for="id in templateIds"
              :key="id"
              type="button"
              class="template-btn"
              @click.stop="applyTemplate(id)"
            >
              {{ t(`layoutEditor.templates.${id}`) }}
            </button>
          </div>
          <p v-if="templateMessage" class="template-msg">{{ templateMessage }}</p>
        </div>

        <h4>{{ t('layoutEditor.assets') }}</h4>
        <input v-model="searchQuery" type="text" class="search-input" :placeholder="t('layoutEditor.searchAssets')" />
        <p class="hint">{{ t('layoutEditor.dragHint') }}</p>
        <div v-for="group in filteredSidebarGroups" :key="group.key" class="sidebar-group">
          <div class="sidebar-group-header" @click="toggleGroup(group.key)">
            <span class="group-arrow">{{ openGroups[group.key] ? '▼' : '▶' }}</span>
            <strong>{{ group.label }}</strong>
            <span class="group-count">{{ group.items.length }}</span>
          </div>
          <div v-show="openGroups[group.key]" class="sidebar-group-body">
            <div
              v-for="asset in group.items"
              :key="asset.id"
              class="asset-drag-item"
              :class="{ shake: shakeId === asset.id, 'out-of-stock': availableCount(asset) <= 0 }"
              :draggable="availableCount(asset) > 0"
              @dragstart="onDragStart($event, asset)"
            >
              <span class="asset-icon">{{ getSidebarIcon(asset) }}</span>
              <div class="asset-info">
                <strong>{{ asset.name }}</strong>
                <span :class="badgeClass(asset)">{{ badgeLabel(asset) }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="canvas-column">
        <div
          class="canvas-wrapper card"
          :class="{ readonly }"
          tabindex="0"
          @drop="onDrop"
          @dragover.prevent
          @mousedown="onCanvasMouseDown"
          @mousemove="onCanvasMouseMove"
          @mouseup="onCanvasMouseUp"
          @mouseleave="onCanvasMouseUp"
          @contextmenu.prevent="onCanvasContextMenu"
        >
          <canvas ref="canvasEl" :width="canvasW" :height="canvasH"></canvas>
        </div>

        <p v-if="!readonly" class="shortcuts-hint muted small">{{ t('layoutEditor.shortcutsHint') }}</p>

        <div
          v-if="!readonly && selectionCount > 0 && showSelectedPanel"
          class="selected-panel card"
          @mousedown.stop
          @click.stop
        >
          <div class="selected-panel-head">
            <strong v-if="selectionCount === 1">{{ primaryAsset?.name }}</strong>
            <strong v-else>{{ t('layoutEditor.itemsSelected', { n: selectionCount }) }}</strong>
            <button type="button" class="btn-close" :aria-label="t('layoutEditor.closePanel')" @click="clearSelection">×</button>
          </div>
          <div v-if="selectionCount === 1 && primaryAsset" class="selected-panel-grid">
            <div class="form-group">
              <label>{{ t('layoutEditor.quantity') }}</label>
              <input v-model.number="editQuantity" type="number" min="1" class="field-input" @change="autoSaveQuantity" />
            </div>
            <div class="form-group form-group-wide">
              <label>{{ t('layoutEditor.notes') }}</label>
              <textarea v-model="editNotes" rows="2" class="field-input" @change="autoSaveNotes"></textarea>
            </div>
          </div>
          <button type="button" class="btn-ghost btn-sm" @click="removeSelected">{{ t('layoutEditor.remove') }}</button>
        </div>
      </div>
    </div>

    <div v-if="!readonly && contextMenu.visible" class="context-menu" :style="{ left: contextMenu.x + 'px', top: contextMenu.y + 'px' }">
      <div v-if="selectionCount === 1" class="context-item" @click="openSelectedPanel">{{ t('layoutEditor.editDetails') }}</div>
      <div class="context-item" @click="copyFromContextMenu">{{ t('layoutEditor.copy') }}</div>
      <div class="context-item" @click="pasteFromContextMenu">{{ t('layoutEditor.paste') }}</div>
      <div class="context-item" @click="selectAllFromContextMenu">{{ t('layoutEditor.selectAll') }}</div>
      <div class="context-item" @click="removeFromContextMenu">{{ t('layoutEditor.remove') }}</div>
      <div class="context-item" @click="duplicateFromContextMenu">{{ t('layoutEditor.duplicate') }}</div>
    </div>

    <p v-if="!readonly" class="placed-count muted small">
      {{ t('layoutEditor.placedCount', { n: placedAssets.length }) }}
    </p>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { LAYOUT_TEMPLATE_IDS, buildLayoutFromTemplate } from '../constants/layoutTemplates.js'
import { useLayoutCanvasSelection } from '../composables/useLayoutCanvasSelection.js'

const props = defineProps({
  layoutJson: { type: String, default: '' },
  shape: { type: String, default: 'rect' },
  spaceName: { type: String, default: 'Room' },
  assets: { type: Array, default: () => [] },
  readonly: { type: Boolean, default: false },
})

const emit = defineEmits(['update:layoutJson'])
const { t } = useI18n()

const canvasEl = ref(null)
const canvasW = 800
const canvasH = 500
const placedAssets = reactive([])
let nextId = 1
function genId() {
  return nextId++
}

const editQuantity = ref(1)
const editNotes = ref('')
const contextMenu = reactive({ visible: false, x: 0, y: 0, asset: null })

const selection = useLayoutCanvasSelection({
  placedAssets,
  getCanvasW: () => canvasW,
  getCanvasH: () => canvasH,
  genId,
  getAvailableCount: (assetId) => {
    const asset = props.assets.find((a) => a.id === assetId)
    if (!asset) return 0
    return (asset.available || 0) - placedAssets.filter((p) => p.assetId === assetId).length
  },
  onLayoutChange: () => emitLayout(),
  onRedraw: () => draw(),
  enabled: () => !props.readonly,
  onPasteSkipped: (skipped) => {
    templateMessage.value = t('layoutEditor.pasteSkipped', { items: skipped.join(', ') })
    setTimeout(() => { templateMessage.value = '' }, 4000)
  },
})

const {
  primaryAsset,
  selectionCount,
  showSelectedPanel,
  isSelected,
  clearSelection,
  hitTestAsset,
  onCanvasMouseDown: selectionMouseDown,
  onCanvasMouseMove: selectionMouseMove,
  onCanvasMouseUp: selectionMouseUp,
  copySelection,
  pasteClipboard,
  duplicateSelection,
  removeSelection,
  drawMarquee,
  selectHitForContext,
  selectAll,
  mount: mountSelection,
  unmount: unmountSelection,
} = selection
const searchQuery = ref('')
const templateMessage = ref('')
const templateIds = LAYOUT_TEMPLATE_IDS
const GROUP_KEYS = ['seating', 'tables', 'avEquipment', 'presentation', 'other']
const openGroups = reactive({ seating: true, tables: true, avEquipment: true, presentation: true, other: true })
const shakeId = ref(null)
let dragAsset = null
let animFrame = null
let suppressEmit = false

const CATEGORY_COLORS = {
  furniture: '#D4A574',
  audio: '#6B5CE7',
  visual: '#2D9CDB',
  lighting: '#F2C94C',
  cables: '#828282',
  office: '#27AE60',
  electronics: '#EB5757',
}
const SIDEBAR_ICONS = { furniture: '🪑', audio: '🎤', visual: '📺', lighting: '💡', cables: '🔌', office: '📋', electronics: '💻' }

function categoryColor(cat) {
  return CATEGORY_COLORS[(cat || '').toLowerCase()] || '#888888'
}
function getSidebarIcon(asset) {
  return SIDEBAR_ICONS[asset.category] || '📦'
}
function getSidebarGroup(asset) {
  const name = (asset.name || '').toLowerCase()
  const cat = (asset.category || '').toLowerCase()
  if (cat === 'furniture' && (name.includes('chair') || name.includes('stool') || name.includes('seat') || name.includes('bench'))) return 'seating'
  if (cat === 'furniture' && (name.includes('table') || name.includes('desk'))) return 'tables'
  if (cat === 'furniture') return 'seating'
  if (cat === 'audio') return 'avEquipment'
  if (cat === 'visual') return 'presentation'
  return 'other'
}

const sidebarGroups = computed(() => {
  const groups = { seating: [], tables: [], avEquipment: [], presentation: [], other: [] }
  props.assets.forEach((asset) => {
    const group = getSidebarGroup(asset)
    if (groups[group]) groups[group].push(asset)
  })
  return groups
})

const filteredSidebarGroups = computed(() => {
  const q = searchQuery.value.toLowerCase()
  return GROUP_KEYS
    .map((key) => ({
      key,
      label: t(`layoutEditor.groups.${key}`),
      items: (sidebarGroups.value[key] || []).filter((a) => !q || a.name.toLowerCase().includes(q) || (a.category || '').toLowerCase().includes(q)),
    }))
    .filter((g) => g.items.length)
})

function toggleGroup(name) {
  openGroups[name] = !openGroups[name]
}
function availableCount(asset) {
  return (asset.available || 0) - placedAssets.filter((p) => p.assetId === asset.id).length
}
function badgeLabel(asset) {
  const avail = availableCount(asset)
  return avail <= 0 ? t('layoutEditor.outOfStock') : t('layoutEditor.availCount', { n: avail })
}
function badgeClass(asset) {
  const avail = availableCount(asset)
  if (avail <= 0) return 'badge-gray'
  if (avail < 5) return 'badge-red'
  if (avail <= 10) return 'badge-orange'
  return 'badge-green'
}

function loadFromJson(json) {
  suppressEmit = true
  placedAssets.splice(0, placedAssets.length)
  clearSelection()
  if (json && json !== '{}') {
    try {
      const items = JSON.parse(json)
      if (Array.isArray(items)) {
        items.forEach((item) => {
          placedAssets.push({
            id: genId(),
            assetId: item.assetId,
            name: item.name,
            category: item.category,
            x: item.x || 10,
            y: item.y || 10,
            notes: item.notes || '',
            quantity: item.quantity || 1,
          })
        })
      }
    } catch {
      /* ignore */
    }
  }
  suppressEmit = false
  draw()
}

function syncSelectedFields(asset) {
  editQuantity.value = asset?.quantity || 1
  editNotes.value = asset?.notes || ''
}

function applyTemplate(templateId) {
  templateMessage.value = ''
  const { layout, skipped } = buildLayoutFromTemplate(templateId, props.assets)
  loadFromJson(layout)
  emitLayout()
  clearSelection()
  if (skipped.length) {
    templateMessage.value = t('layoutEditor.templateSkipped', { items: skipped.join(', ') })
  } else {
    templateMessage.value = t('layoutEditor.templateApplied', { name: t(`layoutEditor.templates.${templateId}`) })
  }
  setTimeout(() => {
    templateMessage.value = ''
  }, 4000)
}

function openSelectedPanel() {
  if (contextMenu.asset) {
    selectHitForContext(contextMenu.asset)
    syncSelectedFields(contextMenu.asset)
    showSelectedPanel.value = true
  }
  contextMenu.visible = false
  draw()
}

function emitLayout() {
  if (suppressEmit || props.readonly) return
  const layout = JSON.stringify(
    placedAssets.map((p) => ({
      assetId: p.assetId,
      name: p.name,
      category: p.category,
      x: p.x,
      y: p.y,
      notes: p.notes || '',
      quantity: p.quantity || 1,
    })),
  )
  emit('update:layoutJson', layout)
}

function onDragStart(e, asset) {
  if (props.readonly || availableCount(asset) <= 0) {
    e.preventDefault()
    shakeId.value = asset.id
    setTimeout(() => (shakeId.value = null), 500)
    return
  }
  dragAsset = asset
  e.dataTransfer.setData('text/plain', asset.id.toString())
}

function onDrop(e) {
  if (props.readonly || !dragAsset) return
  const rect = canvasEl.value.parentElement.getBoundingClientRect()
  const x = Math.round((e.clientX - rect.left - 20) / 20) * 20
  const y = Math.round((e.clientY - rect.top - 20) / 20) * 20
  placedAssets.push({
    id: genId(),
    assetId: dragAsset.id,
    name: dragAsset.name,
    category: dragAsset.category,
    x: Math.max(5, Math.min(x, canvasW - 50)),
    y: Math.max(5, Math.min(y, canvasH - 50)),
    notes: '',
    quantity: 1,
  })
  dragAsset = null
  draw()
  emitLayout()
}

function getCanvasPos(e) {
  const canvas = canvasEl.value
  const rect = canvas.getBoundingClientRect()
  const scaleX = canvas.width / rect.width
  const scaleY = canvas.height / rect.height
  return { x: (e.clientX - rect.left) * scaleX, y: (e.clientY - rect.top) * scaleY }
}

function onCanvasMouseDown(e) {
  if (props.readonly || e.button !== 0) return
  contextMenu.visible = false
  selectionMouseDown(e, getCanvasPos)
  if (primaryAsset.value) syncSelectedFields(primaryAsset.value)
}

function onCanvasMouseMove(e) {
  if (props.readonly) return
  if (animFrame) return
  animFrame = requestAnimationFrame(() => {
    selectionMouseMove(e, getCanvasPos)
    animFrame = null
  })
}

function onCanvasMouseUp() {
  selectionMouseUp()
}

function onCanvasContextMenu(e) {
  if (props.readonly) return
  const pos = getCanvasPos(e)
  const hit = hitTestAsset(pos.x, pos.y)
  if (hit) {
    selectHitForContext(hit)
    contextMenu.asset = hit
    contextMenu.x = e.clientX
    contextMenu.y = e.clientY
    contextMenu.visible = true
    syncSelectedFields(hit)
  } else {
    contextMenu.visible = false
  }
  draw()
}

function handleGlobalClick() {
  contextMenu.visible = false
}

function copyFromContextMenu() {
  copySelection()
  contextMenu.visible = false
}

function pasteFromContextMenu() {
  pasteClipboard()
  contextMenu.visible = false
}

function selectAllFromContextMenu() {
  selectAll()
  contextMenu.visible = false
  draw()
}

function removeFromContextMenu() {
  removeSelection()
  contextMenu.visible = false
}

function duplicateFromContextMenu() {
  duplicateSelection()
  contextMenu.visible = false
}

function autoSaveQuantity() {
  if (primaryAsset.value) {
    const item = placedAssets.find((p) => p.id === primaryAsset.value.id)
    if (item) item.quantity = Math.max(1, parseInt(editQuantity.value, 10) || 1)
    draw()
    emitLayout()
  }
}

function autoSaveNotes() {
  if (primaryAsset.value) {
    const item = placedAssets.find((p) => p.id === primaryAsset.value.id)
    if (item) item.notes = editNotes.value
    draw()
    emitLayout()
  }
}

function removeSelected() {
  removeSelection()
}

function roomPath(ctx, w, h, shape) {
  const m = 4
  const x0 = m, y0 = m, x1 = w - m, y1 = h - m
  ctx.beginPath()
  if (shape === 'circle') {
    ctx.ellipse((x0 + x1) / 2, (y0 + y1) / 2, (x1 - x0) / 2, (y1 - y0) / 2, 0, 0, Math.PI * 2)
  } else if (shape === 'trapezoid') {
    const inset = (x1 - x0) * 0.18
    ctx.moveTo(x0 + inset, y0)
    ctx.lineTo(x1 - inset, y0)
    ctx.lineTo(x1, y1)
    ctx.lineTo(x0, y1)
    ctx.closePath()
  } else if (shape === 'l_shape') {
    const cx = x0 + (x1 - x0) * 0.55
    const cy = y0 + (y1 - y0) * 0.45
    ctx.moveTo(x0, y0)
    ctx.lineTo(cx, y0)
    ctx.lineTo(cx, cy)
    ctx.lineTo(x1, cy)
    ctx.lineTo(x1, y1)
    ctx.lineTo(x0, y1)
    ctx.closePath()
  } else {
    ctx.rect(x0, y0, x1 - x0, y1 - y0)
  }
}

function drawAssetIcon(ctx, asset, x, y, fillColor) {
  const boxCenterX = x + 20
  const boxCenterY = y + 20
  ctx.fillStyle = fillColor
  ctx.strokeStyle = '#000'
  ctx.lineWidth = 1.5
  ctx.fillRect(boxCenterX - 12, boxCenterY - 12, 24, 24)
  ctx.strokeRect(boxCenterX - 12, boxCenterY - 12, 24, 24)
}

function draw() {
  nextTick(() => {
    const canvas = canvasEl.value
    if (!canvas) return
    const ctx = canvas.getContext('2d')
    const w = canvas.width
    const h = canvas.height
    ctx.fillStyle = '#faf7f1'
    ctx.fillRect(0, 0, w, h)

    if (!props.readonly) {
      ctx.strokeStyle = '#ddd'
      ctx.lineWidth = 0.5
      for (let x = 0; x < w; x += 20) {
        ctx.beginPath()
        ctx.moveTo(x, 0)
        ctx.lineTo(x, h)
        ctx.stroke()
      }
      for (let y = 0; y < h; y += 20) {
        ctx.beginPath()
        ctx.moveTo(0, y)
        ctx.lineTo(w, y)
        ctx.stroke()
      }
    }

    roomPath(ctx, w, h, props.shape || 'rect')
    ctx.fillStyle = '#fff'
    ctx.fill()
    ctx.strokeStyle = '#000'
    ctx.lineWidth = props.readonly ? 2.5 : 3
    ctx.stroke()

    ctx.save()
    roomPath(ctx, w, h, props.shape || 'rect')
    ctx.clip()

    placedAssets.forEach((asset) => {
      const x = asset.x
      const y = asset.y
      const isSel = !props.readonly && isSelected(asset.id)
      const color = categoryColor(asset.category)
      if (isSel) {
        ctx.save()
        ctx.strokeStyle = '#2563EB'
        ctx.lineWidth = 2
        ctx.setLineDash([6, 3])
        ctx.strokeRect(x - 3, y - 3, 46, 50)
        ctx.setLineDash([])
        ctx.restore()
      }
      ctx.fillStyle = '#fff'
      ctx.strokeStyle = '#000'
      ctx.lineWidth = 2
      ctx.fillRect(x, y, 40, 40)
      ctx.strokeRect(x, y, 40, 40)
      drawAssetIcon(ctx, asset, x, y, color)
      if (asset.quantity > 1) {
        ctx.fillStyle = '#ff6b35'
        ctx.font = 'bold 12px Inter, sans-serif'
        ctx.fillText(String(asset.quantity), x + 33, y + 38)
      }
      ctx.fillStyle = '#000'
      ctx.font = '9px Inter, sans-serif'
      ctx.fillText((asset.name || '').substring(0, 10), x, y + 53)
    })
    ctx.restore()

    if (!props.readonly) drawMarquee(ctx)

    ctx.fillStyle = '#000'
    ctx.font = 'bold 14px Inter, sans-serif'
    ctx.fillText(props.spaceName || 'Room', 12, 24)
  })
}

watch(
  () => props.layoutJson,
  (json) => {
    loadFromJson(json)
  },
  { immediate: true },
)

watch(
  () => [props.shape, props.spaceName, props.readonly],
  () => draw(),
)

onMounted(() => {
  nextId = Date.now()
  mountSelection()
  draw()
})

onUnmounted(() => {
  if (animFrame) cancelAnimationFrame(animFrame)
  unmountSelection()
})
</script>

<style scoped>
.layout-editor {
  position: relative;
}
.editor-grid {
  display: grid;
  grid-template-columns: 220px 1fr;
  gap: 16px;
  align-items: start;
}
.canvas-column {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}
.templates-block {
  margin-bottom: 16px;
  padding-bottom: 14px;
  border-bottom: 1px solid #eee;
}
.template-btns {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.template-btn {
  font-size: 11px;
  font-weight: 700;
  padding: 5px 8px;
  border: 1px solid #000;
  background: #f5f0e8;
  cursor: pointer;
  font-family: inherit;
}
.template-btn:hover {
  background: #ff6b35;
  color: #fff;
}
.template-msg {
  font-size: 11px;
  color: #666;
  margin: 8px 0 0;
  line-height: 1.4;
}
.selected-panel {
  padding: 12px;
}
.selected-panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 10px;
}
.selected-panel-head strong {
  font-size: 14px;
}
.btn-close {
  border: none;
  background: transparent;
  font-size: 20px;
  line-height: 1;
  cursor: pointer;
  padding: 0 4px;
}
.selected-panel-grid {
  display: grid;
  grid-template-columns: 100px 1fr;
  gap: 10px;
  margin-bottom: 10px;
}
.form-group-wide {
  grid-column: 1 / -1;
}
@media (max-width: 600px) {
  .selected-panel-grid {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 768px) {
  .editor-grid {
    grid-template-columns: 1fr;
  }
}
.card {
  background: #fff;
  border: 2px solid #000;
  padding: 12px;
}
.asset-sidebar h4 {
  margin: 0 0 10px;
  font-size: 14px;
}
.search-input {
  width: 100%;
  padding: 6px 8px;
  border: 1px solid #ccc;
  margin-bottom: 8px;
  font-size: 13px;
}
.hint {
  font-size: 12px;
  color: #666;
  margin: 0 0 10px;
}
.sidebar-group-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 0;
  cursor: pointer;
  font-size: 13px;
}
.group-count {
  margin-left: auto;
  color: #888;
  font-size: 11px;
}
.asset-drag-item {
  display: flex;
  gap: 8px;
  padding: 6px;
  border: 1px solid #eee;
  margin-bottom: 4px;
  cursor: grab;
  font-size: 12px;
}
.asset-drag-item.out-of-stock {
  opacity: 0.5;
  cursor: not-allowed;
}
.asset-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.badge-green { color: #27ae60; font-size: 11px; }
.badge-orange { color: #e67e22; font-size: 11px; }
.badge-red { color: #e74c3c; font-size: 11px; }
.badge-gray { color: #999; font-size: 11px; }
.canvas-wrapper {
  overflow: auto;
}
.canvas-wrapper canvas {
  display: block;
  max-width: 100%;
  height: auto;
}
.canvas-wrapper.readonly canvas {
  border: none;
}
.context-menu {
  position: fixed;
  background: #fff;
  border: 2px solid #000;
  z-index: 1000;
  min-width: 120px;
}
.context-item {
  padding: 8px 12px;
  cursor: pointer;
  font-size: 13px;
}
.context-item:hover {
  background: #f5f5f5;
}
.form-group {
  margin-bottom: 0;
}
.form-group label {
  display: block;
  font-size: 11px;
  font-weight: 600;
  margin-bottom: 4px;
}
.field-input {
  width: 100%;
  padding: 6px;
  border: 1px solid #ccc;
  font-size: 13px;
  box-sizing: border-box;
}
.placed-count {
  margin-top: 8px;
}
.shortcuts-hint {
  margin: 0;
  line-height: 1.4;
}
.shake {
  animation: shake 0.4s;
}
@keyframes shake {
  0%, 100% { transform: translateX(0); }
  25% { transform: translateX(-4px); }
  75% { transform: translateX(4px); }
}
</style>
