<template>
  <section>
    <Breadcrumb />

    <!-- TOP BAR: search + category tabs + actions -->
    <div class="top-bar">
      <h2 class="page-title">{{ t('admin.inventory.title') }}</h2>
      <div class="view-toggle">
        <button :class="['toggle-btn', { active: viewMode === 'table' }]" @click="viewMode = 'table'">{{ t('admin.inventory.viewTable') }}</button>
        <button :class="['toggle-btn', { active: viewMode === 'calendar' }]" @click="viewMode = 'calendar'">{{ t('admin.inventory.viewCalendar') }}</button>
      </div>
      <input v-model="searchQuery" type="text" :placeholder="t('admin.inventory.search')" class="search-input" />
      <div v-if="viewMode === 'table'" class="category-tabs">
        <button v-for="cat in categories" :key="cat" :class="['cat-tab', { active: activeCategory === cat }]" @click="activeCategory = cat">
          {{ cat }}
        </button>
      </div>
      <button class="btn-primary" @click="openCreate">{{ t('admin.inventory.addAsset') }}</button>
      <button class="btn-primary" @click="exportExcel">{{ t('admin.inventory.exportExcel') }}</button>
    </div>

    <!-- SUMMARY CARDS -->
    <div v-if="viewMode === 'table'" class="summary-row">
      <div v-for="cat in displayCats" :key="cat" class="summary-card">
        <span class="summary-label">{{ cat }}</span>
        <span class="summary-count">{{ getCatTotal(cat) }}</span>
        <span class="summary-avail">{{ getCatAvailable(cat) }} available</span>
      </div>
    </div>

    <!-- BULK ACTIONS BAR -->
    <div v-if="viewMode === 'table' && selectedIds.size > 0" class="bulk-bar">
      <span class="bulk-count">{{ selectedIds.size }} selected</span>
      <select v-model="bulkCondition" class="bulk-select">
        <option value="">Bulk Update Condition…</option>
        <option>Good</option>
        <option>Fair</option>
        <option>Poor</option>
      </select>
      <button class="btn-primary btn-sm" :disabled="!bulkCondition" @click="applyBulkCondition">Apply Condition</button>
      <input v-model="bulkLocation" type="text" placeholder="Bulk Update Location…" class="bulk-location-input" />
      <button class="btn-primary btn-sm" :disabled="!bulkLocation" @click="applyBulkLocation">Apply Location</button>
      <button class="btn-ghost btn-sm" @click="clearSelection">Clear</button>
    </div>

    <!-- MAIN TABLE -->
    <div v-if="viewMode === 'table'" class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th class="col-chk">
              <input type="checkbox" :checked="allSelected" @change="toggleSelectAll" />
            </th>
            <th>Asset Name</th>
            <th>Category</th>
            <th>Total</th>
            <th>Available</th>
            <th>Reserved</th>
            <th>Location</th>
            <th>Condition</th>
            <th>Last Updated</th>
            <th class="col-actions">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in filteredItems" :key="a.id" :class="{ 'row-editing': editingRow === a.id }">
            <!-- Checkbox -->
            <td>
              <input type="checkbox" :checked="selectedIds.has(a.id)" @change="toggleSelect(a.id)" />
            </td>

            <!-- Name -->
            <td class="name-cell">{{ a.name }}</td>

            <!-- Category -->
            <td>{{ a.category || "—" }}</td>

            <!-- Total Qty (inline-editable) -->
            <td class="editable-cell" @click="startEdit(a, 'quantity')">
              <span v-if="editingRow !== a.id || editingField !== 'quantity'">
                {{ a.quantity }}
              </span>
              <input v-else ref="editInput" v-model.number="editValue" type="number" min="0" class="inline-input" @keyup.enter="saveEdit(a)" @keyup.escape="cancelEdit" />
            </td>

            <!-- Available (derived, read-only) -->
            <td>
              <span :class="{ 'low-stock': a.available < 5 }">{{ a.available }}</span>
            </td>

            <!-- Reserved (computed) -->
            <td>{{ Math.max(0, a.quantity - a.available) }}</td>

            <!-- Location -->
            <td>{{ a.space_id || "—" }}</td>

            <!-- Condition badge (click to cycle) -->
            <td>
              <span :class="['condition-badge', conditionBadgeClass(a)]" @click.stop="cycleCondition(a)">
                {{ a.condition || "Good" }}
              </span>
            </td>

            <!-- Last Updated -->
            <td class="date-cell">{{ formatDate(a.updated_at) }}</td>

            <!-- Actions -->
            <td class="actions-cell">
              <template v-if="editingRow === a.id">
                <button class="btn-primary btn-sm" @click="saveEdit(a)">Save</button>
                <button class="btn-ghost btn-sm" @click="cancelEdit">Cancel</button>
              </template>
              <template v-else>
                <button class="btn-primary btn-sm" @click="startEdit(a, 'quantity')">Edit</button>
                <button class="btn-ghost btn-sm" @click="deleteAsset(a)">Delete</button>
                <button class="btn-ghost btn-sm" @click="openReservations(a)">View Reservations</button>
              </template>
            </td>
          </tr>
          <tr v-if="filteredItems.length === 0">
            <td colspan="10" class="empty-cell">
              {{ store.items.length === 0 ? "No inventory items" : "No items match your filters" }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <MaterialLogisticsCalendar
      v-if="viewMode === 'calendar'"
      ref="calendarRef"
      v-model:date-from="calendarFrom"
      v-model:date-to="calendarTo"
    />

    <!-- ============ CREATE ASSET MODAL ============ -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal-box">
        <h3>{{ t('admin.inventory.newAsset') }}</h3>
        <form @submit.prevent="handleCreate">
          <div class="form-group">
            <label>Name</label>
            <input v-model="form.name" required />
          </div>
          <div class="form-group">
            <label>Category</label>
            <input v-model="form.category" />
          </div>
          <div class="form-row">
            <div class="form-group">
              <label>Total Quantity</label>
              <input v-model.number="form.quantity" type="number" min="0" />
            </div>
            <div class="form-group">
              <label>Available</label>
              <input v-model.number="form.available" type="number" min="0" />
            </div>
          </div>
          <div class="form-group">
            <label>Condition</label>
            <select v-model="form.condition" class="form-select">
              <option>Good</option>
              <option>Fair</option>
              <option>Poor</option>
            </select>
          </div>
          <div class="form-group">
            <label>Location (Space ID)</label>
            <input v-model="form.space_id" />
          </div>
          <div class="form-actions">
            <button type="submit" class="btn-primary">Create</button>
            <button type="button" class="btn-ghost" @click="showModal = false">Cancel</button>
          </div>
        </form>
      </div>
    </div>

    <!-- ============ VIEW RESERVATIONS MODAL ============ -->
    <div v-if="resModal" class="modal-overlay" @click.self="closeReservations">
      <div class="modal-box modal-wide">
        <div class="modal-header">
          <h3>Reservations: {{ resAsset?.name }}</h3>
          <button class="btn-ghost btn-sm modal-close-btn" @click="closeReservations">✕</button>
        </div>

        <!-- Modal Tabs -->
        <div class="modal-tabs">
          <button
            :class="['modal-tab', { active: resTab === 'events' }]"
            @click="
              resTab = 'events';
              fetchReservations();
            "
          >
            Events
          </button>
          <button
            :class="['modal-tab', { active: resTab === 'movements' }]"
            @click="
              resTab = 'movements';
              fetchMovements();
            "
          >
            Movement History
          </button>
        </div>

        <!-- Events Tab -->
        <div v-if="resTab === 'events'" class="res-tab-content">
          <div v-if="reservationsLoading" class="res-loading">Loading…</div>
          <div v-else-if="reservations.length === 0" class="res-empty">No events reference this asset.</div>
          <table v-else class="data-table res-table">
            <thead>
              <tr>
                <th>Event</th>
                <th>Date</th>
                <th>Qty Reserved</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(r, i) in reservations" :key="i">
                <td>{{ r.event_name || "—" }}</td>
                <td>{{ r.start_date || "—" }}</td>
                <td>{{ r.quantity || 1 }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Movement History Tab -->
        <div v-if="resTab === 'movements'" class="res-tab-content">
          <div v-if="movementsLoading" class="res-loading">Loading…</div>
          <div v-else-if="movements.length === 0" class="res-empty">No movement history recorded.</div>
          <div v-else class="movement-timeline">
            <div v-for="(m, i) in movements" :key="i" class="timeline-item">
              <div class="timeline-dot"></div>
              <div class="timeline-content">
                <div class="timeline-loc">{{ m.from_location || "—" }} → {{ m.to_location || "—" }}</div>
                <div class="timeline-meta">{{ formatDate(m.moved_at || m.timestamp) }}<span v-if="m.reason"> — {{ m.reason }}</span></div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, reactive, computed, onMounted, nextTick } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useAssetStore } from "../stores/assets";
import { useWebSocket } from "../ws";
import axios from "axios";
import Breadcrumb from "../components/Breadcrumb.vue";
import MaterialLogisticsCalendar from "../components/inventory/MaterialLogisticsCalendar.vue";
import { defaultCalendarRange } from "../utils/eventDisplay.js";

const { t } = useI18n();

// ── Store & Router ──────────────────────────────────────────────
const store = useAssetStore();
const router = useRouter();
const { on: wsOn } = useWebSocket();

const viewMode = ref("table");
const calendarFrom = ref(defaultCalendarRange().from);
const calendarTo = ref(defaultCalendarRange().to);
const calendarRef = ref(null);

// ── Category mapping ────────────────────────────────────────────
const displayCats = ["Seating", "Tables", "AV Equipment", "Presentation", "Other"];
const categories = ["All", ...displayCats];

function getCatGroup(cat) {
  if (!cat) return "Other";
  const c = cat.toLowerCase();
  if (c === "furniture") return ["Seating", "Tables"];
  if (c === "audio" || c === "visual" || c === "electronics") return "AV Equipment";
  if (c === "office") return "Presentation";
  if (c === "cables") return "Other";
  // Try substring matches
  if (c.includes("chair") || c.includes("stool") || c.includes("bench") || c.includes("sofa")) return "Seating";
  if (c.includes("table") || c.includes("desk")) return "Tables";
  if (c.includes("mic") || c.includes("speaker") || c.includes("projector") || c.includes("screen") || c.includes("camera") || c.includes("av") || c.includes("audio") || c.includes("video")) return "AV Equipment";
  if (c.includes("present") || c.includes("whiteboard") || c.includes("flip") || c.includes("stand") || c.includes("podium")) return "Presentation";
  return "Other";
}

function assetBelongsToCat(asset, cat) {
  const groups = getCatGroup(asset.category);
  if (Array.isArray(groups)) return groups.includes(cat);
  return groups === cat;
}

// ── Search & Filter ─────────────────────────────────────────────
const searchQuery = ref("");
const activeCategory = ref("All");

const filteredItems = computed(() => {
  let items = store.items;
  // Category filter
  if (activeCategory.value !== "All") {
    items = items.filter((a) => assetBelongsToCat(a, activeCategory.value));
  }
  // Search filter
  const q = searchQuery.value.toLowerCase().trim();
  if (q) {
    items = items.filter((a) => a.name?.toLowerCase().includes(q));
  }
  return items;
});

// ── Summary card helpers ────────────────────────────────────────
function getCatTotal(cat) {
  return store.items.filter((a) => assetBelongsToCat(a, cat)).reduce((s, a) => s + (a.quantity || 0), 0);
}
function getCatAvailable(cat) {
  return store.items.filter((a) => assetBelongsToCat(a, cat)).reduce((s, a) => s + (a.available || 0), 0);
}

// ── Inline editing ──────────────────────────────────────────────
const editingRow = ref(null);
const editingField = ref(null); // 'quantity' | 'available'
const editValue = ref(0);

function startEdit(asset, field) {
  if (editingRow.value === asset.id && editingField.value === field) return; // already editing this cell
  editingRow.value = asset.id;
  editingField.value = field;
  editValue.value = field === "quantity" ? asset.quantity : asset.available;
  nextTick(() => {
    // Focus the input that just appeared
    const inputs = document.querySelectorAll(".inline-input");
    if (inputs.length) inputs[inputs.length - 1]?.focus();
  });
}

async function saveEdit(asset) {
  const updates = { ...asset };
  if (editingField.value === "quantity") {
    updates.quantity = editValue.value;
    // Ensure available ≤ quantity
    if (updates.available > updates.quantity) updates.available = updates.quantity;
  } else if (editingField.value === "available") {
    updates.available = Math.min(editValue.value, asset.quantity);
  }
  await store.update(asset.id, updates);
  cancelEdit();
}

function cancelEdit() {
  editingRow.value = null;
  editingField.value = null;
  editValue.value = 0;
}

// ── Condition cycling ───────────────────────────────────────────
const conditionOrder = ["Good", "Fair", "Poor"];

function conditionBadgeClass(asset) {
  const cond = asset.condition || "Good";
  if (cond === "Good") return "cond-good";
  if (cond === "Fair") return "cond-fair";
  return "cond-poor";
}

async function cycleCondition(asset) {
  const current = asset.condition || "Good";
  const idx = conditionOrder.indexOf(current);
  const next = conditionOrder[(idx + 1) % conditionOrder.length];
  await store.update(asset.id, { ...asset, condition: next });
}

// ── Bulk selection & actions ────────────────────────────────────
const selectedIds = ref(new Set());
const bulkCondition = ref("");
const bulkLocation = ref("");

const allSelected = computed(() => filteredItems.value.length > 0 && filteredItems.value.every((a) => selectedIds.value.has(a.id)));

function toggleSelect(id) {
  const next = new Set(selectedIds.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  selectedIds.value = next;
}

function toggleSelectAll() {
  if (allSelected.value) {
    selectedIds.value = new Set();
  } else {
    selectedIds.value = new Set(filteredItems.value.map((a) => a.id));
  }
}

function clearSelection() {
  selectedIds.value = new Set();
  bulkCondition.value = "";
  bulkLocation.value = "";
}

async function applyBulkCondition() {
  if (!bulkCondition.value) return;
  const ids = [...selectedIds.value];
  for (const id of ids) {
    const asset = store.items.find((a) => a.id === id);
    if (asset) {
      await store.update(id, { ...asset, condition: bulkCondition.value });
    }
  }
  clearSelection();
}

async function applyBulkLocation() {
  if (!bulkLocation.value) return;
  const ids = [...selectedIds.value];
  for (const id of ids) {
    const asset = store.items.find((a) => a.id === id);
    if (asset) {
      await store.update(id, { ...asset, space_id: bulkLocation.value });
    }
  }
  clearSelection();
}

// ── Delete ──────────────────────────────────────────────────────
async function deleteAsset(asset) {
  if (!confirm(`Delete "${asset.name}"?`)) return;
  await store.remove(asset.id);
  selectedIds.value = new Set([...selectedIds.value].filter((id) => id !== asset.id));
}

// ── Create Asset Modal ──────────────────────────────────────────
const showModal = ref(false);
const form = reactive({
  name: "",
  category: "",
  quantity: 0,
  available: 0,
  condition: "Good",
  space_id: "",
});

function openCreate() {
  Object.assign(form, {
    name: "",
    category: "",
    quantity: 0,
    available: 0,
    condition: "Good",
    space_id: "",
  });
  showModal.value = true;
}

async function handleCreate() {
  await store.create({ ...form, status: "available" });
  showModal.value = false;
}

// ── View Reservations Modal ─────────────────────────────────────
const resModal = ref(false);
const resAsset = ref(null);
const resTab = ref("events"); // 'events' | 'movements'
const reservations = ref([]);
const reservationsLoading = ref(false);
const movements = ref([]);
const movementsLoading = ref(false);

function openReservations(asset) {
  resAsset.value = asset;
  resTab.value = "events";
  reservations.value = [];
  movements.value = [];
  resModal.value = true;
  fetchReservations();
}

function closeReservations() {
  resModal.value = false;
  resAsset.value = null;
  reservations.value = [];
  movements.value = [];
}

async function fetchReservations() {
  if (!resAsset.value) return;
  reservationsLoading.value = true;
  try {
    const { data } = await axios.get(`/api/assets/${resAsset.value.id}/reservations`);
    reservations.value = data?.data ?? [];
  } catch {
    reservations.value = [];
  } finally {
    reservationsLoading.value = false;
  }
}

async function fetchMovements() {
  if (!resAsset.value) return;
  movementsLoading.value = true;
  try {
    const { data } = await axios.get(`/api/assets/${resAsset.value.id}/movements`);
    movements.value = data?.data ?? [];
  } catch {
    movements.value = [];
  } finally {
    movementsLoading.value = false;
  }
}

// ── Export Excel ────────────────────────────────────────────────
async function exportExcel() {
  try {
    const resp = await axios.get("/api/inventory/export/excel", { responseType: "blob" });
    const url = window.URL.createObjectURL(new Blob([resp.data]));
    const a = document.createElement("a");
    a.href = url;
    a.download = "pyramid-inventory.xlsx";
    document.body.appendChild(a);
    a.click();
    a.remove();
    window.URL.revokeObjectURL(url);
  } catch (e) {
    alert("Export failed: " + (e.response?.data?.error || e.message));
  }
}

// ── Date formatting ─────────────────────────────────────────────
function formatDate(ts) {
  if (!ts) return "—";
  try {
    return new Date(ts).toLocaleDateString("en-GB", {
      day: "2-digit",
      month: "short",
      year: "numeric",
    });
  } catch {
    return "—";
  }
}

// ── WebSocket real-time updates ─────────────────────────────────
wsOn("inventory_update", (msg) => {
  const payload = msg.payload || msg;
  const assetId = payload?.asset_id || payload?.id;
  if (!assetId) return;
  const asset = store.items.find((a) => a.id === assetId);
  if (asset && payload.available !== undefined) {
    asset.available = payload.available;
  }
});

wsOn("materials_deployed", () => {
  calendarRef.value?.loadLogistics?.();
  store.fetchAll();
});
wsOn("materials_returned", () => {
  calendarRef.value?.loadLogistics?.();
  store.fetchAll();
});
wsOn("materials_pending", () => {
  calendarRef.value?.loadLogistics?.();
});
wsOn("materials_approved", () => {
  calendarRef.value?.loadLogistics?.();
  store.fetchAll();
});

// ── Init ────────────────────────────────────────────────────────
onMounted(() => store.fetchAll());
</script>

<style scoped>
.view-toggle {
  display: flex;
  border: 1px solid var(--color-header);
}
.toggle-btn {
  padding: 8px 14px;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
  background: var(--color-surface);
  border: none;
  font-family: Inter, sans-serif;
}
.toggle-btn.active {
  background: var(--color-bg);
  color: #fff;
}

/* ── Top Bar ─────────────────────────────────────────────────── */
.top-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}
.page-title {
  font-size: 28px;
  font-weight: 800;
  margin: 0;
}

.search-input {
  flex: 0 0 220px;
  height: 40px;
  border: 1px solid var(--color-header);
  padding: 0 12px;
  font-family: Inter, sans-serif;
  font-size: 13px;
  background: var(--color-surface);
  outline: none;
}
.search-input:focus {
  border-color: var(--color-brand);
}

.category-tabs {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.cat-tab {
  height: 36px;
  padding: 0 16px;
  font-family: Inter, sans-serif;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  color: var(--color-text);
  transition: all 0.12s;
}
.cat-tab.active {
  background: var(--color-bg);
  color: #fff;
  border-color: var(--color-text);
}
.cat-tab:hover:not(.active) {
  background: var(--color-surface);
}

/* ── Summary Cards ───────────────────────────────────────────── */
.summary-row {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.summary-card {
  flex: 1;
  min-width: 130px;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.summary-label {
  font-size: 11px;
  font-weight: 700;
  color: var(--color-muted);
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.summary-count {
  font-size: 28px;
  font-weight: 800;
  color: var(--color-text);
  line-height: 1;
}

.summary-avail {
  font-size: 12px;
  color: var(--color-muted);
  font-weight: 600;
}

/* ── Bulk Bar ────────────────────────────────────────────────── */
.bulk-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  margin-bottom: 16px;
  background: var(--color-brand-dim);
  border: 2px solid var(--color-brand);
}

.bulk-count {
  font-weight: 800;
  font-size: 13px;
  color: var(--color-brand);
  white-space: nowrap;
}

.bulk-select,
.bulk-location-input {
  height: 34px;
  border: 1px solid var(--color-header);
  padding: 0 8px;
  font-family: Inter, sans-serif;
  font-size: 12px;
  background: var(--color-surface);
}

.bulk-select {
  min-width: 170px;
}

.bulk-location-input {
  min-width: 160px;
}

/* ── Table ───────────────────────────────────────────────────── */
.table-wrap {
  overflow-x: auto;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  font-size: 13px;
}

.data-table thead {
  background: var(--color-bg);
  color: #fff;
}

.data-table th {
  padding: 10px 12px;
  text-align: left;
  font-weight: 700;
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  border-bottom: 1px solid var(--color-header);
  white-space: nowrap;
}

.data-table td {
  padding: 10px 12px;
  border-bottom: 1px solid var(--color-border);
  vertical-align: middle;
}

.data-table tbody tr:hover {
  background: var(--color-surface);
}

.data-table tbody tr.row-editing {
  background: var(--color-brand-dim);
}

.col-chk {
  width: 40px;
  text-align: center;
}

.col-actions {
  width: 260px;
  white-space: nowrap;
}

.name-cell {
  font-weight: 600;
}

.date-cell {
  font-size: 11px;
  color: var(--color-muted);
  white-space: nowrap;
}

.empty-cell {
  text-align: center;
  padding: 32px 12px;
  color: var(--color-muted);
  font-style: italic;
}

/* ── Inline Editing ──────────────────────────────────────────── */
.editable-cell {
  cursor: pointer;
  transition: background 0.1s;
}
.editable-cell:hover {
  background: var(--color-brand-dim);
}

.inline-input {
  width: 70px;
  height: 30px;
  border: 2px solid var(--color-brand);
  padding: 0 6px;
  font-family: Inter, sans-serif;
  font-size: 13px;
  font-weight: 600;
  background: var(--color-surface);
  outline: none;
}

/* ── Condition Badges ────────────────────────────────────────── */
.condition-badge {
  display: inline-block;
  padding: 3px 10px;
  font-size: 11px;
  font-weight: 700;
  border: 1px solid var(--color-header);
  cursor: pointer;
  user-select: none;
  transition: opacity 0.1s;
}
.condition-badge:hover {
  opacity: 0.8;
}

.cond-good {
  background: var(--color-success);
  color: var(--color-text);
}

.cond-fair {
  background: var(--color-warning);
  color: var(--color-text);
}

.cond-poor {
  background: var(--color-danger);
  color: #fff;
}

/* ── Actions Cell ────────────────────────────────────────────── */
.actions-cell {
  display: flex;
  gap: 6px;
  flex-wrap: nowrap;
}

.actions-cell .btn-sm {
  white-space: nowrap;
}

/* ── Modals ──────────────────────────────────────────────────── */
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}

.modal-box {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 6px 6px 0 #000;
  padding: 24px;
  width: 440px;
  max-width: 95vw;
  max-height: 90vh;
  overflow-y: auto;
}

.modal-box.modal-wide {
  width: 640px;
}

.modal-box h3 {
  font-size: 16px;
  font-weight: 800;
  margin-bottom: 16px;
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.modal-header h3 {
  margin-bottom: 0;
}

.modal-close-btn {
  font-size: 18px;
  line-height: 1;
  padding: 4px 8px;
}

/* ── Form ────────────────────────────────────────────────────── */
.form-group {
  margin-bottom: 12px;
}
.form-group label {
  display: block;
  font-size: 12px;
  font-weight: 700;
  margin-bottom: 4px;
}
.form-group input,
.form-group select {
  width: 100%;
  height: 36px;
  border: 1px solid var(--color-header);
  padding: 0 10px;
  font-family: Inter, sans-serif;
  font-size: 13px;
  background: var(--color-surface);
  box-sizing: border-box;
}
.form-group input:focus,
.form-group select:focus {
  outline: none;
  border-color: var(--color-brand);
}

.form-select {
  appearance: auto;
}

.form-row {
  display: flex;
  gap: 12px;
}
.form-row .form-group {
  flex: 1;
}

.form-actions {
  display: flex;
  gap: 8px;
  margin-top: 18px;
}

/* ── Reservation Modal Tabs ──────────────────────────────────── */
.modal-tabs {
  display: flex;
  gap: 0;
  border-bottom: 1px solid var(--color-header);
  margin-bottom: 16px;
}

.modal-tab {
  padding: 8px 18px;
  font-family: Inter, sans-serif;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  border-bottom: none;
  color: var(--color-text);
  margin-right: -2px;
  position: relative;
}
.modal-tab.active {
  background: var(--color-bg);
  color: #fff;
}
.modal-tab.active::after {
  content: "";
  position: absolute;
  bottom: -2px;
  left: 0;
  right: 0;
  height: 2px;
  background: var(--color-bg);
}

.res-tab-content {
  min-height: 120px;
}

.res-loading,
.res-empty {
  text-align: center;
  padding: 24px;
  color: var(--color-muted);
  font-size: 13px;
}

.res-table {
  box-shadow: none;
}

/* ── Movement Timeline ───────────────────────────────────────── */
.movement-timeline {
  padding-left: 8px;
}

.timeline-item {
  display: flex;
  gap: 14px;
  padding-bottom: 16px;
  position: relative;
}

.timeline-item:not(:last-child)::before {
  content: "";
  position: absolute;
  left: 7px;
  top: 18px;
  bottom: 0;
  width: 2px;
  background: #000;
}

.timeline-dot {
  width: 16px;
  height: 16px;
  border-radius: 0;
  background: var(--color-brand);
  border: 1px solid var(--color-header);
  flex-shrink: 0;
  margin-top: 2px;
}

.timeline-content {
  flex: 1;
}

.timeline-loc {
  font-weight: 700;
  font-size: 13px;
}

.timeline-meta {
  font-size: 11px;
  color: var(--color-muted);
  margin-top: 2px;
}

.timeline-notes {
  font-size: 12px;
  color: var(--color-muted);
  margin-top: 4px;
  font-style: italic;
}

/* ── Responsive ──────────────────────────────────────────────── */
@media (max-width: 800px) {
  .top-bar {
    flex-direction: column;
    align-items: stretch;
  }
  .search-input {
    flex: 0 0 auto;
    width: 100%;
  }
  .summary-row {
    flex-direction: column;
  }
  .col-actions {
    width: auto;
  }
}
</style>
