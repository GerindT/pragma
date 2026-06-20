<template>
  <article
    class="kanban-card"
    draggable="true"
    @dragstart="$emit('dragstart', $event)"
    @click="$emit('click')"
  >
    <div class="card-top">
      <strong class="card-title">{{ event.name }}</strong>
      <span :class="['badge', statusClass]">{{ statusLabel }}</span>
    </div>

    <div class="card-badges">
      <span v-if="event.ref_number" class="card-ref">{{ event.ref_number }}</span>
      <span v-if="event.submission_type === 'rental_application'" class="card-type">
        {{ t('admin.eventDetail.submissionType.rental') }}
      </span>
      <span v-if="hasCustomLayoutFlag" class="card-type custom-layout">
        {{ t('admin.eventDetail.customLayoutBadge') }}
      </span>
    </div>

    <div class="card-row" v-if="event.client_name || event.attendee_count">
      <span v-if="event.client_name">{{ event.client_name }}</span>
      <span v-if="event.attendee_count" class="muted">{{ event.attendee_count }} pax</span>
    </div>

    <div class="card-row" v-if="slotSummary">
      <span class="schedule">{{ slotSummary }}</span>
    </div>

    <div class="card-row space-row">
      <span :class="{ 'warn-unassigned': !event.space_id && !event.space_name }">
        {{ event.space_name || t('admin.eventDetail.unassigned') }}
      </span>
    </div>

    <div v-if="event.quote_total" class="card-quote">€{{ Number(event.quote_total).toFixed(0) }}</div>

    <div v-if="event.materials_pending_count" class="materials-chip">
      {{ t('admin.materials.pendingChip', { count: event.materials_pending_count }) }}
    </div>

    <div class="card-actions" @click.stop>
      <slot name="actions" />
    </div>
  </article>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { statusBadgeLabel, statusBadgeClass, formatSlotSummary } from '../../utils/eventDisplay.js'
import { hasCustomLayout } from '../../utils/layoutDiff.js'

const props = defineProps({
  event: { type: Object, required: true },
})

defineEmits(['dragstart', 'click'])

const { t } = useI18n()

const statusLabel = computed(() => statusBadgeLabel(props.event))
const statusClass = computed(() => statusBadgeClass(props.event))
const slotSummary = computed(() => formatSlotSummary(props.event, t))
const hasCustomLayoutFlag = computed(() => {
  const raw = props.event?.custom_layout_json || ''
  const notes = (props.event?.custom_layout_notes || '').trim()
  if (notes) return true
  if (!raw || raw === '[]') return false
  return hasCustomLayout('', raw)
})
</script>

<style scoped>
.kanban-card {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 3px 3px 0 var(--color-brand);
  padding: 12px;
  cursor: grab;
  transition: box-shadow 0.1s;
}
.kanban-card:active { cursor: grabbing; }
.kanban-card:hover { box-shadow: 1px 1px 0 #000; }

.card-top {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 8px;
  margin-bottom: 6px;
}
.card-title {
  font-size: 13px;
  line-height: 1.3;
  flex: 1;
}
.card-badges {
  display: flex;
  gap: 6px;
  margin-bottom: 6px;
  flex-wrap: wrap;
}
.card-ref {
  font-size: 10px;
  font-weight: 700;
  color: var(--color-muted);
}
.card-type {
  font-size: 9px;
  font-weight: 700;
  border: 1px solid var(--color-border);
  padding: 1px 4px;
}
.card-row {
  font-size: 12px;
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 4px;
}
.card-row .muted { color: var(--color-muted); font-size: 11px; }
.schedule { font-weight: 600; }
.space-row { margin-top: 2px; }
.warn-unassigned {
  color: var(--color-danger);
  font-weight: 700;
}
.card-quote {
  font-size: 14px;
  font-weight: 800;
  margin-top: 6px;
  color: var(--color-brand);
}
.materials-chip {
  font-size: 10px;
  font-weight: 700;
  margin-top: 6px;
  padding: 2px 6px;
  background: #ffd23f;
  border: 1px solid var(--color-header);
  display: inline-block;
}
.card-actions { margin-top: 10px; }
</style>
