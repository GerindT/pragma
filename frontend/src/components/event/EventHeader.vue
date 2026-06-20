<template>
  <header class="page-header">
    <div>
      <h2>{{ event.name }}</h2>
      <p v-if="event.ref_number" class="ref-line">{{ t('admin.eventDetail.refNumber') }} {{ event.ref_number }}</p>
      <div class="badges">
        <span :class="['badge', statusBadgeClass]">{{ localizedAdminStatus(t, event.status) }}</span>
        <span class="badge badge-medium">{{ kanbanStage }}</span>
        <span v-if="isRental" class="badge badge-low">{{ t('admin.eventDetail.submissionType.rental') }}</span>
      </div>
    </div>
    <div class="actions">
      <button v-if="canSendQuote" class="btn-primary btn-sm" @click="$emit('send-quote')">{{ t('admin.eventDetail.sendQuote') }}</button>
      <button class="btn-primary btn-sm" @click="$emit('export-pdf')">{{ t('admin.eventDetail.exportPdf') }}</button>
      <button class="btn-primary btn-sm" @click="$emit('export-quote')">{{ t('admin.eventDetail.exportQuote') }}</button>
      <button class="btn-ghost btn-sm" @click="$emit('cycle-stage')">{{ t('admin.eventDetail.move', { stage: nextStage }) }}</button>
    </div>
  </header>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { localizedAdminStatus } from '../../utils/tracking.js'
import { parseApplication } from '../../utils/applicationDisplay.js'

const props = defineProps({
  event: { type: Object, required: true },
  nextStage: { type: String, default: '' },
  canSendQuote: { type: Boolean, default: false },
})

defineEmits(['export-pdf', 'export-quote', 'send-quote', 'cycle-stage'])

const { t } = useI18n()

const isRental = computed(() =>
  props.event.submission_type === 'rental_application' ||
  parseApplication(props.event.special_requirements).type === 'rental_application'
)

const kanbanStage = computed(() => {
  const map = { draft: 'inquiry', pending: 'review', confirmed: 'confirmed', in_progress: 'in_progress', done: 'done' }
  const key = map[props.event.status] || props.event.status
  return key ? localizedAdminStatus(t, key) : '—'
})

const statusBadgeClass = computed(() => {
  const s = props.event.status_label?.toLowerCase() || props.event.status || ''
  if (s.includes('confirmed') || s.includes('progress')) return 'badge-available'
  if (s.includes('review') || s.includes('quote')) return 'badge-pending'
  if (s.includes('draft') || s.includes('inquiry')) return 'badge-low'
  return 'badge-medium'
})
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; flex-wrap: wrap; margin-bottom: 20px; }
.ref-line { font-size: 12px; color: var(--color-muted); margin-top: 4px; }
.badges { display: flex; gap: 8px; margin-top: 8px; flex-wrap: wrap; }
.actions { display: flex; gap: 8px; flex-wrap: wrap; }
</style>
