<template>
  <section>
    <Breadcrumb />
    <header class="page-header">
      <h2>{{ t('admin.dashboard.title') }} <TooltipIcon text="Real-time overview of all operations" /></h2>
    </header>

    <!-- Alert strip -->
    <div v-if="actionCounts" class="alert-strip">
      <router-link v-if="actionCounts.conflicts_count" to="/admin/events" class="alert-chip alert-danger">
        {{ t('admin.dashboard.alertConflicts', { count: actionCounts.conflicts_count }) }}
      </router-link>
      <router-link v-if="actionCounts.low_stock_count" to="/admin/inventory" class="alert-chip alert-warn">
        {{ t('admin.dashboard.alertLowStock', { count: actionCounts.low_stock_count }) }}
      </router-link>
      <router-link v-if="actionCounts.overdue_tasks_count" to="/admin/events" class="alert-chip alert-info">
        {{ t('admin.dashboard.alertOverdue', { count: actionCounts.overdue_tasks_count }) }}
      </router-link>
      <router-link v-if="actionCounts.pending_inquiry_count" to="/admin/events" class="alert-chip">
        {{ t('admin.dashboard.alertInquiries', { count: actionCounts.pending_inquiry_count }) }}
      </router-link>
      <router-link v-if="actionCounts.materials_pending_count" to="/admin/events" class="alert-chip alert-warn">
        {{ t('admin.dashboard.alertMaterialsPending', { count: actionCounts.materials_pending_count }) }}
      </router-link>
      <router-link v-if="actionCounts.materials_overdue_return_count" to="/admin/inventory" class="alert-chip alert-danger">
        {{ t('admin.dashboard.alertOverdueReturns', { count: actionCounts.materials_overdue_return_count }) }}
      </router-link>
    </div>

    <!-- Stat Cards -->
    <div class="stat-grid">
      <div v-for="stat in statCards" :key="stat.label" class="card stat-card">
        <div class="stat-number">{{ stat.value }}</div>
        <div class="stat-label">{{ stat.label }}</div>
      </div>
    </div>

    <div class="dashboard-grid">
      <div class="dash-main">
        <!-- Space occupancy -->
        <div class="card section-gap occ-card">
          <div class="occ-head">
            <div>
              <h3>{{ t('admin.dashboard.spaceOccupancy') }}</h3>
              <p class="section-sub">
                {{ t('admin.dashboard.next7Days') }}
                <span v-if="occupancyStats.bookings" class="occ-summary">
                  · {{ t('admin.dashboard.occupancySummary', occupancyStats) }}
                </span>
              </p>
            </div>
            <router-link v-if="occupancy.length" to="/admin/events" class="occ-calendar-link">
              {{ t('admin.dashboard.viewCalendar') }}
            </router-link>
          </div>

          <div v-if="!occupancy.length" class="empty-note">{{ t('admin.dashboard.noOccupancy') }}</div>

          <div v-else class="occ-grid-wrap">
            <div class="occ-grid" :style="{ '--occ-cols': weekDays.length }">
              <div class="occ-corner">{{ t('admin.events.roomSpace') }}</div>
              <div
                v-for="d in weekDayMeta"
                :key="d.iso"
                class="occ-day-head"
                :class="{ today: d.isToday, weekend: d.isWeekend }"
              >
                <span class="occ-day-name">{{ d.weekday }}</span>
                <span class="occ-day-num">{{ d.dayNum }}</span>
                <span v-if="d.isToday" class="occ-today-badge">{{ t('admin.dashboard.today') }}</span>
              </div>

              <template v-for="sp in occupancyRows" :key="sp.space_id">
                <div class="occ-space-label">
                  <strong>{{ sp.space_name || sp.space_id }}</strong>
                  <span v-if="spaceBookingCount(sp)" class="occ-space-count">
                    {{ spaceBookingCount(sp) }}
                  </span>
                </div>
                <div
                  v-for="d in weekDayMeta"
                  :key="sp.space_id + d.iso"
                  class="occ-cell"
                  :class="cellClasses(sp.space_id, d)"
                >
                  <div v-if="blocksFor(sp.space_id, d.iso).length" class="occ-cell-stack">
                    <button
                      v-for="(b, i) in blocksFor(sp.space_id, d.iso)"
                      :key="b.event_id + b.label + i"
                      type="button"
                      class="occ-booking"
                      :class="[blockStatusClass(b.status), slotClass(b.label)]"
                      :title="blockTitle(b)"
                      @click="goEvent(b.event_id)"
                    >
                      <span class="occ-booking-slot">{{ slotShort(b.label) }}</span>
                      <span class="occ-booking-body">
                        <span class="occ-booking-name">{{ b.event_name }}</span>
                        <span v-if="b.ref_number" class="occ-booking-ref">{{ b.ref_number }}</span>
                      </span>
                    </button>
                  </div>
                  <span v-else class="occ-free">{{ t('admin.dashboard.occFree') }}</span>
                </div>
              </template>
            </div>

            <div class="occ-legend">
              <span v-for="slot in slotLegend" :key="slot.key" class="occ-legend-item">
                <span class="occ-legend-swatch" :class="slot.key" />
                {{ slot.label }}
              </span>
            </div>
          </div>
        </div>

        <!-- Upcoming events -->
        <div class="card section-gap">
          <h3>{{ t('admin.dashboard.upcomingEvents') }}</h3>
          <div v-if="!upcoming.length" class="empty-state">
            <p>{{ t('admin.dashboard.noUpcoming') }}</p>
          </div>
          <div v-else class="upcoming-list">
            <div v-for="e in upcoming" :key="e.id" class="upcoming-card" @click="goEvent(e.id)">
              <div class="up-top">
                <strong>{{ e.name }}</strong>
                <span class="badge badge-medium">{{ e.status_label || e.status }}</span>
              </div>
              <div class="up-meta">
                <span v-if="e.ref_number">{{ e.ref_number }}</span>
                <span v-if="e.space_name">{{ e.space_name }}</span>
                <span v-if="slotPreview(e)">{{ slotPreview(e) }}</span>
                <span v-if="e.quote_total">€{{ Number(e.quote_total).toFixed(0) }}</span>
                <span v-if="e.submission_type === 'rental_application'" class="type-badge">{{ t('admin.eventDetail.submissionType.rental') }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="dash-sidebar">
        <!-- Conflicts -->
        <div class="card">
          <h3>{{ t('admin.dashboard.conflicts') }}</h3>
          <div v-if="!conflicts.length" class="ok-msg">{{ t('admin.dashboard.noConflicts') }}</div>
          <div v-for="(c, i) in conflicts" :key="i" class="alert-item alert-error">
            <strong>{{ c.space_name || t('admin.dashboard.space') }} · {{ c.date }}</strong>
            <p class="conflict-events">{{ c.event_names?.join(' vs ') }}</p>
            <button v-if="c.event_ids?.[0]" class="btn-primary btn-sm" @click="goEvent(c.event_ids[0])">{{ t('admin.dashboard.resolve') }}</button>
          </div>
        </div>

        <!-- Low stock -->
        <div class="card section-gap">
          <h3>{{ t('admin.dashboard.lowStock') }}</h3>
          <div v-if="!lowStock.length" class="ok-msg">{{ t('admin.dashboard.allStocked') }}</div>
          <div v-for="a in lowStock" :key="a.id" class="alert-item alert-warn">
            <strong>{{ t('admin.dashboard.itemLeft', { name: a.name, available: a.available }) }}</strong>
            <span v-if="a.demand_this_week" class="demand-note">{{ t('admin.dashboard.demandWeek', { n: a.demand_this_week }) }}</span>
          </div>
        </div>

        <!-- Activity -->
        <div class="card section-gap">
          <h3>{{ t('admin.dashboard.activityFeed') }}</h3>
          <div v-if="!activity.length && !feedExtra.length" class="empty-note">{{ t('admin.dashboard.waitingActivity') }}</div>
          <div v-for="(item, i) in feedExtra" :key="'w'+i" class="feed-item">
            <span class="feed-icon">{{ item.icon }}</span>
            <div><div class="feed-msg">{{ item.message }}</div><div class="feed-time">{{ item.time }}</div></div>
          </div>
          <div v-for="(a, i) in activity" :key="i" class="feed-item">
            <span class="feed-icon">•</span>
            <div>
              <div class="feed-msg">{{ a.action }} <span v-if="a.user_email" class="muted">— {{ a.user_email }}</span></div>
              <div class="feed-time">{{ formatTime(a.created_at) }}</div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import axios from 'axios'
import { useWebSocket } from '../ws'
import Breadcrumb from '../components/Breadcrumb.vue'
import TooltipIcon from '../components/TooltipIcon.vue'
import { blockStatusClass } from '../utils/eventDisplay.js'

const { t, locale } = useI18n()
const router = useRouter()
const ws = useWebSocket()

const stats = ref({})
const actionCounts = ref(null)
const upcoming = ref([])
const conflicts = ref([])
const lowStock = ref([])
const occupancy = ref([])
const activity = ref([])
const feedExtra = ref([])

const weekDays = computed(() => {
  const days = []
  const start = new Date()
  start.setHours(0, 0, 0, 0)
  for (let i = 0; i < 7; i++) {
    const d = new Date(start)
    d.setDate(start.getDate() + i)
    days.push(d.toISOString().slice(0, 10))
  }
  return days
})

const occupancyRows = computed(() => {
  const map = {}
  for (const sp of occupancy.value) {
    map[sp.space_id] = sp
  }
  return Object.values(map).sort((a, b) =>
    (a.space_name || '').localeCompare(b.space_name || '', locale.value === 'sq' ? 'sq' : 'en')
  )
})

const weekDayMeta = computed(() =>
  weekDays.value.map((iso) => {
    const d = new Date(iso + 'T12:00:00')
    const todayIso = new Date().toISOString().slice(0, 10)
    const dow = d.getDay()
    return {
      iso,
      weekday: d.toLocaleDateString(locale.value === 'sq' ? 'sq-AL' : 'en-GB', { weekday: 'short' }),
      dayNum: d.getDate(),
      isToday: iso === todayIso,
      isWeekend: dow === 0 || dow === 6,
    }
  })
)

const occupancyStats = computed(() => {
  let bookings = 0
  const spaces = occupancyRows.value.length
  for (const sp of occupancyRows.value) {
    bookings += (sp.blocks || []).length
  }
  return { bookings, spaces }
})

const slotLegend = computed(() => [
  { key: 'slot-full', label: t('admin.dashboard.occFullDay') },
  { key: 'slot-morning', label: t('admin.dashboard.occMorning') },
  { key: 'slot-afternoon', label: t('admin.dashboard.occAfternoon') },
  { key: 'slot-evening', label: t('admin.dashboard.occEvening') },
])

const statCards = computed(() => {
  const s = stats.value || {}
  return [
    { label: t('admin.dashboard.pendingInquiries'), value: s.pending_inquiries ?? 0 },
    { label: t('admin.dashboard.confirmedEvents'), value: s.confirmed_events ?? 0 },
    { label: t('admin.dashboard.spacesBookedToday'), value: s.spaces_booked_today ?? 0 },
    { label: t('admin.dashboard.lowStockCount'), value: actionCounts.value?.low_stock_count ?? 0 },
  ]
})

const SLOT_RANK = { 'Full Day': 0, Morning: 1, Afternoon: 2, Evening: 3 }
const SLOT_SHORT = { 'Full Day': 'Day', Morning: 'AM', Afternoon: 'PM', Evening: 'Eve' }

function normalizeSlotLabel(label) {
  const lower = (label || '').trim().toLowerCase()
  if (lower === 'full day' || lower === 'all day') return 'Full Day'
  if (lower === 'morning') return 'Morning'
  if (lower === 'afternoon') return 'Afternoon'
  if (lower === 'evening') return 'Evening'
  return (label || '').trim()
}

function blocksFor(spaceId, date) {
  const sp = occupancy.value.find((o) => o.space_id === spaceId)
  if (!sp) return []
  return (sp.blocks || [])
    .filter((b) => b.date === date)
    .sort((a, b) => (SLOT_RANK[normalizeSlotLabel(a.label)] ?? 99) - (SLOT_RANK[normalizeSlotLabel(b.label)] ?? 99))
}

function spaceBookingCount(sp) {
  return (sp.blocks || []).length || 0
}

function slotClass(label) {
  const map = {
    'Full Day': 'slot-full',
    Morning: 'slot-morning',
    Afternoon: 'slot-afternoon',
    Evening: 'slot-evening',
  }
  return map[normalizeSlotLabel(label)] || 'slot-other'
}

function slotShort(label) {
  const norm = normalizeSlotLabel(label)
  return SLOT_SHORT[norm] || norm.slice(0, 3) || '—'
}

function cellClasses(spaceId, day) {
  const blocks = blocksFor(spaceId, day.iso)
  return {
    today: day.isToday,
    weekend: day.isWeekend,
    empty: !blocks.length,
    busy: blocks.length > 0,
    multi: blocks.length > 1,
  }
}

function blockTitle(b) {
  const parts = [b.event_name, b.label, b.ref_number, b.client_name].filter(Boolean)
  if (b.start_time && b.end_time) parts.push(`${b.start_time}–${b.end_time}`)
  return parts.join(' · ')
}

function slotPreview(e) {
  if (e.first_slot_date && e.first_slot_label) return `${e.first_slot_date} · ${e.first_slot_label}`
  if (e.first_slot_date) return e.first_slot_date
  return e.start_date?.slice(0, 10) || ''
}

function formatTime(ts) {
  if (!ts) return ''
  return new Date(ts).toLocaleString()
}

function goEvent(id) {
  if (id) router.push('/admin/events/' + id)
}

async function loadDashboard() {
  try {
    const { data } = await axios.get('/api/dashboard')
    const d = data.data || data
    stats.value = d.stats || {}
    actionCounts.value = d.action_counts || {}
    upcoming.value = d.upcoming_events || []
    conflicts.value = d.conflict_alerts || []
    lowStock.value = d.low_stock_assets || []
    occupancy.value = d.occupancy || []
    activity.value = d.recent_activity || []
  } catch (e) {
    console.error('Dashboard load failed', e)
  }
}

function addFeed(item) {
  feedExtra.value.unshift(item)
  if (feedExtra.value.length > 5) feedExtra.value.pop()
}

ws.on('new_event_request', (msg) => {
  addFeed({ icon: '📅', message: `New event: ${msg.data?.event_name || 'request'}`, time: new Date().toLocaleTimeString() })
  loadDashboard()
})

ws.on('conflict_alert', (msg) => {
  const d = msg.data || {}
  addFeed({ icon: '⚠️', message: d.message || 'Scheduling conflict detected', time: new Date().toLocaleTimeString() })
  loadDashboard()
})

ws.on('inventory_update', (msg) => {
  const d = msg.data || {}
  addFeed({ icon: '📦', message: d.message || 'Inventory updated', time: new Date().toLocaleTimeString() })
  loadDashboard()
})

ws.on('materials_pending', () => {
  addFeed({ icon: '📋', message: t('admin.dashboard.alertMaterialsPending', { count: 1 }), time: new Date().toLocaleTimeString() })
  loadDashboard()
})

ws.on('materials_approved', () => {
  addFeed({ icon: '✓', message: 'Materials approved', time: new Date().toLocaleTimeString() })
  loadDashboard()
})

ws.on('materials_deployed', () => {
  addFeed({ icon: '📦', message: 'Materials deployed to floor', time: new Date().toLocaleTimeString() })
  loadDashboard()
})

ws.on('materials_returned', () => {
  addFeed({ icon: '↩', message: 'Materials returned to storage', time: new Date().toLocaleTimeString() })
  loadDashboard()
})

onMounted(loadDashboard)
</script>

<style scoped>
.alert-strip { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 16px; }
.alert-chip {
  padding: 6px 12px; font-size: 12px; font-weight: 700; text-decoration: none;
  border: 1px solid var(--color-border); background: var(--color-surface);
}
.alert-chip.alert-danger { border-color: var(--color-danger); background: rgba(255,77,79,0.1); color: var(--color-danger); }
.alert-chip.alert-warn { border-color: var(--color-brand); background: var(--color-brand-dim); }
.alert-chip.alert-info { border-color: #1890ff; background: rgba(24,144,255,0.1); }

.stat-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; margin-bottom: 0; }
.stat-card { text-align: center; padding: 20px 12px; }
.stat-number { font-size: 32px; font-weight: 900; color: var(--color-brand); }
.stat-label { font-size: 11px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.5px; margin-top: 4px; }

.dashboard-grid { display: grid; grid-template-columns: 1fr 300px; gap: 24px; margin-top: 20px; }
.section-gap { margin-top: 0; }
.card h3 { font-size: 15px; font-weight: 800; margin-bottom: 8px; }
.section-sub { font-size: 12px; color: var(--color-muted); margin-bottom: 12px; }
.empty-note, .ok-msg { font-size: 13px; color: var(--color-muted); }
.empty-state { padding: 24px; text-align: center; color: var(--color-muted); }

.occ-card { overflow: hidden; }
.occ-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 4px;
}
.occ-calendar-link {
  font-size: 12px;
  font-weight: 700;
  color: var(--color-brand);
  text-decoration: none;
  white-space: nowrap;
  padding-top: 2px;
}
.occ-calendar-link:hover { text-decoration: underline; }
.occ-summary { color: var(--color-muted); font-weight: 600; }

.occ-grid-wrap { overflow-x: auto; margin-top: 8px; }
.occ-grid {
  display: grid;
  grid-template-columns: minmax(88px, 110px) repeat(var(--occ-cols), minmax(112px, 1fr));
  min-width: 780px;
  border: 2px solid var(--color-black);
  background: var(--color-white);
}
.occ-grid > * {
  min-width: 0;
}

.occ-corner,
.occ-day-head,
.occ-space-label,
.occ-cell {
  border-right: 1px solid var(--color-gray-300);
  border-bottom: 1px solid var(--color-gray-300);
}
.occ-corner:last-child,
.occ-day-head:last-child,
.occ-cell:nth-child(8n) { border-right: none; }

.occ-corner {
  padding: 10px 8px;
  font-size: 10px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  background: var(--color-gray-100);
  color: var(--color-muted);
  position: sticky;
  left: 0;
  z-index: 3;
}

.occ-day-head {
  padding: 8px 6px;
  text-align: center;
  background: var(--color-gray-100);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  min-height: 52px;
}
.occ-day-head.today {
  background: var(--color-brand-dim);
  box-shadow: inset 0 -3px 0 var(--color-brand);
}
.occ-day-head.weekend { background: #f0f0f0; }
.occ-day-name {
  font-size: 10px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--color-muted);
}
.occ-day-num {
  font-size: 18px;
  font-weight: 900;
  line-height: 1;
  color: var(--color-black);
}
.occ-today-badge {
  font-size: 8px;
  font-weight: 800;
  text-transform: uppercase;
  color: var(--color-brand);
  letter-spacing: 0.04em;
}

.occ-space-label {
  padding: 10px 8px;
  font-size: 12px;
  font-weight: 700;
  background: var(--color-white);
  position: sticky;
  left: 0;
  z-index: 2;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  box-shadow: 2px 0 0 var(--color-gray-300);
}
.occ-space-count {
  font-size: 10px;
  font-weight: 800;
  background: var(--color-black);
  color: var(--color-white);
  min-width: 18px;
  height: 18px;
  border-radius: 999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.occ-cell {
  display: flex;
  flex-direction: column;
  min-height: 56px;
  padding: 4px;
  background: var(--color-white);
  overflow: hidden;
  box-sizing: border-box;
}
.occ-cell.today { background: var(--color-cream); }
.occ-cell.weekend:not(.today) { background: #fafafa; }
.occ-cell.empty {
  align-items: center;
  justify-content: center;
  background: var(--color-gray-100);
}

.occ-cell-stack {
  display: flex;
  flex-direction: column;
  gap: 3px;
  width: 100%;
  min-width: 0;
  flex: 1;
  overflow: hidden;
}
.occ-cell.multi {
  min-height: 72px;
}

.occ-free {
  font-size: 10px;
  font-weight: 700;
  color: var(--color-muted);
  opacity: 0.45;
  letter-spacing: 0.02em;
}

.occ-booking {
  display: flex;
  align-items: center;
  gap: 5px;
  width: 100%;
  max-width: 100%;
  padding: 5px 6px;
  border: 1.5px solid var(--color-black);
  cursor: pointer;
  font-family: inherit;
  text-align: left;
  box-sizing: border-box;
  flex: 0 0 auto;
  min-height: 38px;
  max-height: 52px;
  overflow: hidden;
  margin: 0;
}
.occ-cell:not(.multi) .occ-booking:only-child {
  flex: 1 1 auto;
  max-height: none;
  min-height: 38px;
}
.occ-booking:hover {
  filter: brightness(0.96);
  outline: 2px solid var(--color-black);
  outline-offset: -2px;
}

.occ-booking.slot-full { background: var(--color-brand); color: #fff; }
.occ-booking.slot-morning { background: #ffd600; color: var(--color-black); }
.occ-booking.slot-afternoon { background: var(--color-brand-dim); color: var(--color-black); border-color: var(--color-brand); }
.occ-booking.slot-evening { background: var(--color-black); color: #fff; }
.occ-booking.slot-other { background: var(--color-gray-100); color: var(--color-black); }

.occ-booking.block-confirmed { border-color: var(--color-green); }
.occ-booking.block-pending,
.occ-booking.block-draft { border-style: dashed; }

.occ-booking-slot {
  flex: 0 0 26px;
  width: 26px;
  font-size: 8px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0;
  line-height: 1.1;
  padding: 2px 0;
  border: 1px solid currentColor;
  opacity: 0.95;
  text-align: center;
  overflow: hidden;
}
.occ-booking.slot-full .occ-booking-slot,
.occ-booking.slot-evening .occ-booking-slot {
  border-color: rgba(255, 255, 255, 0.45);
}
.occ-booking-body {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 1px;
}
.occ-booking-name {
  font-size: 10px;
  font-weight: 800;
  line-height: 1.2;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.occ-booking-ref {
  font-size: 8px;
  font-weight: 700;
  opacity: 0.7;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.occ-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 16px;
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px solid var(--color-border);
}
.occ-legend-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  font-weight: 700;
  color: var(--color-muted);
}
.occ-legend-swatch {
  width: 14px;
  height: 14px;
  border: 1.5px solid var(--color-black);
  flex-shrink: 0;
}
.occ-legend-swatch.slot-full { background: var(--color-brand); }
.occ-legend-swatch.slot-morning { background: #ffd600; }
.occ-legend-swatch.slot-afternoon { background: var(--color-brand-dim); border-color: var(--color-brand); }
.occ-legend-swatch.slot-evening { background: var(--color-black); }

.upcoming-list { display: flex; flex-direction: column; gap: 8px; }
.upcoming-card {
  border: 1px solid var(--color-border); padding: 10px 12px; cursor: pointer;
  transition: border-color 0.15s;
}
.upcoming-card:hover { border-color: var(--color-brand); }
.up-top { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
.up-meta { display: flex; flex-wrap: wrap; gap: 8px; font-size: 11px; color: var(--color-muted); margin-top: 6px; }
.type-badge { background: var(--color-surface); border: 1px solid var(--color-border); padding: 0 4px; font-weight: 700; }

.alert-item { padding: 10px 12px; border: 1px solid var(--color-header); margin-bottom: 8px; font-size: 13px; }
.alert-error { background: rgba(255,77,79,0.1); border-left: 4px solid var(--color-danger); }
.alert-warn { background: var(--color-brand-dim); border-left: 4px solid var(--color-brand); }
.conflict-events { font-size: 12px; margin: 4px 0 8px; color: var(--color-muted); }
.demand-note { display: block; font-size: 11px; color: var(--color-muted); margin-top: 4px; }

.feed-item { display: flex; gap: 10px; padding: 8px 0; border-bottom: 1px solid var(--color-border); font-size: 12px; }
.feed-icon { width: 16px; text-align: center; }
.feed-msg { font-weight: 600; }
.feed-time, .muted { color: var(--color-muted); font-size: 11px; }

@media (max-width: 1000px) {
  .dashboard-grid { grid-template-columns: 1fr; }
  .stat-grid { grid-template-columns: repeat(2, 1fr); }
}
</style>
