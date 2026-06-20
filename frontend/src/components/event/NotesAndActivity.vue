<template>
  <div class="card">
    <h3>{{ t('admin.eventDetail.notesLog') }}</h3>
    <textarea v-model="localNotes" @blur="onBlur" :placeholder="t('admin.eventDetail.notesPlaceholder')" rows="3" />
    <div class="changelog">
      <div v-for="(entry, i) in sortedEntries" :key="i" class="log-entry">
        <span class="log-avatar">{{ avatar(entry) }}</span>
        <div>
          <div class="log-action">{{ formatAction(entry) }}</div>
          <div class="log-time">{{ formatTime(entry.timestamp) }}</div>
        </div>
      </div>
      <p v-if="!sortedEntries.length" class="empty-log">{{ t('admin.eventDetail.noActivity') }}</p>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps({
  notes: { type: String, default: '' },
  changeLog: { type: [String, Array], default: '[]' },
  quoteHistory: { type: [String, Array], default: '[]' },
})

const emit = defineEmits(['save-notes'])
const { t } = useI18n()
const localNotes = ref(props.notes)

watch(() => props.notes, (v) => { localNotes.value = v })

const changeEntries = computed(() => {
  const raw = props.changeLog
  if (!raw || raw === '[]') return []
  try {
    return typeof raw === 'string' ? JSON.parse(raw) : raw
  } catch {
    return []
  }
})

const sortedEntries = computed(() =>
  [...changeEntries.value].sort((a, b) => new Date(b.timestamp) - new Date(a.timestamp))
)

function onBlur() {
  emit('save-notes', localNotes.value)
}

function avatar(entry) {
  const u = entry.user || entry.user_email || 'A'
  return String(u)[0].toUpperCase()
}

function formatAction(entry) {
  if (entry.action === 'status_changed') {
    return t('admin.eventDetail.activity.statusChanged', { from: entry.from, to: entry.to })
  }
  if (entry.action === 'quote_recalculated' || entry.action === 'quote_updated') {
    const total = entry.total ?? entry.to_total
    return t('admin.eventDetail.activity.quoteUpdated', { total: total != null ? `€${Number(total).toFixed(2)}` : '—' })
  }
  if (entry.action === 'notes_updated') return entry.note || t('admin.eventDetail.activity.notesUpdated')
  return entry.action || entry.note || '—'
}

function formatTime(ts) {
  return ts ? new Date(ts).toLocaleString() : ''
}
</script>

<style scoped>
.card h3 { font-size: 15px; font-weight: 800; margin-bottom: 14px; }
textarea { width: 100%; box-sizing: border-box; }
.changelog { margin-top: 12px; max-height: 280px; overflow-y: auto; }
.log-entry { display: flex; gap: 10px; padding: 8px 0; border-bottom: 1px solid var(--color-border); font-size: 12px; }
.log-avatar {
  width: 28px; height: 28px; background: var(--color-bg); color: #fff;
  display: flex; align-items: center; justify-content: center;
  font-size: 11px; font-weight: 700; flex-shrink: 0; border: 1px solid var(--color-border);
}
.log-action { font-weight: 600; }
.log-time { color: var(--color-muted); font-size: 11px; }
.empty-log { font-size: 12px; color: var(--color-muted); }
</style>
