<template>
  <Teleport to="body">
    <Transition name="popover-fade">
      <div v-if="open" class="popover-overlay" @click.self="emit('close')">
        <div class="popover-box" role="dialog" aria-modal="true" @click.stop>
          <div class="popover-head">
            <div>
              <p class="popover-kicker">{{ t('admin.inventory.calendarCellEvents') }}</p>
              <p v-if="meta" class="popover-meta">{{ meta }}</p>
            </div>
            <button type="button" class="popover-close" aria-label="Close" @click="emit('close')">×</button>
          </div>
          <div v-if="!events.length" class="popover-empty">{{ t('common.loading') }}</div>
          <div v-else class="popover-list">
            <RouterLink
              v-for="(ev, idx) in events"
              :key="`${ev.id}-${idx}`"
              :to="`/admin/events/${ev.id}`"
              class="event-card"
              @click="emit('close')"
            >
              <div class="event-card-top">
                <strong class="event-name">{{ ev.name }}</strong>
                <span class="event-qty">×{{ ev.quantity }}</span>
              </div>
              <div class="event-card-meta">
                <span v-if="ev.ref_number" class="event-ref">{{ ev.ref_number }}</span>
                <span v-if="ev.status" class="event-status">{{ ev.status }}</span>
              </div>
              <span v-if="ev.overdue" class="overdue-tag">{{ t('admin.logistics.overdueReturn') }}</span>
            </RouterLink>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { useI18n } from 'vue-i18n'

defineProps({
  open: { type: Boolean, default: false },
  meta: { type: String, default: '' },
  events: { type: Array, default: () => [] },
})

const emit = defineEmits(['close'])
const { t } = useI18n()
</script>

<style scoped>
.popover-overlay {
  position: fixed;
  inset: 0;
  background: rgba(10, 10, 10, 0.45);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 5000;
  padding: 16px;
}

.popover-box {
  background: var(--color-white);
  border: 2px solid var(--color-black);
  box-shadow: 6px 6px 0 var(--color-orange);
  padding: 18px;
  width: min(440px, 100%);
  max-height: min(75vh, 560px);
  display: flex;
  flex-direction: column;
}

.popover-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
  padding-bottom: 12px;
  border-bottom: 2px solid var(--color-black);
}

.popover-kicker {
  margin: 0 0 4px;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--color-muted);
}

.popover-meta {
  margin: 0;
  font-size: 14px;
  font-weight: 700;
  color: var(--color-black);
  line-height: 1.35;
}

.popover-close {
  background: var(--color-white);
  border: 2px solid var(--color-black);
  width: 32px;
  height: 32px;
  font-size: 20px;
  line-height: 1;
  cursor: pointer;
  flex-shrink: 0;
  font-weight: 700;
}

.popover-close:hover {
  background: var(--color-orange-light);
}

.popover-list {
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.popover-empty {
  padding: 20px;
  text-align: center;
  color: var(--color-muted);
  font-size: 13px;
  font-weight: 600;
}

.event-card {
  display: block;
  padding: 12px 14px;
  border: 2px solid var(--color-black);
  background: var(--color-white);
  text-decoration: none;
  color: inherit;
  transition: transform 0.12s ease, box-shadow 0.12s ease;
}

.event-card:hover {
  background: var(--color-orange-light);
  transform: translate(-2px, -2px);
  box-shadow: 4px 4px 0 var(--color-black);
}

.event-card-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.event-name {
  font-size: 14px;
  font-weight: 800;
  line-height: 1.3;
}

.event-qty {
  flex-shrink: 0;
  font-size: 12px;
  font-weight: 800;
  padding: 2px 8px;
  background: var(--color-yellow);
  border: 1px solid var(--color-black);
}

.event-card-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 6px;
  align-items: center;
}

.event-ref {
  font-size: 11px;
  font-weight: 700;
  color: var(--color-muted);
}

.event-status {
  font-size: 10px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  padding: 2px 6px;
  background: var(--color-gray-100);
  border: 1px solid var(--color-gray-300);
}

.overdue-tag {
  display: inline-block;
  margin-top: 8px;
  font-size: 10px;
  color: var(--color-red);
  font-weight: 800;
  text-transform: uppercase;
}

.popover-fade-enter-active,
.popover-fade-leave-active {
  transition: opacity 0.15s ease;
}

.popover-fade-enter-from,
.popover-fade-leave-to {
  opacity: 0;
}
</style>
