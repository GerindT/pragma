<template>
  <div class="card">
    <h3>{{ t('admin.eventDetail.quote') }}</h3>

    <div class="quote-lines">
      <div v-for="(item, i) in quoteLines" :key="i" class="quote-row">
        <span>{{ item.label }}</span>
        <span>€{{ item.amount.toFixed(2) }}</span>
      </div>
      <div class="quote-row quote-subtotal" v-if="subtotal > 0 && staffFee > 0">
        <span>{{ t('admin.eventDetail.subtotal') }}</span>
        <span>€{{ subtotal.toFixed(2) }}</span>
      </div>
      <div class="quote-row" v-if="staffFee > 0">
        <span>{{ t('admin.eventDetail.staffFee') }}</span>
        <span>€{{ staffFee.toFixed(2) }}</span>
      </div>
      <div class="quote-row quote-total">
        <strong>{{ t('common.total') }}</strong>
        <strong>€{{ total.toFixed(2) }}</strong>
      </div>
    </div>

    <div class="quote-actions">
      <button class="btn-primary btn-sm" @click="$emit('export')">{{ t('admin.eventDetail.exportQuotePdf') }}</button>
      <button class="btn-ghost btn-sm" :disabled="recalculating" @click="onRecalc">
        {{ recalculating ? t('common.loading') : t('admin.eventDetail.recalculate') }}
      </button>
    </div>

    <div v-if="history.length" class="quote-history">
      <h4>{{ t('admin.eventDetail.quoteHistory') }}</h4>
      <QuoteHistoryEntry
        v-for="(entry, i) in historyReversed"
        :key="i"
        :entry="entry"
        :previous-total="previousTotal(i)"
      />
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEventStore } from '../../stores/events.js'
import QuoteHistoryEntry from './QuoteHistoryEntry.vue'

const props = defineProps({
  eventId: { type: Number, required: true },
  quoteTotal: { type: Number, default: 0 },
  quoteBreakdown: { type: [String, Object], default: '{}' },
  quoteHistory: { type: [String, Array], default: '[]' },
})

const emit = defineEmits(['export'])
const { t } = useI18n()
const eventStore = useEventStore()
const recalculating = ref(false)

const breakdown = computed(() => {
  const raw = props.quoteBreakdown
  if (!raw || raw === '{}') return {}
  try {
    return typeof raw === 'string' ? JSON.parse(raw) : raw
  } catch {
    return {}
  }
})

const quoteLines = computed(() => {
  const bd = breakdown.value
  const keys = Object.keys(bd).filter((k) => k !== 'staff_fee')
  if (!keys.length) {
    return [{ label: t('admin.eventDetail.noQuoteYet'), amount: 0 }]
  }
  return keys.map((k) => ({
    label: k.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase()),
    amount: Number(bd[k]) || 0,
  }))
})

const staffFee = computed(() => Number(breakdown.value.staff_fee) || 0)
const subtotal = computed(() => quoteLines.value.reduce((s, l) => s + l.amount, 0))
const total = computed(() => props.quoteTotal || subtotal.value + staffFee.value)

const history = computed(() => {
  const raw = props.quoteHistory
  if (!raw || raw === '[]') return []
  try {
    return typeof raw === 'string' ? JSON.parse(raw) : raw
  } catch {
    return []
  }
})

const historyReversed = computed(() => [...history.value].reverse())

function previousTotal(reversedIndex) {
  const chronological = history.value
  const idx = chronological.length - 1 - reversedIndex
  if (idx <= 0) return null
  return chronological[idx - 1]?.total ?? null
}

async function onRecalc() {
  recalculating.value = true
  try {
    await eventStore.recalculateQuote(props.eventId)
  } finally {
    recalculating.value = false
  }
}
</script>

<style scoped>
.card h3 { font-size: 15px; font-weight: 800; margin-bottom: 14px; }
.quote-lines { display: flex; flex-direction: column; gap: 8px; }
.quote-row { display: flex; justify-content: space-between; padding: 6px 0; border-bottom: 1px solid var(--color-border); font-size: 13px; }
.quote-subtotal { color: var(--color-muted); }
.quote-total { border-top: 1px solid var(--color-header); margin-top: 4px; padding-top: 10px; font-size: 15px; }
.quote-actions { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 12px; }
.quote-history { margin-top: 16px; border-top: 1px solid var(--color-border); padding-top: 12px; }
.quote-history h4 { font-size: 12px; font-weight: 700; margin-bottom: 8px; color: var(--color-muted); text-transform: uppercase; }
</style>
