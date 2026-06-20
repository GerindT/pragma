<template>
  <div class="history-entry">
    <div class="history-head" @click="expanded = !expanded">
      <span class="dot" />
      <div class="head-main">
        <span class="trigger-badge">{{ triggerLabel }}</span>
        <span class="history-time">{{ formatTime(entry.timestamp) }}</span>
        <span v-if="entry.user_email" class="history-user">{{ entry.user_email }}</span>
      </div>
      <div class="head-total">
        <strong>€{{ Number(entry.total || 0).toFixed(2) }}</strong>
        <span v-if="delta !== null" :class="['delta', delta >= 0 ? 'delta-up' : 'delta-down']">
          {{ delta >= 0 ? '+' : '' }}€{{ Math.abs(delta).toFixed(2) }}
        </span>
      </div>
    </div>
    <div v-if="expanded" class="history-body">
      <div v-for="(item, i) in lineItems" :key="i" class="line-row">
        <span>{{ item.desc || item.label }}</span>
        <span>€{{ Number(item.amount || 0).toFixed(2) }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps({
  entry: { type: Object, required: true },
  previousTotal: { type: Number, default: null },
})

const { t } = useI18n()
const expanded = ref(false)

const triggerLabel = computed(() => {
  const key = props.entry.trigger || 'unknown'
  return t(`admin.eventDetail.quoteTrigger.${key}`, key)
})

const delta = computed(() => {
  if (props.previousTotal == null) return props.entry.total || 0
  return (props.entry.total || 0) - props.previousTotal
})

const lineItems = computed(() => {
  if (props.entry.line_items?.length) return props.entry.line_items
  const bd = props.entry.breakdown || {}
  return Object.entries(bd).map(([k, v]) => ({
    desc: k.replace(/_/g, ' '),
    amount: v,
  }))
})

function formatTime(ts) {
  if (!ts) return '—'
  return new Date(ts).toLocaleString()
}
</script>

<style scoped>
.history-entry { border-bottom: 1px solid var(--color-border); padding: 8px 0; }
.history-head { display: flex; align-items: flex-start; gap: 8px; cursor: pointer; font-size: 12px; }
.dot { width: 8px; height: 8px; border-radius: 50%; background: var(--color-brand); margin-top: 4px; flex-shrink: 0; }
.head-main { flex: 1; display: flex; flex-wrap: wrap; gap: 6px; align-items: center; }
.trigger-badge {
  background: var(--color-surface); border: 1px solid var(--color-border);
  padding: 1px 6px; font-size: 10px; font-weight: 700; text-transform: uppercase;
}
.history-time, .history-user { color: var(--color-muted); }
.head-total { text-align: right; white-space: nowrap; }
.delta { display: block; font-size: 11px; }
.delta-up { color: #52c41a; }
.delta-down { color: #ff4d4f; }
.history-body { margin: 8px 0 0 16px; }
.line-row { display: flex; justify-content: space-between; font-size: 12px; padding: 3px 0; color: var(--color-muted); }
</style>
