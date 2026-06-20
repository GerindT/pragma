<template>
  <div :class="{ card: !bare }">
    <h3 v-if="!bare">{{ t('admin.eventDetail.schedule') }}</h3>
    <p v-if="summary" class="schedule-summary">{{ summary }}</p>

    <div v-if="grouped.length" class="schedule-list">
      <div v-for="group in grouped" :key="group.date" class="day-group">
        <div class="day-label">{{ formatDate(group.date) }}</div>
        <div v-for="(slot, i) in group.slots" :key="i" class="slot-row">
          <div class="slot-bar" />
          <div class="slot-info">
            <span class="slot-label">{{ slot.label || t('admin.eventDetail.fullDay') }}</span>
            <span class="slot-time">{{ slot.start_time }} – {{ slot.end_time }}</span>
          </div>
        </div>
      </div>
    </div>

    <p v-else-if="dateRange" class="fallback-range">{{ dateRange }}</p>
    <p v-else class="empty-note">{{ t('admin.eventDetail.noSchedule') }}</p>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps({
  slots: { type: Array, default: () => [] },
  startDate: { type: String, default: '' },
  endDate: { type: String, default: '' },
  spaceName: { type: String, default: '' },
  bare: { type: Boolean, default: false },
})

const { t, locale } = useI18n()

const grouped = computed(() => {
  const map = {}
  for (const sl of props.slots || []) {
    const d = sl.date || sl.slot_date
    if (!d) continue
    if (!map[d]) map[d] = { date: d, slots: [] }
    map[d].slots.push({
      label: sl.label,
      start_time: (sl.start_time || '').slice(0, 5),
      end_time: (sl.end_time || '').slice(0, 5),
    })
  }
  return Object.values(map).sort((a, b) => a.date.localeCompare(b.date))
})

const dayCount = computed(() => grouped.value.length)
const slotCount = computed(() => (props.slots || []).length)

const summary = computed(() => {
  if (!slotCount.value) return ''
  const parts = []
  if (dayCount.value) parts.push(t('admin.eventDetail.scheduleDays', { count: dayCount.value }))
  parts.push(t('admin.eventDetail.scheduleSlots', { count: slotCount.value }))
  if (props.spaceName) parts.push(props.spaceName)
  return parts.join(' · ')
})

const dateRange = computed(() => {
  const s = props.startDate?.slice(0, 10)
  const e = props.endDate?.slice(0, 10)
  if (!s) return ''
  if (!e || s === e) return t('admin.eventDetail.singleDate', { date: s })
  return t('admin.eventDetail.dateRange', { start: s, end: e })
})

function formatDate(d) {
  try {
    return new Date(d + 'T12:00:00').toLocaleDateString(locale.value === 'sq' ? 'sq-AL' : 'en-GB', {
      weekday: 'short', day: 'numeric', month: 'short', year: 'numeric',
    })
  } catch {
    return d
  }
}
</script>

<style scoped>
.card h3 { font-size: 15px; font-weight: 800; margin-bottom: 10px; }
.schedule-summary { font-size: 12px; color: var(--color-muted); margin-bottom: 12px; }
.day-group { margin-bottom: 14px; }
.day-label { font-size: 13px; font-weight: 700; margin-bottom: 6px; }
.slot-row { display: flex; align-items: center; gap: 10px; margin-bottom: 6px; }
.slot-bar {
  width: 4px; height: 32px; background: var(--color-brand); border-radius: 2px; flex-shrink: 0;
}
.slot-info { display: flex; flex-direction: column; gap: 2px; }
.slot-label { font-size: 13px; font-weight: 600; }
.slot-time { font-size: 12px; color: var(--color-muted); }
.fallback-range, .empty-note { font-size: 13px; color: var(--color-muted); }
</style>
