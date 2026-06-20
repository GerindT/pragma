<template>
  <div
    :class="['cal-cell', display.cssClass, { 'cell-clickable': display.clickable, today: isToday }]"
    @click="onClick"
  >
    <span v-if="display.qty" class="qty-pill" :class="pillClass">{{ display.qty }}</span>
    <span v-else-if="display.planned" class="qty-pill pill-planned">{{ display.planned }}</span>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  spaceId: { type: Number, required: true },
  date: { type: String, required: true },
  label: { type: String, required: true },
  isToday: { type: Boolean, default: false },
  lookup: { type: Function, required: true },
})

const emit = defineEmits(['activate'])

const display = computed(() => props.lookup(props.spaceId, props.date, props.label))

const pillClass = computed(() => {
  switch (display.value.cssClass) {
    case 'cell-over': return 'pill-over'
    case 'cell-low': return 'pill-low'
    case 'cell-overdue': return 'pill-overdue'
    case 'cell-planned': return 'pill-planned'
    default: return 'pill-deployed'
  }
})

function onClick() {
  if (display.value.clickable) {
    emit('activate', display.value)
  }
}
</script>

<style scoped>
.cal-cell {
  flex: 1;
  min-width: 72px;
  min-height: 48px;
  padding: 6px 4px;
  border-right: 1px solid var(--color-gray-300);
  background: var(--color-white);
  display: flex;
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
}

.cal-cell.today {
  background: var(--color-cream);
}

.cal-cell.cell-clickable {
  cursor: pointer;
}

.cal-cell.cell-clickable:hover {
  background: var(--color-orange-light);
}

.cal-cell.cell-clickable:hover .qty-pill {
  transform: scale(1.05);
}

.qty-pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 30px;
  padding: 3px 9px;
  font-size: 12px;
  font-weight: 800;
  line-height: 1.2;
  border: 2px solid var(--color-black);
  transition: transform 0.12s ease;
}

.pill-deployed {
  background: var(--color-green);
  color: var(--color-black);
}

.pill-planned {
  background: var(--color-yellow);
  color: var(--color-black);
  border-style: dashed;
}

.pill-low {
  background: var(--color-yellow);
  color: var(--color-black);
}

.pill-over,
.pill-overdue {
  background: #ffe5ea;
  color: var(--color-red);
  border-color: var(--color-red);
}

.cell-overdue {
  background: #fff5f7;
}
</style>
