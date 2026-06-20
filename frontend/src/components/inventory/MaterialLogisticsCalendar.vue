<template>
  <div class="logistics-calendar">
    <div class="cal-panel">
      <div class="cal-toolbar-compact">
        <div class="toolbar-left">
          <div class="nav-cluster">
            <button class="btn-icon" type="button" @click="shiftRange(-rangeSpanDays)">←</button>
            <button class="btn-ghost btn-sm" type="button" @click="goToday">{{ t('admin.events.calendarToday') }}</button>
            <button class="btn-icon" type="button" @click="shiftRange(rangeSpanDays)">→</button>
            <span class="range-badge">{{ rangeLabel }}</span>
            <button type="button" class="btn-ghost btn-sm" :class="{ active: showRangePicker }" @click="showRangePicker = !showRangePicker">📅</button>
          </div>
          <div v-if="showRangePicker" class="inline-range">
            <input v-model="draftFrom" type="date" class="range-input-sm" />
            <span class="range-sep">–</span>
            <input v-model="draftTo" type="date" class="range-input-sm" />
            <button class="btn-primary btn-sm" type="button" @click="applyCustomRange">{{ t('admin.events.calendarApplyRange') }}</button>
          </div>
        </div>
        <div class="toolbar-right">
          <select v-model="selectedAssetId" class="filter-select" @change="loadLogistics">
            <option value="">{{ t('admin.logistics.allMaterials') }}</option>
            <option v-for="a in payload.assets" :key="a.id" :value="String(a.id)">{{ a.name }}</option>
          </select>
          <span v-if="selectedAsset" class="stock-badge">
            {{ t('admin.logistics.totalStock', { count: selectedAsset.total_quantity }) }}
          </span>
        </div>
      </div>
      <div class="cal-toolbar-filters">
        <select v-model="filterFloorId" class="filter-select compact">
          <option value="">{{ t('admin.events.filterAllFloors') }}</option>
          <option v-for="f in payload.floors" :key="f.floor_id" :value="String(f.floor_id)">{{ f.floor_name }}</option>
        </select>
        <input v-model="searchSpace" type="search" class="filter-search compact" :placeholder="t('admin.events.filterSpacePlaceholder')" />
        <label class="toggle-pending">
          <input v-model="includePending" type="checkbox" @change="loadLogistics" />
          {{ t('admin.inventory.calendarIncludePending') }}
        </label>
      </div>
      <div class="cal-legend">
        <span class="legend-item"><span class="legend-swatch swatch-planned" /> {{ t('admin.logistics.planned') }}</span>
        <span class="legend-item"><span class="legend-swatch swatch-deployed" /> {{ t('admin.logistics.deployed') }}</span>
        <span class="legend-item"><span class="legend-swatch swatch-low" /> {{ t('admin.inventory.calendarLow') }}</span>
        <span class="legend-item"><span class="legend-swatch swatch-over" /> {{ t('admin.inventory.calendarOver') }}</span>
      </div>
      <p v-if="rangeError" class="cal-banner cal-banner-error">{{ rangeError }}</p>
      <p v-if="loadError" class="cal-banner cal-banner-error">{{ loadError }}</p>
    </div>

    <div v-if="loading" class="cal-loading">{{ t('common.loading') }}</div>
    <div v-else-if="!visibleFloors.length" class="cal-empty">{{ t('admin.events.calendarNoSpaces') }}</div>

    <div v-else ref="calScrollRef" class="cal-scroll">
      <div class="cal-grid">
        <div class="pool-row">
          <div class="sticky-col pool-label">{{ t('admin.logistics.poolRemaining') }}</div>
          <div v-for="d in viewDays" :key="'pool-' + d.iso" :class="['day-pool', poolClass(d.iso), { today: d.isToday }]">
            <template v-if="selectedAssetId">
              <span class="pool-num">{{ poolFor(d.iso) }}</span>
              <span class="pool-denom">/ {{ selectedAsset?.total_quantity ?? '—' }}</span>
            </template>
            <span v-else class="muted">—</span>
          </div>
        </div>

        <div class="cal-header-row">
          <div class="sticky-col header-slot">{{ t('admin.events.timetableRow') }}</div>
          <div v-for="d in viewDays" :key="d.iso" :class="['day-head', { today: d.isToday }]">
            <div class="day-name">{{ formatDayName(d.iso) }}</div>
            <div class="day-num">{{ d.date }}</div>
          </div>
        </div>

        <template v-for="floor in visibleFloors" :key="floor.floor_id">
          <div class="floor-section-header">
            <div class="sticky-col floor-sticky">
              <button type="button" class="floor-toggle" @click="toggleFloor(floor.floor_id)">
                <span class="toggle-icon">{{ collapsedFloors[floor.floor_id] ? '▶' : '▼' }}</span>
                <strong>{{ floor.floor_name }}</strong>
              </button>
            </div>
            <div v-for="d in viewDays" :key="'fh-' + floor.floor_id + d.iso" class="floor-day-fill" />
          </div>

          <template v-if="!collapsedFloors[floor.floor_id]">
            <template v-for="space in visibleSpaces(floor)" :key="space.space_id">
              <div class="space-section-header">
                <div class="sticky-col space-sticky">
                  <button type="button" class="space-toggle" @click="toggleSpace(space.space_id)">
                    <span class="toggle-icon">{{ collapsedSpaces[space.space_id] ? '▶' : '▼' }}</span>
                    <strong>{{ space.space_name }}</strong>
                  </button>
                </div>
                <div v-for="d in viewDays" :key="'sh-' + space.space_id + d.iso" class="space-day-fill" />
              </div>

              <template v-if="!collapsedSpaces[space.space_id]">
                <div v-for="slot in slotsForSpace(space)" :key="space.space_id + slot.label" class="slot-row">
                  <div class="sticky-col slot-label">
                    <strong>{{ slot.label }}</strong>
                    <span class="slot-time">{{ slot.start_time }}–{{ slot.end_time }}</span>
                  </div>
                  <LogisticsGridCell
                    v-for="d in viewDays"
                    :key="d.iso"
                    :space-id="space.space_id"
                    :date="d.iso"
                    :label="slot.label"
                    :is-today="d.isToday"
                    :lookup="lookupCell"
                    @activate="openCellPopover"
                  />
                </div>
              </template>
            </template>
          </template>
        </template>
      </div>
    </div>

    <div v-if="payload.unassigned?.length && includePending" class="unassigned-section">
      <h3>{{ t('admin.logistics.notYetDeployed') }}</h3>
      <div class="unassigned-list">
        <RouterLink
          v-for="(u, i) in payload.unassigned"
          :key="i"
          :to="`/admin/events/${u.event_id}`"
          class="unassigned-chip"
        >
          <strong>{{ u.event_name }}</strong>
          <span>{{ u.asset_name }} · {{ u.remaining }} {{ t('admin.logistics.remaining') }}</span>
        </RouterLink>
      </div>
    </div>

    <LogisticsCellPopover
      :open="popoverOpen"
      :meta="popoverMeta"
      :events="popoverEvents"
      @close="closePopover"
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, reactive, shallowRef, markRaw } from 'vue'
import { useI18n } from 'vue-i18n'
import axios from 'axios'
import { calendarDays, defaultCalendarRange, shiftIsoDate, daysBetween } from '../../utils/eventDisplay.js'
import LogisticsGridCell from './LogisticsGridCell.vue'
import LogisticsCellPopover from './LogisticsCellPopover.vue'

const MAX_VIEW_DAYS = 31

const props = defineProps({
  dateFrom: { type: String, default: '' },
  dateTo: { type: String, default: '' },
})

const emit = defineEmits(['update:dateFrom', 'update:dateTo'])

const { t, locale } = useI18n()

const EMPTY_CELL = markRaw({
  qty: 0,
  planned: 0,
  cssClass: 'cell-empty',
  clickable: false,
  events: [],
  spaceId: 0,
  date: '',
  label: '',
})

const loading = ref(false)
const loadError = ref('')
const rangeError = ref('')
const payload = shallowRef({ floors: [], assets: [], cells: [], pool_remaining_by_date: [], unassigned: [] })
const filterFloorId = ref('')
const searchSpace = ref('')
const selectedAssetId = ref('')
const includePending = ref(false)
const showRangePicker = ref(false)
const draftFrom = ref('')
const draftTo = ref('')
const popoverOpen = ref(false)
const popoverEvents = ref([])
const popoverMeta = ref('')
const calScrollRef = ref(null)
const collapsedFloors = reactive({})
const collapsedSpaces = reactive({})
let autoPickAsset = false

const viewDays = computed(() => calendarDays(props.dateFrom, props.dateTo))
const rangeSpanDays = computed(() => Math.max(daysBetween(props.dateFrom, props.dateTo), 1))
const rangeLabel = computed(() => (props.dateFrom && props.dateTo ? `${props.dateFrom} — ${props.dateTo}` : ''))

const spaceNameById = computed(() => {
  const m = new Map()
  for (const floor of payload.value.floors || []) {
    for (const space of floor.spaces || []) {
      m.set(space.space_id, space.space_name)
    }
  }
  return m
})

const sparseCellDisplay = computed(() => {
  const m = new Map()
  for (const c of payload.value.cells || []) {
    if (selectedAssetId.value && String(c.asset_id) !== selectedAssetId.value) continue
    const qty = c.quantity || 0
    const planned = c.planned || 0
    if (!qty && !planned) continue
    let cssClass = 'cell-ok'
    if (planned && !qty) cssClass = 'cell-planned'
    else if (c.overdue) cssClass = 'cell-overdue'
    else if (c.remaining < 0) cssClass = 'cell-over'
    else if (c.remaining <= 2) cssClass = 'cell-low'
    m.set(`${c.space_id}|${c.date}|${c.label}`, markRaw({
      qty,
      planned,
      cssClass,
      clickable: true,
      events: (c.events || []).map((ev) => ({
        id: ev.id,
        name: ev.name,
        ref_number: ev.ref_number,
        quantity: ev.quantity,
        status: ev.status,
        overdue: ev.overdue,
      })),
      spaceId: c.space_id,
      date: c.date,
      label: c.label,
    }))
  }
  return m
})

function slotLabelVariants(label) {
  const base = label || 'Full Day'
  const lower = base.toLowerCase()
  if (lower === 'full day' || lower === 'all day') return ['Full Day', 'All day', 'All Day', base]
  return [base, 'Full Day', 'All day']
}

function lookupCell(spaceId, date, label) {
  for (const lb of slotLabelVariants(label)) {
    const hit = sparseCellDisplay.value.get(`${spaceId}|${date}|${lb}`)
    if (hit) return hit
  }
  return EMPTY_CELL
}

const poolMap = computed(() => {
  const m = new Map()
  for (const p of payload.value.pool_remaining_by_date || []) {
    if (selectedAssetId.value && String(p.asset_id) !== selectedAssetId.value) continue
    m.set(`${p.date}|${p.asset_id}`, p)
  }
  return m
})

const selectedAsset = computed(() =>
  payload.value.assets?.find((a) => String(a.id) === selectedAssetId.value) ?? null,
)

const visibleFloors = computed(() => {
  let floors = payload.value.floors || []
  if (filterFloorId.value) floors = floors.filter((f) => String(f.floor_id) === filterFloorId.value)
  return floors
})

function visibleSpaces(floor) {
  let spaces = floor.spaces || []
  const q = searchSpace.value.trim().toLowerCase()
  if (q) spaces = spaces.filter((s) => (s.space_name || '').toLowerCase().includes(q))
  return spaces
}

function orderedSlots(slots) {
  const list = slots?.length ? [...slots] : [{ label: 'Full Day', start_time: '09:00', end_time: '23:00' }]
  const rank = { 'Full Day': 0, 'All day': 0, 'All Day': 0, Morning: 1, Afternoon: 2, Evening: 3 }
  return list.sort((a, b) => (rank[a.label] ?? 99) - (rank[b.label] ?? 99))
}

const slotsBySpaceId = computed(() => {
  const m = new Map()
  for (const floor of payload.value.floors || []) {
    for (const space of floor.spaces || []) {
      m.set(space.space_id, orderedSlots(space.slots))
    }
  }
  return m
})

function slotsForSpace(space) {
  return slotsBySpaceId.value.get(space.space_id) || orderedSlots(space.slots)
}

function formatDayName(iso) {
  try {
    return new Date(iso + 'T12:00:00').toLocaleDateString(locale.value === 'sq' ? 'sq-AL' : 'en-GB', { weekday: 'short' })
  } catch {
    return iso.slice(5)
  }
}

function poolFor(date) {
  if (!selectedAssetId.value) return '—'
  const entry = poolMap.value.get(`${date}|${selectedAssetId.value}`)
  if (entry) return entry.remaining
  return selectedAsset.value?.total_quantity ?? '—'
}

function poolClass(date) {
  const val = poolFor(date)
  if (val === '—') return ''
  const n = Number(val)
  if (Number.isNaN(n)) return ''
  if (n < 0) return 'pool-over'
  if (n <= 2) return 'pool-low'
  return ''
}

function toggleFloor(id) { collapsedFloors[id] = !collapsedFloors[id] }
function toggleSpace(id) { collapsedSpaces[id] = !collapsedSpaces[id] }

function shiftRange(delta) {
  emit('update:dateFrom', shiftIsoDate(props.dateFrom, delta))
  emit('update:dateTo', shiftIsoDate(props.dateTo, delta))
}

function goToday() {
  const r = defaultCalendarRange()
  emit('update:dateFrom', r.from)
  emit('update:dateTo', r.to)
}

function applyCustomRange() {
  rangeError.value = ''
  if (!draftFrom.value || !draftTo.value) {
    rangeError.value = t('admin.events.calendarRangeRequired')
    return
  }
  if (draftFrom.value > draftTo.value) {
    rangeError.value = t('admin.events.calendarRangeInvalid')
    return
  }
  if (daysBetween(draftFrom.value, draftTo.value) > MAX_VIEW_DAYS) {
    rangeError.value = t('admin.events.calendarRangeTooLong', { max: MAX_VIEW_DAYS })
    return
  }
  emit('update:dateFrom', draftFrom.value)
  emit('update:dateTo', draftTo.value)
  showRangePicker.value = false
}

async function loadLogistics() {
  if (!props.dateFrom || !props.dateTo) return
  loading.value = true
  loadError.value = ''
  try {
    const params = { from: props.dateFrom, to: props.dateTo, include_pending: includePending.value ? '1' : '0' }
    if (selectedAssetId.value) params.asset_id = selectedAssetId.value
    const { data } = await axios.get('/api/inventory/logistics', { params })
    payload.value = data?.data || { floors: [], assets: [], cells: [], pool_remaining_by_date: [], unassigned: [] }
    if (!selectedAssetId.value && payload.value.assets?.length && !autoPickAsset) {
      autoPickAsset = true
      selectedAssetId.value = String(payload.value.assets[0].id)
      loading.value = false
      await loadLogistics()
      autoPickAsset = false
      return
    }
    applyCollapseDefaults()
  } catch (e) {
    loadError.value = e.response?.data?.error || e.message
  } finally {
    loading.value = false
  }
}

function applyCollapseDefaults() {
  const spacesWithData = new Set()
  for (const key of sparseCellDisplay.value.keys()) {
    spacesWithData.add(Number(key.split('|')[0]))
  }
  for (const floor of payload.value.floors || []) {
    if (collapsedFloors[floor.floor_id] === undefined) {
      collapsedFloors[floor.floor_id] = false
    }
    for (const space of floor.spaces || []) {
      if (spacesWithData.has(space.space_id)) {
        collapsedSpaces[space.space_id] = false
      } else if (collapsedSpaces[space.space_id] === undefined) {
        collapsedSpaces[space.space_id] = true
      }
    }
  }
}

function openCellPopover(cell) {
  if (!selectedAssetId.value || !cell?.clickable) return
  const spaceName = spaceNameById.value.get(cell.spaceId) || ''
  const total = (cell.qty || 0) + (cell.planned || 0)
  popoverMeta.value = [spaceName, cell.date, cell.label, selectedAsset.value?.name, `×${total}`].filter(Boolean).join(' · ')
  popoverEvents.value = cell.events?.length ? cell.events : []
  popoverOpen.value = true

  if (!popoverEvents.value.length) {
    axios.get('/api/inventory/logistics/cell', {
      params: { space_id: cell.spaceId, date: cell.date, label: cell.label, asset_id: selectedAssetId.value },
    }).then(({ data }) => {
      popoverEvents.value = data?.data ?? []
    }).catch(() => {})
  }
}

function closePopover() {
  popoverOpen.value = false
  popoverEvents.value = []
  popoverMeta.value = ''
}

watch([() => props.dateFrom, () => props.dateTo], loadLogistics)
onMounted(() => {
  draftFrom.value = props.dateFrom
  draftTo.value = props.dateTo
  loadLogistics()
})

defineExpose({ loadLogistics })
</script>

<style scoped>
.logistics-calendar { margin-top: 0; }

.cal-panel {
  border: 2px solid var(--color-black);
  background: var(--color-white);
  margin-bottom: 12px;
  box-shadow: 4px 4px 0 var(--color-orange);
}

.cal-toolbar-compact,
.cal-toolbar-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
  padding: 12px 14px;
  border-bottom: 1px solid var(--color-gray-300);
}

.cal-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  padding: 8px 14px 12px;
  border-bottom: 1px solid var(--color-gray-300);
  background: var(--color-gray-100);
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  font-weight: 700;
  color: var(--color-black);
}

.legend-swatch {
  width: 14px;
  height: 14px;
  border: 2px solid var(--color-black);
  flex-shrink: 0;
}

.swatch-planned { background: var(--color-yellow); border-style: dashed; }
.swatch-deployed { background: var(--color-green); }
.swatch-low { background: var(--color-yellow); }
.swatch-over { background: #ffe5ea; border-color: var(--color-red); }

.toolbar-left { display: flex; flex-direction: column; gap: 8px; }
.toolbar-right { margin-left: auto; display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.nav-cluster { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.btn-icon {
  width: 32px; height: 32px;
  border: 2px solid var(--color-black);
  background: var(--color-white);
  cursor: pointer; font-weight: 800;
}
.btn-icon:hover { background: var(--color-orange-light); }
.range-badge {
  font-size: 12px; font-weight: 800;
  padding: 5px 12px;
  background: var(--color-black);
  color: var(--color-white);
  border: 2px solid var(--color-black);
}
.inline-range { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.range-input-sm { padding: 6px 8px; font-size: 12px; border: 2px solid var(--color-black); font-family: inherit; }
.filter-select, .filter-search {
  padding: 7px 10px;
  border: 2px solid var(--color-black);
  font-size: 13px;
  background: var(--color-white);
  font-family: inherit;
}
.filter-search.compact { min-width: 160px; }
.toggle-pending { font-size: 12px; font-weight: 700; display: flex; align-items: center; gap: 6px; }
.cal-banner { padding: 8px 14px; font-size: 12px; font-weight: 600; }
.cal-banner-error { color: var(--color-red); background: #fff5f7; }
.cal-loading, .cal-empty { padding: 40px; text-align: center; color: var(--color-muted); font-weight: 600; }

.cal-scroll {
  overflow: auto;
  max-height: calc(100vh - 320px);
  border: 2px solid var(--color-black);
  background: var(--color-white);
}

.cal-grid { min-width: 900px; }

.sticky-col {
  width: 148px;
  min-width: 148px;
  max-width: 148px;
  padding: 8px 10px;
  border-right: 1px solid var(--color-gray-300);
  background: var(--color-gray-100);
  position: sticky;
  left: 0;
  z-index: 3;
  text-align: left;
  flex-shrink: 0;
}

.pool-row,
.cal-header-row,
.floor-section-header,
.space-section-header,
.slot-row {
  display: flex;
  border-bottom: 1px solid var(--color-gray-300);
}

.pool-row {
  background: var(--color-orange-light);
  border-bottom: 2px solid var(--color-black);
}

.pool-label {
  font-size: 10px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  z-index: 5;
  background: var(--color-orange-light);
}

.day-pool,
.day-head,
.floor-day-fill,
.space-day-fill {
  flex: 1;
  min-width: 72px;
  box-sizing: border-box;
  border-right: 1px solid var(--color-gray-300);
}

.day-pool {
  padding: 8px 4px;
  text-align: center;
  font-weight: 800;
  font-size: 13px;
  background: var(--color-orange-light);
}

.day-pool.today {
  background: var(--color-orange);
  color: var(--color-black);
}

.day-pool.pool-over .pool-num { color: var(--color-red); }
.day-pool.pool-low .pool-num { color: var(--color-black); }

.cal-header-row {
  position: sticky;
  top: 0;
  z-index: 6;
  background: var(--color-black);
}

.header-slot {
  background: var(--color-black);
  color: var(--color-white);
  font-weight: 700;
  font-size: 11px;
  z-index: 7;
}

.day-head {
  padding: 6px 4px;
  text-align: center;
  background: var(--color-black);
  color: var(--color-white);
  border-right: 1px solid var(--color-gray-900);
}

.day-head.today {
  background: var(--color-orange);
  color: var(--color-black);
}

.day-name { font-size: 10px; font-weight: 700; opacity: 0.85; }
.day-num { font-size: 14px; font-weight: 800; }

.floor-section-header {
  background: var(--color-black);
  color: var(--color-white);
}

.floor-sticky {
  background: var(--color-black);
  color: var(--color-white);
  z-index: 4;
  border-right: 1px solid var(--color-gray-900);
}

.floor-day-fill {
  background: var(--color-black);
  border-right: 1px solid var(--color-gray-900);
}

.floor-toggle,
.space-toggle {
  display: flex;
  align-items: center;
  gap: 8px;
  background: none;
  border: none;
  cursor: pointer;
  text-align: left;
  font-family: inherit;
  width: 100%;
  color: inherit;
  padding: 0;
  font-size: 13px;
}

.space-section-header {
  background: var(--color-gray-100);
}

.space-sticky {
  background: var(--color-gray-100);
  z-index: 4;
}

.space-day-fill {
  background: var(--color-gray-100);
}

.space-toggle { font-size: 12px; font-weight: 700; }

.toggle-icon { font-size: 9px; width: 12px; flex-shrink: 0; }

.slot-label {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 11px;
  padding-left: 16px;
  z-index: 3;
}

.slot-time { font-size: 10px; color: var(--color-muted); font-weight: 600; }
.slot-row { align-items: stretch; background: var(--color-white); }

.stock-badge {
  font-size: 12px;
  font-weight: 800;
  padding: 6px 12px;
  background: var(--color-yellow);
  border: 2px solid var(--color-black);
  white-space: nowrap;
}

.pool-num { font-weight: 800; font-size: 15px; }
.pool-denom { display: block; font-size: 10px; color: var(--color-muted); font-weight: 600; margin-top: 1px; }

.unassigned-section {
  margin-top: 16px;
  padding: 14px;
  border: 2px solid var(--color-black);
  background: var(--color-white);
  box-shadow: 4px 4px 0 var(--color-orange);
}

.unassigned-section h3 { font-size: 14px; margin: 0 0 10px; font-weight: 800; }
.unassigned-list { display: flex; flex-direction: column; gap: 6px; }

.unassigned-chip {
  font-size: 12px;
  padding: 10px 12px;
  border: 2px solid var(--color-black);
  background: var(--color-orange-light);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 3px;
  text-decoration: none;
  color: inherit;
  font-weight: 600;
}

.unassigned-chip:hover {
  background: var(--color-orange);
  transform: translate(-1px, -1px);
  box-shadow: 3px 3px 0 var(--color-black);
}

.muted { color: var(--color-muted); font-size: 11px; }
</style>
