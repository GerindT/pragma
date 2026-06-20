<template>
  <div class="calendar">
    <div class="cal-header">
      <button class="cal-nav" :disabled="!canGoPrev" @click="prevMonth" :aria-label="t('common.prevMonth')">‹</button>
      <div class="cal-title">{{ monthLabel }}</div>
      <button class="cal-nav" :disabled="!canGoNext" @click="nextMonth" :aria-label="t('common.nextMonth')">›</button>
    </div>
    <div class="cal-weekdays">
      <span v-for="w in weekdays" :key="w">{{ w }}</span>
    </div>
    <div class="cal-grid">
      <button
        v-for="(cell, i) in cells"
        :key="i"
        type="button"
        class="cal-cell"
        :class="cellClasses(cell)"
        :disabled="!cell || cell.disabled"
        @click="cell && !cell.disabled && pick(cell.iso)"
      >
        <template v-if="cell">{{ cell.day }}</template>
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from "vue";
import { useI18n } from "vue-i18n";
import { formatMonthYear } from "../utils/format";

const { t, tm } = useI18n();

const props = defineProps({
  modelValue: { type: String, default: "" },
  minDate: { type: String, default: "" },
  maxDate: { type: String, default: "" },
  markedDates: { type: Array, default: () => [] },
});

const emit = defineEmits(["update:modelValue", "pick"]);

const weekdays = computed(() => tm('calendar.weekdays'));

const now = new Date();
const todayIso = toIso(now);

const viewYear = ref(now.getFullYear());
const viewMonth = ref(now.getMonth());

function toIso(d) {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

function parseIso(iso) {
  const [y, m, d] = iso.split("-").map(Number);
  return new Date(y, m - 1, d);
}

const monthLabel = computed(() => formatMonthYear(viewYear.value, viewMonth.value));

const minBound = computed(() => (props.minDate ? parseIso(props.minDate) : new Date(now.getFullYear(), now.getMonth(), now.getDate())));
const maxBound = computed(() => (props.maxDate ? parseIso(props.maxDate) : null));

const canGoPrev = computed(() => {
  const prev = new Date(viewYear.value, viewMonth.value - 1, 1);
  const min = minBound.value;
  return prev.getFullYear() > min.getFullYear() || (prev.getFullYear() === min.getFullYear() && prev.getMonth() >= min.getMonth());
});

const canGoNext = computed(() => {
  if (!maxBound.value) return true;
  const next = new Date(viewYear.value, viewMonth.value + 1, 1);
  const max = maxBound.value;
  return next.getFullYear() < max.getFullYear() || (next.getFullYear() === max.getFullYear() && next.getMonth() <= max.getMonth());
});

const markedSet = computed(() => new Set(props.markedDates || []));

const cells = computed(() => {
  const first = new Date(viewYear.value, viewMonth.value, 1);
  const startOffset = (first.getDay() + 6) % 7;
  const daysInMonth = new Date(viewYear.value, viewMonth.value + 1, 0).getDate();
  const out = [];
  for (let i = 0; i < startOffset; i++) out.push(null);
  for (let d = 1; d <= daysInMonth; d++) {
    const date = new Date(viewYear.value, viewMonth.value, d);
    const iso = toIso(date);
    const beforeMin = date < minBound.value;
    const afterMax = maxBound.value ? date > maxBound.value : false;
    out.push({ day: d, iso, disabled: beforeMin || afterMax });
  }
  return out;
});

function cellClasses(cell) {
  if (!cell) return { blank: true };
  return {
    today: cell.iso === todayIso,
    selected: cell.iso === props.modelValue,
    marked: markedSet.value.has(cell.iso),
    disabled: cell.disabled,
  };
}

watch(
  () => props.modelValue,
  (iso) => {
    if (!iso) return;
    const d = parseIso(iso);
    viewYear.value = d.getFullYear();
    viewMonth.value = d.getMonth();
  },
  { immediate: true },
);

function prevMonth() {
  if (!canGoPrev.value) return;
  if (viewMonth.value === 0) {
    viewMonth.value = 11;
    viewYear.value--;
  } else viewMonth.value--;
}

function nextMonth() {
  if (!canGoNext.value) return;
  if (viewMonth.value === 11) {
    viewMonth.value = 0;
    viewYear.value++;
  } else viewMonth.value++;
}

function pick(iso) {
  emit("update:modelValue", iso);
  emit("pick", iso);
}
</script>

<style scoped>
.calendar {
  background: #fff;
  border: 2px solid #000;
  box-shadow: 4px 4px 0 #000;
  padding: 16px;
  width: 100%;
  max-width: 360px;
}
.cal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
.cal-title {
  font-weight: 800;
  font-size: 16px;
}
.cal-nav {
  width: 34px;
  height: 34px;
  border: 2px solid #000;
  background: #fff;
  font-size: 18px;
  font-weight: 800;
  cursor: pointer;
  line-height: 1;
}
.cal-nav:hover:not(:disabled) {
  background: #ff6b35;
  color: #fff;
}
.cal-nav:disabled {
  opacity: 0.3;
  cursor: default;
}
.cal-weekdays {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 4px;
  margin-bottom: 6px;
}
.cal-weekdays span {
  text-align: center;
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  color: #888;
}
.cal-grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 4px;
}
.cal-cell {
  aspect-ratio: 1;
  border: 2px solid transparent;
  background: #f5f0e8;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  font-family: "Inter", sans-serif;
  position: relative;
}
.cal-cell.blank {
  background: transparent;
  cursor: default;
}
.cal-cell:hover:not(:disabled):not(.blank) {
  border-color: #ff6b35;
}
.cal-cell.today {
  border-color: #0d0d0d;
}
.cal-cell.selected {
  background: #ff6b35;
  color: #fff;
  border-color: #0d0d0d;
}
.cal-cell.marked:not(.selected)::after {
  content: "";
  position: absolute;
  bottom: 4px;
  left: 50%;
  transform: translateX(-50%);
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #ff6b35;
}
.cal-cell.disabled {
  opacity: 0.25;
  cursor: not-allowed;
}
</style>
