<template>
  <div class="spaces-public">
    <!-- ═══════════════ HEADER ═══════════════ -->
    <section class="spaces-header">
      <h1 class="spaces-title">{{ t('spaces.title') }}</h1>
      <p class="spaces-subtext">{{ t('spaces.subtitle') }}</p>
    </section>

    <!-- ═══════════════ FILTER BAR ═══════════════ -->
    <section class="filter-bar">
      <div class="filter-inner">
        <div class="filter-group">
          <label class="filter-label">{{ t('spaces.filterCapacity') }}</label>
          <div class="capacity-range">
            <input type="number" v-model.number="filters.minCapacity" :placeholder="t('spaces.min')" min="1" class="filter-input capacity-input" />
            <span class="range-sep">–</span>
            <input type="number" v-model.number="filters.maxCapacity" :placeholder="t('spaces.max')" min="1" class="filter-input capacity-input" />
          </div>
        </div>

        <div class="filter-group">
          <label class="filter-label">{{ t('spaces.filterType') }}</label>
          <select v-model="filters.eventType" class="filter-input">
            <option value="">{{ t('spaces.allTypes') }}</option>
            <option v-for="type in eventTypeKeys" :key="type" :value="type">{{ t('spaces.eventTypes.' + type) }}</option>
          </select>
        </div>

        <div class="filter-group">
          <label class="filter-label">{{ t('spaces.filterDate') }}</label>
          <input type="date" v-model="filters.date" class="filter-input" />
        </div>

        <div class="filter-group filter-reset">
          <button class="reset-btn" @click="resetFilters">{{ t('spaces.clearFilters') }}</button>
        </div>
      </div>
    </section>

    <!-- ═══════════════ SPACES LIST ═══════════════ -->
    <section class="spaces-list">
      <div v-if="loading" class="loading-state">
        <div class="loading-spinner"></div>
        <p>{{ t('spaces.loadingSpaces') }}</p>
      </div>

      <div v-else-if="filteredSpaces.length === 0" class="empty-state">
        <p class="empty-icon">🏢</p>
        <p class="empty-text">{{ t('spaces.noMatch') }}</p>
        <button class="reset-btn" @click="resetFilters">{{ t('spaces.clearFilters') }}</button>
      </div>

      <div v-else class="spaces-cards">
        <div v-for="(space, idx) in filteredSpaces" :key="space.id" class="space-card stagger-card" :class="[`stagger-${idx + 1}`, roomColorClass(space.name)]">
          <div class="card-inner">
            <!-- CSS-illustrated room -->
            <div class="room-illustration" :class="roomColorClass(space.name)">
              <div class="room-floor"></div>
              <div class="room-wall room-wall-left"></div>
              <div class="room-wall room-wall-right"></div>
              <div class="room-wall room-wall-back"></div>
              <div class="room-stage"></div>
              <div class="room-seats">
                <div class="seat-row" v-for="r in 4" :key="r">
                  <div class="seat" v-for="s in 5" :key="s"></div>
                </div>
              </div>
              <div class="room-door"></div>
            </div>

            <!-- Card info -->
            <div class="card-details">
              <div class="card-header">
                <h2 class="card-room-name">{{ space.name }}</h2>
                <div class="card-badges">
                  <span class="badge floor-badge">🏢 {{ t('landing.floor', { n: space.floor }) }}</span>
                  <span class="badge cap-badge">👥 {{ space.capacity }}</span>
                  <span class="badge" :class="space.status === 'available' ? 'badge-available' : 'badge-unavailable'">
                    {{ space.status === "available" ? t('spaces.available') : t('spaces.unavailable') }}
                  </span>
                </div>
              </div>

              <!-- Amenities -->
              <div class="amenities-row">
                <span class="amenity-item">🎙 {{ t('spaces.amenities.av') }}</span>
                <span class="amenity-item">📶 {{ t('spaces.amenities.wifi') }}</span>
                <span class="amenity-item">🍽 {{ t('spaces.amenities.catering') }}</span>
                <span class="amenity-item">♿ {{ t('spaces.amenities.accessible') }}</span>
              </div>

              <!-- Mini calendar -->
              <div class="mini-calendar">
                <div class="calendar-header">
                  <button class="cal-nav" @click="prevMonth(space.id)" :title="t('common.prevMonth')">‹</button>
                  <span class="cal-month">{{ formatMonth(calendars[space.id]?.month, calendars[space.id]?.year) }}</span>
                  <button class="cal-nav" @click="nextMonth(space.id)" :title="t('common.nextMonth')">›</button>
                </div>
                <div class="calendar-weekdays">
                  <span v-for="(d, i) in weekdayLabels" :key="i" class="weekday">{{ d }}</span>
                </div>
                <div class="calendar-grid">
                  <div
                    v-for="day in getCalendarDays(space.id)"
                    :key="day.key"
                    class="cal-day"
                    :class="{
                      'cal-day-today': day.isToday,
                      'cal-day-booked': day.isBooked,
                      'cal-day-padding': day.isPadding,
                      'cal-day-available': !day.isPadding && !day.isBooked && !day.isToday,
                    }"
                    :title="day.isBooked ? t('spaces.booked') : day.isToday ? t('spaces.today') : ''"
                  >
                    {{ day.isPadding ? "" : day.num }}
                  </div>
                </div>
                <div class="calendar-legend">
                  <span class="legend-item"><span class="legend-dot available"></span> {{ t('spaces.available') }}</span>
                  <span class="legend-item"><span class="legend-dot today"></span> {{ t('spaces.today') }}</span>
                  <span class="legend-item"><span class="legend-dot booked"></span> {{ t('spaces.booked') }}</span>
                </div>
              </div>

              <!-- CTA -->
              <router-link :to="`/book?space=${space.id}`" class="book-btn">{{ t('spaces.bookSpace') }}</router-link>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import axios from "axios";

const { t, locale, tm } = useI18n();

const eventTypeKeys = ["conference", "gala", "workshop", "performance", "exhibition", "private"];

const weekdayLabels = computed(() => {
  const days = tm("calendar.weekdays");
  return Array.isArray(days) ? days.map((d) => String(d).charAt(0)) : ["M", "T", "W", "T", "F", "S", "S"];
});

const spaces = ref([]);
const loading = ref(true);
const availabilityData = ref({});

// Filter state
const filters = ref({
  minCapacity: null,
  maxCapacity: null,
  eventType: "",
  date: "",
});

// Calendar state per space
const calendars = ref({});

// Build initial calendar data for a space
function makeCalendarData(spaceId) {
  const now = new Date();
  return {
    spaceId,
    month: now.getMonth(),
    year: now.getFullYear(),
    bookedDates: [],
  };
}

// Fetch spaces
onMounted(async () => {
  try {
    const { data } = await axios.get("/api/public/spaces");
    spaces.value = Array.isArray(data) ? data : [];
  } catch (e) {
    spaces.value = [
      { id: 1, name: "Blue Room", capacity: 80, floor: 0, status: "available" },
      { id: 2, name: "Orange Room", capacity: 120, floor: 0, status: "available" },
      { id: 3, name: "Green Room", capacity: 60, floor: 1, status: "available" },
      { id: 4, name: "Yellow Room", capacity: 200, floor: 1, status: "available" },
    ];
  } finally {
    loading.value = false;
  }

  // Init calendars and fetch availability
  for (const space of spaces.value) {
    calendars.value[space.id] = makeCalendarData(space.id);
    fetchAvailability(space.id);
  }
});

async function fetchAvailability(spaceId) {
  const cal = calendars.value[spaceId];
  if (!cal) return;
  try {
    const year = cal.year;
    const month = cal.month + 1;
    const { data } = await axios.get(`/api/public/spaces/${spaceId}/availability`, {
      params: { month: month },
    });
    cal.bookedDates = data?.data?.booked_dates ?? [];
  } catch (e) {
    // Silent fail — booked dates will be empty
  }
}

// Calendar navigation
function prevMonth(spaceId) {
  const cal = calendars.value[spaceId];
  if (!cal) return;
  cal.month--;
  if (cal.month < 0) {
    cal.month = 11;
    cal.year--;
  }
  fetchAvailability(spaceId);
}

function nextMonth(spaceId) {
  const cal = calendars.value[spaceId];
  if (!cal) return;
  cal.month++;
  if (cal.month > 11) {
    cal.month = 0;
    cal.year++;
  }
  fetchAvailability(spaceId);
}

function formatMonth(month, year) {
  return new Date(year, month, 1).toLocaleDateString(locale.value, { month: "short", year: "numeric" });
}

function getCalendarDays(spaceId) {
  const cal = calendars.value[spaceId];
  if (!cal) return [];

  const year = cal.year;
  const month = cal.month;
  const today = new Date();
  const todayStr = `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, "0")}-${String(today.getDate()).padStart(2, "0")}`;

  const firstDay = new Date(year, month, 1);
  // Monday-based: getDay() returns 0=Sun -> convert to 0=Mon,6=Sun
  let startDow = firstDay.getDay() - 1;
  if (startDow < 0) startDow = 6;

  const daysInMonth = new Date(year, month + 1, 0).getDate();
  const days = [];

  // Padding before first day
  for (let i = 0; i < startDow; i++) {
    days.push({ key: `pad-${i}`, num: "", isPadding: true, isToday: false, isBooked: false });
  }

  // Actual days
  for (let d = 1; d <= daysInMonth; d++) {
    const dateStr = `${year}-${String(month + 1).padStart(2, "0")}-${String(d).padStart(2, "0")}`;
    days.push({
      key: `d-${d}`,
      num: d,
      isPadding: false,
      isToday: dateStr === todayStr,
      isBooked: cal.bookedDates.includes(dateStr),
    });
  }

  return days;
}

// Filters
const filteredSpaces = computed(() => {
  let result = spaces.value;

  if (filters.value.minCapacity) {
    result = result.filter((s) => s.capacity >= filters.value.minCapacity);
  }
  if (filters.value.maxCapacity) {
    result = result.filter((s) => s.capacity <= filters.value.maxCapacity);
  }
  // Event type / date filtering is informational — spaces themselves are
  // filtered by capacity and availability. Date-based filtering can be
  // passed through to the booking flow.

  return result;
});

function resetFilters() {
  filters.value = { minCapacity: null, maxCapacity: null, eventType: "", date: "" };
}

function roomColorClass(name) {
  const map = {
    "blue room": "room-blue",
    "orange room": "room-orange",
    "green room": "room-green",
    "yellow room": "room-yellow",
  };
  return map[(name || "").toLowerCase()] || "room-blue";
}
</script>

<style scoped>
.spaces-public {
  font-family: "Inter", sans-serif;
  background: var(--color-surface);
  min-height: 100vh;
}

/* ── HEADER ── */
.spaces-header {
  text-align: center;
  padding: 80px 32px 40px;
}
.spaces-title {
  font-size: 48px;
  font-weight: 800;
  color: var(--color-bg);
  margin-bottom: 16px;
}
.spaces-subtext {
  font-size: 16px;
  color: #666;
  line-height: 1.6;
  max-width: 600px;
  margin: 0 auto;
}

/* ── FILTER BAR ── */
.filter-bar {
  max-width: 1200px;
  margin: 0 auto 48px;
  padding: 0 32px;
}
.filter-inner {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  padding: 24px;
  display: flex;
  gap: 20px;
  align-items: flex-end;
  flex-wrap: wrap;
}
.filter-group {
  flex: 1;
  min-width: 160px;
}
.filter-label {
  display: block;
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 1px;
  margin-bottom: 8px;
  color: #555;
}
.filter-input {
  width: 100%;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  padding: 10px 14px;
  font-size: 14px;
  font-family: "Inter", sans-serif;
  border-radius: 0;
  outline: none;
}
.filter-input:focus {
  border-left: 4px solid var(--color-brand);
}
.capacity-range {
  display: flex;
  align-items: center;
  gap: 8px;
}
.capacity-input {
  flex: 1;
  min-width: 0;
}
.range-sep {
  font-weight: 800;
  color: var(--color-muted);
}
.filter-reset {
  min-width: auto;
  flex: 0;
}
.reset-btn {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  padding: 10px 20px;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  font-family: "Inter", sans-serif;
  transition: all 0.15s;
}
.reset-btn:hover {
  background: var(--color-bg);
  color: #fff;
}

/* ── SPACES LIST ── */
.spaces-list {
  padding: 0 32px 80px;
  max-width: 1200px;
  margin: 0 auto;
}
.spaces-cards {
  display: flex;
  flex-direction: column;
  gap: 32px;
}

.space-card {
  animation: cardSlideIn 500ms ease forwards;
  opacity: 0;
}

.stagger-1 {
  animation-delay: 50ms;
}
.stagger-2 {
  animation-delay: 150ms;
}
.stagger-3 {
  animation-delay: 250ms;
}
.stagger-4 {
  animation-delay: 350ms;
}

@keyframes cardSlideIn {
  from {
    opacity: 0;
    transform: translateY(30px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.card-inner {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  display: flex;
  gap: 0;
  min-height: 300px;
  overflow: hidden;
}
@media (max-width: 768px) {
  .card-inner {
    flex-direction: column;
  }
}

/* ── CSS ROOM ILLUSTRATION ── */
.room-illustration {
  width: 280px;
  min-width: 280px;
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
}
@media (max-width: 768px) {
  .room-illustration {
    width: 100%;
    height: 180px;
  }
}

/* Room color themes */
.room-blue .room-illustration {
  background: #1f6feb20;
}
.room-orange .room-illustration {
  background: #e8a02020;
}
.room-green .room-illustration {
  background: #06d6a020;
}
.room-yellow .room-illustration {
  background: #ffd23f20;
}

.room-floor {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 54%;
  background: linear-gradient(to bottom, #fff6 0%, #fff3 50%, #0001 100%);
  border-top: 2px solid rgba(0, 0, 0, 0.1);
}
.room-blue .room-floor {
  border-top-color: #1f6feb44;
}
.room-orange .room-floor {
  border-top-color: var(--color-brand-dim);
}
.room-green .room-floor {
  border-top-color: #06d6a044;
}
.room-yellow .room-floor {
  border-top-color: #ffd23f44;
}

.room-wall {
  position: absolute;
  bottom: 54%;
  background: rgba(0, 0, 0, 0.04);
}
.room-wall-left {
  left: 0;
  width: 18%;
  top: 10%;
  border-right: 2px solid rgba(0, 0, 0, 0.08);
}
.room-wall-right {
  right: 0;
  width: 18%;
  top: 10%;
  border-left: 2px solid rgba(0, 0, 0, 0.08);
}
.room-wall-back {
  left: 18%;
  right: 18%;
  top: 10%;
  height: 44%;
  border-bottom: 2px solid rgba(0, 0, 0, 0.06);
}

.room-stage {
  position: absolute;
  bottom: 54%;
  left: 22%;
  right: 22%;
  height: 8%;
  background: rgba(0, 0, 0, 0.08);
  border: 2px solid rgba(0, 0, 0, 0.12);
}

.room-seats {
  position: absolute;
  bottom: 4%;
  left: 22%;
  right: 22%;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.seat-row {
  display: flex;
  justify-content: space-around;
}
.seat {
  width: 14px;
  height: 10px;
  background: rgba(0, 0, 0, 0.15);
  border-radius: 2px 2px 0 0;
  border: 1px solid rgba(0, 0, 0, 0.1);
}

.room-door {
  position: absolute;
  bottom: 54%;
  right: 20%;
  width: 16px;
  height: 28px;
  background: rgba(0, 0, 0, 0.12);
  border: 2px solid rgba(0, 0, 0, 0.15);
  border-bottom: none;
}

/* ── CARD DETAILS ── */
.card-details {
  flex: 1;
  padding: 32px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}
.card-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}
.card-room-name {
  font-size: 26px;
  font-weight: 800;
  color: var(--color-bg);
}
.card-badges {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  align-items: center;
}
.floor-badge {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  padding: 4px 12px;
  font-size: 11px;
  font-weight: 700;
}
.cap-badge {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  padding: 4px 12px;
  font-size: 11px;
  font-weight: 700;
}
.badge-available {
  display: inline-block;
  padding: 4px 12px;
  font-size: 11px;
  font-weight: 700;
  border: 1px solid var(--color-header);
  text-transform: uppercase;
  letter-spacing: 0.5px;
  background: #06d6a0;
  color: var(--color-text);
}
.badge-unavailable {
  display: inline-block;
  padding: 4px 12px;
  font-size: 11px;
  font-weight: 700;
  border: 1px solid var(--color-header);
  text-transform: uppercase;
  letter-spacing: 0.5px;
  background: #ff3b3b;
  color: #fff;
}

/* Amenities */
.amenities-row {
  display: flex;
  gap: 20px;
  flex-wrap: wrap;
  padding: 16px 0;
  border-top: 2px solid #eee;
  border-bottom: 2px solid #eee;
}
.amenity-item {
  font-size: 13px;
  font-weight: 600;
  color: #444;
}

/* ── MINI CALENDAR ── */
.mini-calendar {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  padding: 16px;
  max-width: 300px;
}
.calendar-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
.cal-month {
  font-size: 13px;
  font-weight: 800;
  color: var(--color-bg);
}
.cal-nav {
  background: none;
  border: 1px solid var(--color-header);
  width: 26px;
  height: 26px;
  font-size: 16px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 800;
  color: var(--color-bg);
  font-family: "Inter", sans-serif;
  transition: all 0.1s;
}
.cal-nav:hover {
  background: var(--color-bg);
  color: #fff;
}
.calendar-weekdays {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 2px;
  margin-bottom: 4px;
}
.weekday {
  text-align: center;
  font-size: 10px;
  font-weight: 700;
  color: var(--color-muted);
  padding: 4px 0;
  text-transform: uppercase;
}
.calendar-grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 2px;
}
.cal-day {
  aspect-ratio: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 600;
  border: 1px solid transparent;
  cursor: default;
  color: var(--color-bg);
}
.cal-day-available {
  background: var(--color-surface);
  border-color: #e0e0e0;
}
.cal-day-today {
  background: var(--color-brand);
  color: #fff;
  border-color: var(--color-brand);
  font-weight: 800;
}
.cal-day-booked {
  background: repeating-linear-gradient(45deg, #ddd, #ddd 2px, #e8e8e8 2px, #e8e8e8 4px);
  color: #aaa;
  border-color: #ccc;
}
.cal-day-padding {
  background: transparent;
}

.calendar-legend {
  display: flex;
  gap: 16px;
  margin-top: 12px;
  justify-content: center;
}
.legend-item {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 10px;
  font-weight: 600;
  color: #777;
}
.legend-dot {
  width: 10px;
  height: 10px;
  display: block;
  border: 1px solid #000;
}
.legend-dot.available {
  background: var(--color-surface);
}
.legend-dot.today {
  background: var(--color-brand);
  border-color: var(--color-brand);
}
.legend-dot.booked {
  background: repeating-linear-gradient(45deg, #ddd, #ddd 2px, #e8e8e8 2px, #e8e8e8 4px);
}

/* ── BOOK BUTTON ── */
.book-btn {
  display: inline-block;
  background: var(--color-bg);
  color: #fff;
  border: 2px solid var(--color-bg);
  padding: 12px 28px;
  font-size: 14px;
  font-weight: 700;
  text-decoration: none;
  box-shadow: 4px 4px 0 var(--color-brand);
  transition: all 0.15s;
  text-align: center;
  align-self: flex-start;
  font-family: "Inter", sans-serif;
}
.book-btn:hover {
  box-shadow: 2px 2px 0 var(--color-brand);
  transform: translate(2px, 2px);
}

/* ── LOADING / EMPTY ── */
.loading-state {
  text-align: center;
  padding: 80px 0;
  color: var(--color-muted);
  font-weight: 600;
}
.loading-spinner {
  width: 40px;
  height: 40px;
  border: 3px solid #eee;
  border-top-color: var(--color-brand);
  border-radius: 50%;
  animation: spin 600ms linear infinite;
  margin: 0 auto 16px;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
.empty-state {
  text-align: center;
  padding: 80px 0;
}
.empty-icon {
  font-size: 48px;
  margin-bottom: 16px;
}
.empty-text {
  font-size: 16px;
  color: var(--color-muted);
  font-weight: 600;
  margin-bottom: 16px;
}
</style>
