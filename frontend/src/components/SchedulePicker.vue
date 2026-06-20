<template>
  <div class="schedule-picker">
    <div class="date-toolbar">
      <div v-if="dateChips.length" class="date-chips">
        <span class="date-chips-label">{{ t('schedule.dates') }}</span>
        <button
          v-for="d in dateChips"
          :key="d"
          type="button"
          class="date-chip"
          :class="{ active: d === activeDate, filled: hasSelectionsFor(d) }"
          @click="focusDate(d)"
        >
          {{ fmtChip(d) }}
        </button>
      </div>
      <div class="add-date">
        <label for="add-date-input">{{ t('schedule.addDate') }}</label>
        <input
          id="add-date-input"
          type="date"
          class="date-input"
          :min="minDate"
          :max="maxDate"
          :value="addDateValue"
          @change="onAddDateInput"
        />
      </div>
    </div>

    <div class="schedule-split">
      <div class="schedule-cal">
        <CalendarPicker
          v-model="activeDate"
          :min-date="minDate"
          :max-date="maxDate"
          :marked-dates="markedDates"
          @pick="onPickDate"
        />
        <p class="hint">{{ t('schedule.hint') }}</p>
      </div>

      <div class="schedule-slots">
        <template v-if="activeDate">
          <h3>{{ fmtDay(activeDate) }}</h3>
          <p v-if="!slots.length" class="muted">{{ t('schedule.noSlots') }}</p>
          <div v-else class="slot-buttons">
            <button
              v-for="sl in slots"
              :key="sl.label"
              type="button"
              class="slot-btn"
              :class="{ on: isSelected(activeDate, sl.label), taken: isTaken(activeDate, sl.label) }"
              :disabled="isTaken(activeDate, sl.label)"
              @click="toggle(activeDate, sl)"
            >
              {{ sl.label }}<br /><small>{{ sl.start_time }}–{{ sl.end_time }}</small>
            </button>
          </div>
        </template>
        <div v-else class="empty-slots">
          <p>{{ t('schedule.pickDate') }}</p>
        </div>
      </div>
    </div>

    <div v-if="summary.length" class="selection-summary">
      <h4>{{ t('schedule.yourSelections') }}</h4>
      <ul>
        <li v-for="(row, i) in summary" :key="i">
          {{ fmtDay(row.date) }} · {{ row.label }} ({{ row.start_time }}–{{ row.end_time }})
          <button type="button" class="link-btn" @click="remove(row.date, row.label, row.allday)">{{ t('common.remove') }}</button>
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup>
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import CalendarPicker from "./CalendarPicker.vue";
import { formatDayShort, formatDayChip } from "../utils/format";

const { t } = useI18n();

const props = defineProps({
  slots: { type: Array, default: () => [] },
  takenSet: { type: Object, default: () => new Set() },
  minDate: { type: String, default: "" },
  maxDate: { type: String, default: "" },
  selections: { type: Object, default: () => ({}) },
});

const activeDate = defineModel("activeDate", { type: String, default: "" });
const emit = defineEmits(["toggle", "remove", "pick"]);

function fmtDay(iso) {
  return formatDayShort(iso);
}

function fmtChip(iso) {
  return formatDayChip(iso);
}

function hasSelectionsFor(date) {
  const sel = props.selections[date];
  return !!(sel && Object.values(sel).some(Boolean));
}

function focusDate(iso) {
  activeDate.value = iso;
  emit("pick", iso);
}

function onAddDateInput(e) {
  const iso = e.target.value;
  if (!iso) return;
  focusDate(iso);
}

const markedDates = computed(() =>
  Object.entries(props.selections)
    .filter(([, sel]) => sel && Object.values(sel).some(Boolean))
    .map(([d]) => d),
);

const dateChips = computed(() => {
  const set = new Set(Object.keys(props.selections));
  if (activeDate.value) set.add(activeDate.value);
  return [...set].sort();
});

const addDateValue = computed(() => activeDate.value || "");

const summary = computed(() => {
  const out = [];
  for (const [date, sel] of Object.entries(props.selections)) {
    if (sel?.__allday) {
      out.push({ date, label: t('common.fullDay'), start_time: "", end_time: "", allday: true });
      continue;
    }
    for (const sl of props.slots) {
      if (sel?.[sl.label]) {
        out.push({ date, label: sl.label, start_time: sl.start_time, end_time: sl.end_time });
      }
    }
  }
  return out.sort((a, b) => a.date.localeCompare(b.date));
});

function onPickDate(iso) {
  activeDate.value = iso;
  emit("pick", iso);
}

function isTaken(date, label) {
  return props.takenSet.has(`${date}|${label}`);
}

function isSelected(date, label) {
  return !!props.selections[date]?.[label];
}

function toggle(date, slot) {
  emit("toggle", { date, slot });
}

function remove(date, label, allday) {
  emit("remove", { date, label, allday });
}

defineExpose({ summary });
</script>

<style scoped>
.schedule-picker {
  display: flex;
  flex-direction: column;
  gap: 20px;
}
.date-toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
  border: 2px solid #000;
  background: #faf7f1;
}
.date-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
.date-chips-label {
  font-size: 12px;
  font-weight: 800;
  text-transform: uppercase;
  color: #666;
}
.date-chip {
  border: 2px solid #000;
  background: #fff;
  padding: 6px 12px;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
  font-family: inherit;
}
.date-chip.active {
  background: #ff6b35;
  color: #fff;
}
.date-chip.filled:not(.active) {
  border-color: #ff6b35;
}
.date-chip:hover:not(.active) {
  background: #fff5ef;
}
.add-date {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}
.add-date label {
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
}
.date-input {
  border: 2px solid #000;
  padding: 6px 10px;
  font-size: 13px;
  font-family: inherit;
  background: #fff;
}
.schedule-split {
  display: grid;
  grid-template-columns: minmax(280px, 360px) 1fr;
  gap: 24px;
  align-items: start;
}
.schedule-slots {
  border: 2px solid #000;
  padding: 20px;
  min-height: 280px;
  background: #faf7f1;
}
.schedule-slots h3 {
  font-size: 18px;
  font-weight: 800;
  margin-bottom: 14px;
}
.slot-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}
.slot-btn {
  border: 2px solid #000;
  background: #fff;
  padding: 10px 16px;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  text-align: center;
  line-height: 1.35;
  min-width: 120px;
}
.slot-btn small {
  font-weight: 500;
  color: #666;
}
.slot-btn.on {
  background: #ff6b35;
  color: #fff;
}
.slot-btn.on small {
  color: #ffe;
}
.slot-btn.taken {
  background: #e5e5e5;
  color: #999;
  cursor: not-allowed;
  text-decoration: line-through;
}
.empty-slots {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 200px;
  color: #888;
  font-weight: 600;
  text-align: center;
}
.hint {
  font-size: 12px;
  color: #666;
  margin-top: 10px;
  line-height: 1.4;
}
.muted {
  color: #888;
}
.selection-summary {
  border: 2px solid #000;
  padding: 16px;
  background: #fff;
}
.selection-summary h4 {
  font-size: 14px;
  font-weight: 800;
  margin-bottom: 10px;
  text-transform: uppercase;
}
.selection-summary ul {
  list-style: none;
  padding: 0;
  margin: 0;
  font-size: 13px;
}
.selection-summary li {
  padding: 6px 0;
  border-bottom: 1px solid #eee;
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
}
.link-btn {
  background: none;
  border: none;
  color: #ff6b35;
  font-weight: 700;
  cursor: pointer;
  font-size: 12px;
  text-decoration: underline;
}
@media (max-width: 768px) {
  .schedule-split {
    grid-template-columns: 1fr;
  }
}
</style>
