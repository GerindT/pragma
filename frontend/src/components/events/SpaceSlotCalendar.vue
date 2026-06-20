<template>
  <div class="slot-calendar">
    <div class="cal-panel">
      <!-- Compact toolbar -->
      <div class="cal-toolbar-compact">
        <div class="toolbar-left">
          <div class="nav-cluster">
            <button class="btn-icon" type="button" :title="t('admin.events.prevWeek')" @click="shiftRange(-rangeSpanDays)">←</button>
            <button class="btn-ghost btn-sm" type="button" @click="goToday">{{ t('admin.events.calendarToday') }}</button>
            <button class="btn-icon" type="button" :title="t('admin.events.nextWeek')" @click="shiftRange(rangeSpanDays)">→</button>
            <span class="range-badge">{{ rangeLabel }}</span>
            <button
              type="button"
              class="btn-ghost btn-sm icon-btn"
              :class="{ active: showRangePicker }"
              :title="t('admin.events.calendarCustomRange')"
              @click="showRangePicker = !showRangePicker"
            >📅</button>
          </div>
          <div v-if="showRangePicker" class="inline-range">
            <input v-model="draftFrom" type="date" class="range-input-sm" />
            <span class="range-sep">–</span>
            <input v-model="draftTo" type="date" class="range-input-sm" />
            <button class="btn-primary btn-sm" type="button" @click="applyCustomRange">{{ t('admin.events.calendarApplyRange') }}</button>
          </div>
        </div>
        <div class="toolbar-right">
          <div class="export-split">
            <button class="btn-ghost btn-sm" type="button" :disabled="exporting" @click="exportCalendar('pdf')">PDF</button>
            <button class="btn-ghost btn-sm" type="button" :disabled="exporting" @click="exportCalendar('excel')">Excel</button>
          </div>
        </div>
      </div>

      <div class="cal-toolbar-filters">
        <div class="event-search-wrap">
          <span class="search-icon">⌕</span>
          <input
            v-model="eventSearch"
            type="search"
            class="event-search-input"
            :placeholder="t('admin.events.searchPlaceholder')"
            @keydown.enter.prevent="onEventSearchSubmit"
          />
          <div v-if="searchMatches.length && eventSearch.trim()" class="search-dropdown">
            <button
              v-for="ev in searchMatches.slice(0, 8)"
              :key="ev.id"
              type="button"
              class="search-hit"
              @click="jumpToEvent(ev)"
            >
              <strong>{{ ev.name }}</strong>
              <span>{{ ev.ref_number }} · {{ eventFirstDate(ev) || '—' }}</span>
            </button>
          </div>
        </div>
        <select v-model="filterFloorId" class="filter-select compact">
          <option value="">{{ t('admin.events.filterAllFloors') }}</option>
          <option v-for="f in calendar.floors" :key="f.floor_id" :value="String(f.floor_id)">
            {{ f.floor_name }}
          </option>
        </select>
        <input
          v-model="searchSpace"
          type="search"
          class="filter-search compact"
          :placeholder="t('admin.events.filterSpacePlaceholder')"
        />
        <div class="legend-chips inline">
          <button
            v-for="item in statusFilterOptions"
            :key="item.key"
            type="button"
            :class="['legend-chip', item.swatchClass, { active: statusFilters[item.key], inactive: !statusFilters[item.key] }]"
            @click="toggleStatusFilter(item.key)"
          >
            <i class="swatch" :class="item.swatchClass" />
            {{ item.label }}
          </button>
        </div>
      </div>

      <p v-if="searchJumpMsg" class="cal-banner cal-banner-info">{{ searchJumpMsg }}</p>
      <p v-if="loadError" class="cal-banner cal-banner-error">{{ loadError }}</p>
      <p v-if="rangeError" class="cal-banner cal-banner-error">{{ rangeError }}</p>
      <div v-if="pinned" class="cal-banner cal-banner-pin">
        <span>{{ pinLabel }}</span>
        <button type="button" class="link-btn" @click="clearPin">{{ t('admin.events.calendarClearPin') }}</button>
      </div>
    </div>

    <div v-if="loading" class="cal-loading">{{ t('common.loading') }}</div>

    <div v-else-if="!visibleFloors.length" class="cal-empty">
      {{ t('admin.events.calendarNoSpaces') }}
    </div>

    <div
      v-else
      ref="calScrollRef"
      class="cal-scroll"
      @mouseover="onGridMouseOver"
      @mouseleave="clearGridHighlight"
    >
      <div class="cal-grid">
        <div class="cal-header-row">
          <div class="sticky-col header-slot">{{ t('admin.events.timetableRow') }}</div>
          <button
            v-for="d in viewDays"
            :key="d.iso"
            type="button"
            :class="['day-head', { today: d.isToday, 'search-day': isSearchDay(d.iso) }]"
            :data-date="d.iso"
            @click="togglePinCol(d.iso)"
          >
            <div class="day-name">{{ formatDayName(d.iso) }}</div>
            <div class="day-num">{{ d.date }}</div>
          </button>
        </div>

        <template v-for="floor in visibleFloors" :key="floor.floor_id">
          <div class="floor-section-header">
            <div class="sticky-col floor-sticky">
              <button type="button" class="floor-toggle" @click="toggleFloor(floor.floor_id)">
                <span class="toggle-icon">{{ isFloorCollapsed(floor.floor_id) ? '▶' : '▼' }}</span>
                <strong>{{ floor.floor_name }}</strong>
                <span class="muted">{{ floor.spaces.length }} {{ t('admin.events.spacesCount') }}</span>
              </button>
            </div>
            <div
              v-for="d in viewDays"
              :key="'floor-' + floor.floor_id + '-' + d.iso"
              class="floor-day-fill"
              aria-hidden="true"
            />
          </div>

          <template v-if="!isFloorCollapsed(floor.floor_id)">
            <template v-for="space in visibleSpaces(floor)" :key="space.space_id">
              <div class="space-section-header">
                <div class="sticky-col space-sticky">
                  <button type="button" class="space-toggle" @click="toggleSpace(space.space_id)">
                    <span class="toggle-icon">{{ isSpaceCollapsed(space.space_id) ? '▶' : '▼' }}</span>
                    <strong>{{ space.space_name }}</strong>
                    <span class="muted">{{ t('admin.events.roomCap', { capacity: space.capacity }) }}</span>
                    <span v-if="spaceBookingCount(space.space_id)" class="booking-count">
                      {{ spaceBookingCount(space.space_id) }} {{ t('admin.events.calendarBookings') }}
                    </span>
                    <span class="slot-count muted">{{ space.slots.length }} {{ t('admin.events.timetableSlots') }}</span>
                  </button>
                </div>
                <div
                  v-for="d in viewDays"
                  :key="'space-' + space.space_id + '-' + d.iso"
                  class="space-day-fill"
                  aria-hidden="true"
                />
              </div>

              <template v-if="!isSpaceCollapsed(space.space_id)">
                <div
                  v-for="slot in orderedSlots(space.slots)"
                  :key="space.space_id + slot.label"
                  class="slot-row"
                >
                  <button
                    type="button"
                    class="sticky-col slot-label"
                    :data-row="rowKey(space.space_id, slot.label)"
                    @click="togglePinRow(space.space_id, slot.label)"
                  >
                    <strong>{{ slot.label }}</strong>
                    <span class="slot-time">{{ slot.start_time }}–{{ slot.end_time }}</span>
                  </button>
                  <div
                    v-for="d in viewDays"
                    :key="d.iso"
                    :class="['cal-cell', {
                      today: d.isToday,
                      conflict: isConflict(space.space_id, d.iso, slot.label),
                      'search-day-col': isSearchDay(d.iso),
                    }]"
                    :data-date="d.iso"
                    :data-row="rowKey(space.space_id, slot.label)"
                    :title="cellTitle(space.space_id, d.iso, slot.label, slot)"
                    @click="togglePinCell(space.space_id, d.iso, slot.label)"
                  >
                    <template v-if="cellBlocks(space.space_id, d.iso, slot.label).length">
                      <div
                        v-for="b in cellBlocks(space.space_id, d.iso, slot.label)"
                        :key="b.event_id + b.label"
                        :data-event-id="b.event_id"
                        :data-event-date="b.date"
                        :class="['event-cell', blockStatusClass(b.status), { 'search-highlight': isSearchHit(b) }]"
                        @click.stop="$emit('open-event', b.event_id)"
                      >
                        <div v-if="isConflict(space.space_id, d.iso, slot.label)" class="conflict-flag">
                          ⚠ {{ t('admin.events.calendarConflict') }}
                        </div>
                        <div class="cell-name">{{ b.event_name }}</div>
                        <div v-if="b.ref_number" class="cell-ref">{{ b.ref_number }}</div>
                        <div v-if="b.client_name" class="cell-client">{{ b.client_name }}</div>
                        <div class="cell-status">{{ b.status_label || b.status }}</div>
                      </div>
                    </template>
                    <div v-else class="cell-free">{{ t('admin.events.calendarFree') }}</div>
                  </div>
                </div>
              </template>
            </template>
          </template>
        </template>
      </div>
    </div>

    <div v-if="visibleUnassigned.length" ref="unassignedRef" class="unassigned-section">
      <h3>{{ t('admin.events.calendarUnassigned') }}</h3>
      <p class="muted">{{ t('admin.events.calendarUnassignedHint') }}</p>
      <div class="unassigned-list">
        <button
          v-for="u in visibleUnassigned"
          :key="u.event_id + u.date + u.label"
          type="button"
          :data-event-id="u.event_id"
          :data-event-date="u.date"
          :class="['unassigned-chip', { 'search-highlight': isSearchHitUnassigned(u) }]"
          @click="$emit('open-event', u.event_id)"
        >
          <strong>{{ u.event_name }}</strong>
          <span>{{ u.ref_number }}</span>
          <span>{{ u.date }} · {{ u.label }} ({{ u.start_time }}–{{ u.end_time }})</span>
          <span class="badge badge-low">{{ u.status_label || u.status }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, reactive, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import axios from 'axios'
import { useEventStore } from '../../stores/events'
import {
  blockStatusClass,
  calendarStatusGroup,
  calendarDays,
  defaultCalendarRange,
  mondayWeekContaining,
  shiftIsoDate,
  daysBetween,
  eventFirstDate,
  matchesEventSearch,
} from '../../utils/eventDisplay.js'
import { localizedAdminStatus } from '../../utils/tracking.js'

const MAX_VIEW_DAYS = 31

const STATUS_FILTER_KEYS = ['inquiry', 'review', 'confirmed', 'in_progress']

const props = defineProps({
  dateFrom: { type: String, default: '' },
  dateTo: { type: String, default: '' },
})

const emit = defineEmits(['update:dateFrom', 'update:dateTo', 'open-event'])

const { t, locale } = useI18n()
const route = useRoute()
const eventStore = useEventStore()

const loading = ref(false)
const exporting = ref(false)
const loadError = ref('')
const calendar = ref({ floors: [], spaces: [], blocks: [], unassigned: [] })
const collapsedFloors = reactive({})
const collapsedSpaces = reactive({})
const filterFloorId = ref('')
const searchSpace = ref('')
const eventSearch = ref('')
const searchJumpMsg = ref('')
const rangeError = ref('')
const draftFrom = ref('')
const draftTo = ref('')
const calScrollRef = ref(null)
const unassignedRef = ref(null)
const showRangePicker = ref(false)
const pendingScrollEventId = ref(null)
const searchTargetDate = ref('')
const highlightEventId = ref(null)
const pinned = ref(null)

/** Imperative hover state — avoids Vue re-renders on mousemove. */
let hlCol = ''
let hlRow = ''
let hlCellEl = null
const statusFilters = reactive({
  inquiry: true,
  review: true,
  confirmed: true,
  in_progress: true,
})

const statusFilterOptions = computed(() => [
  { key: 'inquiry', label: localizedAdminStatus(t, 'inquiry'), swatchClass: 'block-draft' },
  { key: 'review', label: localizedAdminStatus(t, 'review'), swatchClass: 'block-pending' },
  { key: 'confirmed', label: localizedAdminStatus(t, 'confirmed'), swatchClass: 'block-confirmed' },
  { key: 'in_progress', label: localizedAdminStatus(t, 'in_progress'), swatchClass: 'block-in_progress' },
])

const viewDays = computed(() => calendarDays(props.dateFrom, props.dateTo))

const rangeSpanDays = computed(() => Math.max(daysBetween(props.dateFrom, props.dateTo), 1))

const rangeLabel = computed(() => {
  if (!props.dateFrom || !props.dateTo) return ''
  return `${props.dateFrom} — ${props.dateTo}`
})

const searchMatches = computed(() => {
  const q = eventSearch.value.trim()
  if (!q) return []
  return eventStore.items.filter((e) => matchesEventSearch(e, q))
})

function rowKey(spaceId, slotLabel) {
  return `${spaceId}|${slotLabel}`
}

function sameHighlight(a, b) {
  if (!a || !b) return false
  if (a.kind !== b.kind) return false
  if (a.kind === 'col') return a.date === b.date
  if (a.kind === 'row') return a.spaceId === b.spaceId && a.slotLabel === b.slotLabel
  if (a.kind === 'cell') {
    return a.spaceId === b.spaceId && a.date === b.date && a.slotLabel === b.slotLabel
  }
  return false
}

function clearPinClasses() {
  calScrollRef.value?.querySelectorAll('.is-pin-col, .is-pin-row, .is-pin-cell').forEach((el) => {
    el.classList.remove('is-pin-col', 'is-pin-row', 'is-pin-cell')
  })
}

function applyPinClasses(entry) {
  clearPinClasses()
  const root = calScrollRef.value
  if (!root || !entry) return

  if (entry.kind === 'col') {
    root.querySelectorAll(`[data-date="${CSS.escape(entry.date)}"]`).forEach((el) => el.classList.add('is-pin-col'))
  } else if (entry.kind === 'row') {
    const rk = rowKey(entry.spaceId, entry.slotLabel)
    root.querySelectorAll(`[data-row="${CSS.escape(rk)}"]`).forEach((el) => el.classList.add('is-pin-row'))
  } else if (entry.kind === 'cell') {
    const rk = rowKey(entry.spaceId, entry.slotLabel)
    root.querySelectorAll(`[data-date="${CSS.escape(entry.date)}"]`).forEach((el) => el.classList.add('is-pin-col'))
    root.querySelectorAll(`[data-row="${CSS.escape(rk)}"]`).forEach((el) => el.classList.add('is-pin-row'))
    root.querySelectorAll(`[data-date="${CSS.escape(entry.date)}"][data-row="${CSS.escape(rk)}"]`).forEach((el) => el.classList.add('is-pin-cell'))
  }
}

function clearPin() {
  pinned.value = null
  clearPinClasses()
}

function onGridMouseOver(e) {
  const el = e.target.closest('.cal-cell, .day-head, .slot-label')
  if (!el || !calScrollRef.value?.contains(el)) return

  const col = el.dataset.date || ''
  const row = el.dataset.row || ''
  const cellEl = el.classList.contains('cal-cell') ? el : null

  if (col === hlCol && row === hlRow && cellEl === hlCellEl) return

  const root = calScrollRef.value

  if (col !== hlCol) {
    if (hlCol) {
      root.querySelectorAll(`[data-date="${CSS.escape(hlCol)}"].is-hl-col`).forEach((n) => n.classList.remove('is-hl-col'))
    }
    if (col) {
      root.querySelectorAll(`[data-date="${CSS.escape(col)}"]`).forEach((n) => n.classList.add('is-hl-col'))
    }
    hlCol = col
  }

  if (row !== hlRow) {
    if (hlRow) {
      root.querySelectorAll(`[data-row="${CSS.escape(hlRow)}"].is-hl-row`).forEach((n) => n.classList.remove('is-hl-row'))
    }
    if (row) {
      root.querySelectorAll(`[data-row="${CSS.escape(row)}"]`).forEach((n) => n.classList.add('is-hl-row'))
    }
    hlRow = row
  }

  if (cellEl !== hlCellEl) {
    hlCellEl?.classList.remove('is-hl-cell')
    cellEl?.classList.add('is-hl-cell')
    hlCellEl = cellEl
  }
}

function clearGridHighlight() {
  const root = calScrollRef.value
  if (root) {
    root.querySelectorAll('.is-hl-col, .is-hl-row').forEach((n) => n.classList.remove('is-hl-col', 'is-hl-row'))
  }
  hlCellEl?.classList.remove('is-hl-cell')
  hlCol = ''
  hlRow = ''
  hlCellEl = null
}

function setPin(entry) {
  pinned.value = entry
  nextTick(() => applyPinClasses(entry))
}

function togglePinCol(date) {
  const entry = { kind: 'col', date }
  if (sameHighlight(pinned.value, entry)) clearPin()
  else setPin(entry)
}

function togglePinRow(spaceId, slotLabel) {
  const entry = { kind: 'row', spaceId, slotLabel }
  if (sameHighlight(pinned.value, entry)) clearPin()
  else setPin(entry)
}

function togglePinCell(spaceId, date, slotLabel) {
  const entry = { kind: 'cell', spaceId, date, slotLabel }
  if (sameHighlight(pinned.value, entry)) clearPin()
  else setPin(entry)
}

const pinLabel = computed(() => {
  const p = pinned.value
  if (!p) return ''
  if (p.kind === 'col') return t('admin.events.calendarPinCol', { date: p.date })
  if (p.kind === 'row') return t('admin.events.calendarPinRow', { slot: p.slotLabel })
  if (p.kind === 'cell') return t('admin.events.calendarPinCell', { date: p.date, slot: p.slotLabel })
  return ''
})

function syncDraftRange() {
  draftFrom.value = props.dateFrom
  draftTo.value = props.dateTo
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
  const span = daysBetween(draftFrom.value, draftTo.value)
  if (span > MAX_VIEW_DAYS) {
    rangeError.value = t('admin.events.calendarRangeTooLong', { max: MAX_VIEW_DAYS })
    return
  }
  emit('update:dateFrom', draftFrom.value)
  emit('update:dateTo', draftTo.value)
}

function shiftRange(delta) {
  if (!props.dateFrom || !props.dateTo) return
  emit('update:dateFrom', shiftIsoDate(props.dateFrom, delta))
  emit('update:dateTo', shiftIsoDate(props.dateTo, delta))
}

function goToday() {
  const range = defaultCalendarRange()
  emit('update:dateFrom', range.from)
  emit('update:dateTo', range.to)
  searchJumpMsg.value = ''
}

function findBlockForEvent(eventId) {
  const blocks = (calendar.value.blocks || []).filter((b) => b.event_id === eventId)
  if (blocks.length) {
    const sorted = [...blocks].sort((a, b) => a.date.localeCompare(b.date))
    return { type: 'block', ...sorted[0] }
  }
  const unassigned = (calendar.value.unassigned || []).find((u) => u.event_id === eventId)
  if (unassigned) return { type: 'unassigned', ...unassigned }
  return null
}

function ensureEventSectionsVisible(hit) {
  if (hit.type !== 'block') return
  for (const floor of calendar.value.floors || []) {
    for (const space of floor.spaces || []) {
      if (space.space_id === hit.space_id) {
        collapsedFloors[floor.floor_id] = false
        collapsedSpaces[space.space_id] = false
        return
      }
    }
  }
  for (const space of calendar.value.spaces || []) {
    if (space.space_id === hit.space_id) {
      collapsedSpaces[space.space_id] = false
    }
  }
}

function isSearchDay(iso) {
  return searchTargetDate.value && searchTargetDate.value === iso
}

async function scrollToEvent(eventId) {
  const hit = findBlockForEvent(eventId)
  if (!hit) return

  if (hit.type === 'block') {
    ensureEventSectionsVisible(hit)
    searchTargetDate.value = hit.date
    if (hit.space_id && hit.label && hit.date) {
      setPin({ kind: 'cell', spaceId: hit.space_id, date: hit.date, slotLabel: hit.label })
    }
  } else {
    searchTargetDate.value = hit.date
  }

  await nextTick()

  const scrollRoot = calScrollRef.value
  const selector = hit.date
    ? `[data-event-id="${eventId}"][data-event-date="${hit.date}"]`
    : `[data-event-id="${eventId}"]`
  const el = scrollRoot?.querySelector(selector) || document.querySelector(selector)

  if (hit.type === 'unassigned' && !el && unassignedRef.value) {
    unassignedRef.value.scrollIntoView({ behavior: 'smooth', block: 'nearest' })
    return
  }

  if (el && scrollRoot) {
    const rootRect = scrollRoot.getBoundingClientRect()
    const elRect = el.getBoundingClientRect()
    const top = scrollRoot.scrollTop + (elRect.top - rootRect.top) - rootRect.height / 2 + elRect.height / 2
    const left = scrollRoot.scrollLeft + (elRect.left - rootRect.left) - rootRect.width / 2 + elRect.width / 2
    scrollRoot.scrollTo({ top: Math.max(0, top), left: Math.max(0, left), behavior: 'smooth' })
    el.scrollIntoView({ behavior: 'smooth', block: 'nearest', inline: 'nearest' })
  } else if (el) {
    el.scrollIntoView({ behavior: 'smooth', block: 'center', inline: 'center' })
  }

  // Brief pulse animation reset
  setTimeout(() => {
    if (highlightEventId.value === eventId) {
      /* keep highlight */
    }
  }, 2000)
}

function queueScrollToEvent(eventId, dateIso) {
  pendingScrollEventId.value = eventId
  searchTargetDate.value = dateIso || ''
}
async function jumpToEvent(ev) {
  let full = eventStore.items.find((e) => e.id === ev.id) || ev
  if (!eventFirstDate(full)) {
    const fetched = await eventStore.fetchOne(ev.id, true)
    if (fetched) full = fetched
  }
  const iso = eventFirstDate(full)
  if (!iso) {
    searchJumpMsg.value = t('admin.events.searchNoDate', { name: full.name })
    return
  }
  highlightEventId.value = full.id
  searchJumpMsg.value = t('admin.events.searchJumped', { name: full.name, date: iso })
  eventSearch.value = full.ref_number || full.name
  queueScrollToEvent(full.id, iso)

  const range = mondayWeekContaining(iso)
  const rangeChanged = props.dateFrom !== range.from || props.dateTo !== range.to
  if (rangeChanged) {
    emit('update:dateFrom', range.from)
    emit('update:dateTo', range.to)
    // scroll happens after load via pendingScrollEventId watch
  } else {
    await loadCalendar()
    await nextTick()
    await scrollToEvent(full.id)
    pendingScrollEventId.value = null
  }
}

function onEventSearchSubmit() {
  const matches = searchMatches.value
  if (!matches.length) {
    searchJumpMsg.value = t('admin.events.searchNoResults')
    highlightEventId.value = null
    return
  }
  jumpToEvent(matches[0])
}

function isSearchHit(block) {
  const q = eventSearch.value.trim()
  if (!q) return highlightEventId.value === block.event_id
  if (highlightEventId.value === block.event_id) return true
  return (
    (block.event_name || '').toLowerCase().includes(q.toLowerCase()) ||
    (block.ref_number || '').toLowerCase().includes(q.toLowerCase()) ||
    (block.client_name || '').toLowerCase().includes(q.toLowerCase())
  )
}

function isSearchHitUnassigned(u) {
  const q = eventSearch.value.trim()
  if (!q) return highlightEventId.value === u.event_id
  if (highlightEventId.value === u.event_id) return true
  return (
    (u.event_name || '').toLowerCase().includes(q.toLowerCase()) ||
    (u.ref_number || '').toLowerCase().includes(q.toLowerCase()) ||
    (u.client_name || '').toLowerCase().includes(q.toLowerCase())
  )
}

async function exportCalendar(format) {
  const from = draftFrom.value || props.dateFrom
  const to = draftTo.value || props.dateTo
  if (!from || !to) return
  if (from > to) {
    alert(t('admin.events.calendarRangeInvalid'))
    return
  }
  if (daysBetween(from, to) > 93) {
    alert(t('admin.events.calendarExportTooLong'))
    return
  }
  exporting.value = true
  const path = format === 'excel'
    ? '/api/availability/calendar/export/excel'
    : '/api/availability/calendar/export/pdf'
  const ext = format === 'excel' ? 'xlsx' : 'pdf'
  try {
    const resp = await axios.get(path, {
      params: { from, to },
      responseType: 'blob',
    })
    const url = window.URL.createObjectURL(new Blob([resp.data]))
    const a = document.createElement('a')
    a.href = url
    a.download = `calendar_${from}_${to}.${ext}`
    document.body.appendChild(a)
    a.click()
    a.remove()
    window.URL.revokeObjectURL(url)
  } catch (e) {
    alert(t('common.exportFailed', { error: e.response?.data?.error || e.message }))
  } finally {
    exporting.value = false
  }
}

function toggleStatusFilter(key) {
  statusFilters[key] = !statusFilters[key]
}

function matchesStatusFilter(block) {
  const anyOn = STATUS_FILTER_KEYS.some((k) => statusFilters[k])
  if (!anyOn) return true
  return !!statusFilters[calendarStatusGroup(block)]
}

const filteredBlocks = computed(() =>
  (calendar.value.blocks || []).filter((b) => matchesStatusFilter(b)),
)

const visibleUnassigned = computed(() =>
  (calendar.value.unassigned || []).filter((u) => matchesStatusFilter(u)),
)

const visibleFloors = computed(() => {
  let floors = calendar.value.floors || []
  if (!floors.length && calendar.value.spaces?.length) {
    floors = [{ floor_id: 0, floor_name: t('admin.events.defaultFloor'), level: 0, spaces: calendar.value.spaces }]
  }
  if (filterFloorId.value) {
    floors = floors.filter((f) => String(f.floor_id) === filterFloorId.value)
  }
  return floors
})

function visibleSpaces(floor) {
  let spaces = floor.spaces || []
  const q = searchSpace.value.trim().toLowerCase()
  if (q) {
    spaces = spaces.filter((s) => (s.space_name || '').toLowerCase().includes(q))
  }
  return spaces
}

function formatDayName(iso) {
  try {
    return new Date(iso + 'T12:00:00').toLocaleDateString(locale.value === 'sq' ? 'sq-AL' : 'en-GB', { weekday: 'short' })
  } catch {
    return iso.slice(5)
  }
}

function orderedSlots(slots) {
  const rank = { 'Full Day': 0, Morning: 1, Afternoon: 2, Evening: 3 }
  return [...(slots || [])].sort((a, b) => (rank[a.label] ?? 99) - (rank[b.label] ?? 99))
}

function blocksForCell(spaceId, date, label, map) {
  const direct = map[blockKey(spaceId, date, label)] || []
  if (direct.length || label === 'Full Day') return direct
  // Full-day bookings occupy the whole day — show them on every slot row
  return map[blockKey(spaceId, date, 'Full Day')] || []
}

function spaceBookingCount(spaceId) {
  const ids = new Set()
  for (const b of calendar.value.blocks || []) {
    if (b.space_id === spaceId) ids.add(b.event_id)
  }
  return ids.size
}

function expandAllSections() {
  for (const floor of calendar.value.floors || []) {
    collapsedFloors[floor.floor_id] = false
    for (const space of floor.spaces || []) {
      collapsedSpaces[space.space_id] = false
    }
  }
}

const blocksByCell = computed(() => {
  const map = {}
  for (const b of filteredBlocks.value) {
    const key = blockKey(b.space_id, b.date, b.label)
    if (!map[key]) map[key] = []
    map[key].push(b)
  }
  return map
})

const allBlocksByCell = computed(() => {
  const map = {}
  for (const b of calendar.value.blocks || []) {
    const key = blockKey(b.space_id, b.date, b.label)
    if (!map[key]) map[key] = []
    map[key].push(b)
  }
  return map
})

function blockKey(spaceId, date, label) {
  return `${spaceId}|${date}|${label}`
}

function cellBlocks(spaceId, date, label) {
  return blocksForCell(spaceId, date, label, blocksByCell.value)
}

function allCellBlocks(spaceId, date, label) {
  return blocksForCell(spaceId, date, label, allBlocksByCell.value)
}

function isConflict(spaceId, date, label) {
  const blocks = allCellBlocks(spaceId, date, label)
  const ids = new Set(blocks.map((b) => b.event_id))
  return ids.size > 1
}

function cellTitle(spaceId, date, label, slot) {
  const blocks = cellBlocks(spaceId, date, label)
  const time = slot ? `${slot.start_time}–${slot.end_time}` : ''
  if (!blocks.length) return `${label} · ${time} · ${date}`
  return blocks.map((b) => `${b.event_name} (${b.ref_number}) ${b.client_name}`).join('\n')
}

function toggleFloor(id) {
  collapsedFloors[id] = !collapsedFloors[id]
}

function toggleSpace(id) {
  collapsedSpaces[id] = !collapsedSpaces[id]
}

function isFloorCollapsed(id) {
  return collapsedFloors[id] === true
}

function isSpaceCollapsed(id) {
  return collapsedSpaces[id] === true
}

async function loadCalendar() {
  const days = viewDays.value
  if (!days.length) return
  loading.value = true
  loadError.value = ''
  try {
    const { data } = await axios.get('/api/availability/calendar', {
      params: { from: days[0].iso, to: days[days.length - 1].iso },
    })
    calendar.value = data.data || { floors: [], spaces: [], blocks: [], unassigned: [] }
    expandAllSections()
  } catch (err) {
    calendar.value = { floors: [], spaces: [], blocks: [], unassigned: [] }
    loadError.value = err.response?.data?.error || err.message || t('admin.events.calendarLoadFailed')
  } finally {
    loading.value = false
    if (pinned.value) applyPinClasses(pinned.value)
    if (pendingScrollEventId.value) {
      const id = pendingScrollEventId.value
      pendingScrollEventId.value = null
      await nextTick()
      await scrollToEvent(id)
    }
  }
}

watch(() => [props.dateFrom, props.dateTo], () => {
  syncDraftRange()
  loadCalendar()
})

watch(eventSearch, (q) => {
  if (!q.trim()) {
    highlightEventId.value = null
    searchJumpMsg.value = ''
    searchTargetDate.value = ''
  }
})

onMounted(() => {
  if (!props.dateFrom || !props.dateTo) {
    const range = defaultCalendarRange()
    emit('update:dateFrom', range.from)
    emit('update:dateTo', range.to)
  } else {
    syncDraftRange()
    loadCalendar()
  }
  if (!eventStore.items.length && route.path.startsWith('/admin')) eventStore.fetchAll()
})

defineExpose({ loadCalendar })
</script>

<style scoped>
.slot-calendar { margin-top: 0; }

/* ── Compact control panel ── */
.cal-panel {
  border: 1px solid var(--color-header);
  background: var(--color-surface);
  margin-bottom: 10px;
}

.cal-toolbar-compact {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
  flex-wrap: wrap;
  padding: 10px 14px;
  border-bottom: 1px solid var(--color-header);
  background: #fafafa;
}

.toolbar-left {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.nav-cluster {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.btn-icon {
  width: 30px;
  height: 30px;
  padding: 0;
  border: 1px solid var(--color-header);
  background: #fff;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  font-family: inherit;
}
.btn-icon:hover { background: #fff5ef; }

.icon-btn.active { background: var(--color-brand-dim); border-color: var(--color-brand); }

.range-badge {
  font-size: 12px;
  font-weight: 800;
  padding: 4px 10px;
  background: var(--color-bg);
  color: #fff;
}

.inline-range {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.range-input-sm {
  padding: 5px 8px;
  font-size: 12px;
  border: 1px solid var(--color-header);
  font-family: inherit;
  background: #fff;
}
.range-sep { color: var(--color-muted); font-weight: 700; }

.export-split {
  display: flex;
  border: 1px solid var(--color-header);
  background: #fff;
}
.export-split .btn-ghost {
  border: none;
  border-radius: 0;
  border-right: 1px solid var(--color-header);
  padding: 6px 12px;
}
.export-split .btn-ghost:last-child { border-right: none; }

.cal-toolbar-filters {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 8px 14px;
}

.event-search-wrap {
  position: relative;
  flex: 1;
  min-width: 180px;
  max-width: 320px;
}
.search-icon {
  position: absolute;
  left: 9px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 13px;
  color: var(--color-muted);
  pointer-events: none;
}
.event-search-input {
  width: 100%;
  padding: 7px 10px 7px 28px;
  font-size: 13px;
  border: 1px solid var(--color-header);
  font-family: inherit;
  background: #fff;
}
.event-search-input:focus {
  outline: none;
  border-color: var(--color-brand);
}

.filter-select,
.filter-search {
  padding: 7px 10px;
  font-size: 12px;
  border: 1px solid var(--color-header);
  font-family: inherit;
  background: #fff;
}
.filter-select.compact,
.filter-search.compact {
  min-width: 110px;
  max-width: 150px;
}

.legend-chips.inline {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-left: auto;
}
.legend-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border: 1px solid var(--color-header);
  background: #fff;
  font-family: inherit;
  font-size: 10px;
  font-weight: 700;
  cursor: pointer;
}
.legend-chip.active { box-shadow: 2px 2px 0 var(--color-brand); }
.legend-chip.inactive { opacity: 0.4; text-decoration: line-through; }
.swatch {
  display: inline-block;
  width: 8px;
  height: 8px;
  border: 1px solid var(--color-header);
}

.cal-banner {
  font-size: 12px;
  font-weight: 600;
  margin: 0;
  padding: 6px 14px;
  border-top: 1px solid var(--color-header);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.cal-banner-info { background: var(--color-orange-light); color: var(--color-black); }
.cal-banner-error { background: #fff5f7; color: var(--color-red); }
.link-btn {
  background: none;
  border: none;
  color: inherit;
  font-weight: 800;
  cursor: pointer;
  text-decoration: underline;
  font-family: inherit;
  font-size: 12px;
  white-space: nowrap;
}

.search-dropdown {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  right: 0;
  z-index: 30;
  background: #fff;
  border: 2px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  max-height: 220px;
  overflow-y: auto;
}
.search-hit {
  display: flex;
  flex-direction: column;
  gap: 2px;
  width: 100%;
  text-align: left;
  padding: 8px 10px;
  border: none;
  border-bottom: 1px solid #eee;
  background: none;
  cursor: pointer;
  font-family: inherit;
  font-size: 12px;
}
.search-hit:hover { background: #fff5ef; }

.event-cell.search-highlight,
.unassigned-chip.search-highlight {
  outline: 2px solid var(--color-black);
  outline-offset: -1px;
  z-index: 2;
  position: relative;
}

.day-head.search-day,
.cal-cell.search-day-col {
  background: var(--color-orange-light) !important;
}
.day-head.search-day {
  color: var(--color-black) !important;
}

.cal-scroll {
  overflow: auto;
  max-height: calc(100vh - 260px);
  border: 2px solid var(--color-black);
  background: var(--color-white);
}

.cal-grid { min-width: 900px; }

.cal-header-row,
.slot-row,
.floor-section-header,
.space-section-header {
  display: flex;
  border-bottom: 1px solid var(--color-gray-300);
}

.cal-header-row {
  position: sticky;
  top: 0;
  z-index: 6;
  background: var(--color-black);
}

.sticky-col {
  width: 148px;
  min-width: 148px;
  padding: 8px 10px;
  border-right: 1px solid var(--color-gray-300);
  background: var(--color-gray-100);
  position: sticky;
  left: 0;
  z-index: 3;
  text-align: left;
  flex-shrink: 0;
}

.header-slot {
  background: var(--color-black);
  color: var(--color-white);
  font-weight: 700;
  font-size: 11px;
  z-index: 4;
}

.day-head {
  flex: 1;
  min-width: 100px;
  padding: 6px 4px;
  text-align: center;
  background: var(--color-black);
  color: var(--color-white);
  border: none;
  border-right: 1px solid var(--color-gray-900);
  cursor: pointer;
  font-family: inherit;
}
.day-head:hover { background: var(--color-gray-900); color: var(--color-white); }
.day-head.today { background: var(--color-orange); color: var(--color-black); }
.day-head.today .day-name { opacity: 0.75; }

/* Column hover/pin on headers — must flip to dark text on light bg */
.day-head.is-hl-col,
.day-head.is-pin-col {
  background: var(--color-orange-light) !important;
  color: var(--color-black) !important;
  box-shadow: inset 0 -3px 0 var(--color-black);
}
.day-head.today.is-hl-col,
.day-head.today.is-pin-col {
  background: var(--color-orange) !important;
  color: var(--color-black) !important;
  box-shadow: inset 0 -3px 0 var(--color-black);
}

.day-name { font-size: 10px; font-weight: 700; opacity: 0.85; }
.day-head.is-hl-col .day-name,
.day-head.is-pin-col .day-name,
.day-head.is-hl-col .day-num,
.day-head.is-pin-col .day-num {
  color: var(--color-black);
}
.day-num { font-size: 15px; font-weight: 800; }

.slot-label {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 11px;
  padding-left: 20px;
  cursor: pointer;
  border: none;
  font-family: inherit;
}
.slot-label:hover { background: var(--color-gray-300); }
.slot-time { font-size: 10px; color: var(--color-muted); font-weight: 600; }

.cal-cell {
  flex: 1;
  min-width: 100px;
  min-height: 72px;
  padding: 4px;
  border-right: 1px solid var(--color-gray-300);
  cursor: default;
  position: relative;
  background: var(--color-white);
}
.cal-cell.today { background: var(--color-cream); }
.cal-cell.conflict {
  background: #fff5f7;
  box-shadow: inset 0 0 0 1px var(--color-red);
}

/* Hover — applied via JS classList, no Vue re-render */
.is-hl-col { background: var(--color-gray-100) !important; }
.is-hl-row { background: var(--color-gray-100) !important; }
.is-hl-cell {
  background: var(--color-orange-light) !important;
  box-shadow: inset 0 0 0 1px var(--color-black);
  z-index: 1;
}

/* Pinned selection */
.is-pin-col,
.is-pin-row { background: var(--color-gray-100) !important; }
.is-pin-cell {
  background: var(--color-orange-light) !important;
  box-shadow: inset 0 0 0 2px var(--color-black);
  z-index: 2;
}

.cell-free {
  color: var(--color-muted);
  font-size: 10px;
  font-weight: 600;
  padding: 4px;
  opacity: 0.3;
  pointer-events: none;
}
.cal-cell:hover .cell-free,
.cal-cell.is-hl-cell .cell-free { opacity: 0.55; }

.event-cell {
  padding: 5px 7px;
  border: 1px solid var(--color-black);
  cursor: pointer;
  font-size: 11px;
  margin-bottom: 3px;
  position: relative;
  z-index: 2;
}
.event-cell:hover { filter: brightness(0.98); }

.cell-name {
  font-weight: 700;
  line-height: 1.25;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.cell-ref { font-size: 9px; font-weight: 700; color: var(--color-muted); margin-top: 2px; }
.cell-client { font-size: 10px; margin-top: 2px; }
.cell-status { font-size: 9px; font-weight: 700; margin-top: 3px; text-transform: uppercase; }
.conflict-flag { font-size: 9px; color: var(--color-red); font-weight: 800; margin-bottom: 2px; }

.cal-loading,
.cal-empty {
  padding: 40px;
  text-align: center;
  color: var(--color-muted);
}

.block-draft { background: var(--color-gray-300); color: var(--color-black); }
.block-pending { background: var(--color-yellow); color: var(--color-black); }
.block-confirmed { background: var(--color-orange); color: var(--color-black); }
.block-in_progress { background: var(--color-green); color: var(--color-black); }
.block-done { background: var(--color-black); color: var(--color-white); }

.cal-banner-pin { background: var(--color-gray-100); color: var(--color-black); border-top: 2px solid var(--color-black); }

.floor-section-header {
  background: var(--color-black);
  color: var(--color-white);
  border-bottom: 1px solid var(--color-gray-900);
}
.floor-sticky {
  background: var(--color-black);
  color: var(--color-white);
  z-index: 4;
  border-right: 1px solid var(--color-gray-900);
}
.floor-day-fill {
  flex: 1;
  min-width: 100px;
  background: var(--color-black);
  border-right: 1px solid var(--color-gray-900);
}
.floor-toggle {
  display: flex;
  align-items: center;
  gap: 8px;
  background: none;
  border: none;
  cursor: pointer;
  font-family: inherit;
  font-size: 13px;
  width: 100%;
  text-align: left;
  color: inherit;
  padding: 0;
}
.floor-toggle .muted { font-size: 11px; opacity: 0.85; }

.space-section-header {
  background: var(--color-gray-100);
  border-bottom: 1px solid var(--color-gray-300);
}
.space-sticky {
  background: var(--color-gray-100);
  z-index: 4;
}
.space-day-fill {
  flex: 1;
  min-width: 100px;
  background: var(--color-gray-100);
  border-right: 1px solid var(--color-gray-300);
}
.space-toggle {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  background: none;
  border: none;
  cursor: pointer;
  font-family: inherit;
  font-size: 12px;
  width: 100%;
  text-align: left;
  padding: 0;
}
.space-toggle .muted { font-size: 10px; color: var(--color-muted); }
.booking-count {
  font-size: 10px;
  font-weight: 700;
  padding: 1px 6px;
  background: var(--color-orange-light);
  border: 1px solid var(--color-header);
}
.slot-count { margin-left: auto; }
.toggle-icon { font-size: 9px; width: 12px; }

.unassigned-section {
  margin-top: 16px;
  padding: 14px;
  border: 1px solid var(--color-header);
  background: var(--color-surface);
}
.unassigned-section h3 { font-size: 14px; margin-bottom: 4px; }
.unassigned-list { display: flex; flex-direction: column; gap: 6px; margin-top: 10px; }
.unassigned-chip {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  text-align: left;
  padding: 8px 10px;
  border: 1px solid var(--color-header);
  background: #fff5ef;
  cursor: pointer;
  font-family: inherit;
  font-size: 12px;
}
.unassigned-chip:hover { background: #ffe8dc; }
</style>
