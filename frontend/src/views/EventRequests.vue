<template>
  <section>
    <Breadcrumb />
    <header class="page-header">
      <h2>{{ t('admin.events.title') }} <TooltipIcon :text="view === 'calendar' ? t('admin.events.calendarTooltip') : t('admin.events.pipelineTooltip')" /></h2>
      <div style="display: flex; gap: 12px; align-items: center; flex-wrap: wrap">
        <div class="view-toggle">
          <button :class="['toggle-btn', { active: view === 'calendar' }]" @click="view = 'calendar'">{{ t('admin.events.calendarView') }}</button>
          <button :class="['toggle-btn', { active: view === 'pipeline' }]" @click="view = 'pipeline'">{{ t('admin.events.pipelineView') }}</button>
        </div>
        <template v-if="view === 'pipeline'">
          <input v-model="searchQuery" type="search" class="toolbar-search" :placeholder="t('admin.events.searchPlaceholder')" />
          <select v-model="filterMode" class="toolbar-select">
            <option value="all">{{ t('admin.events.filterAll') }}</option>
            <option value="unassigned">{{ t('admin.events.filterUnassigned') }}</option>
            <option value="rental">{{ t('admin.events.filterRental') }}</option>
          </select>
        </template>
        <button class="btn-primary" @click="openCreate">{{ t('admin.events.newEvent') }}</button>
      </div>
    </header>

    <!-- Pipeline (optional kanban for status workflow) -->
    <div v-if="view === 'pipeline'" class="kanban-board">
      <div v-for="col in columns" :key="col.id" class="kanban-col" @dragover.prevent @drop="onDrop($event, col.id)">
        <div class="kanban-col-header">
          <strong>{{ col.label }}</strong>
          <span class="kanban-count">{{ filteredEvents(col.id).length }}</span>
        </div>

        <div v-if="filteredEvents(col.id).length === 0" class="kanban-empty">
          <div class="empty-art">{{ col.emptyArt }}</div>
          <p>{{ col.emptyMsg }}</p>
        </div>

        <div v-for="e in filteredEvents(col.id)" :key="e.id">
          <EventKanbanCard
            :event="e"
            @dragstart="onDragStart($event, e)"
            @click="goDetail(e)"
          >
            <template #actions>
              <button v-if="col.id === 'inquiry'" class="btn-primary btn-sm" @click="moveEvent(e, 'review')">{{ t('admin.events.reviewRequest') }}</button>
              <button v-if="col.id === 'review'" class="btn-ghost btn-sm" @click.stop="goDetail(e)">{{ t('admin.materials.openMaterials') }}</button>
              <button v-if="col.id === 'materials_review' && e.materials_pending_count" class="btn-primary btn-sm" @click.stop="approveAllMaterials(e)">{{ t('admin.materials.approveAll') }}</button>
              <button v-if="col.id === 'materials_review'" class="btn-ghost btn-sm" @click.stop="goDetail(e)">{{ t('admin.materials.reviewMaterials') }}</button>
              <button v-if="col.id === 'materials_review' && materialsReady(e)" class="btn-ghost btn-sm" @click.stop="sendQuote(e)">{{ t('admin.events.sendQuote') }}</button>
              <button v-if="col.id === 'quote_sent' && materialsReady(e)" class="btn-primary btn-sm" @click.stop="openAssignment(e)">{{ t('admin.events.confirmAssign') }}</button>
              <button v-if="col.id === 'confirmed'" class="btn-primary btn-sm" @click="moveEvent(e, 'in_progress')">{{ t('admin.events.beginSetup') }}</button>
              <button v-if="col.id === 'in_progress'" class="btn-primary btn-sm" @click="moveEvent(e, 'done')">{{ t('admin.events.markComplete') }}</button>
            </template>
          </EventKanbanCard>
        </div>
      </div>
    </div>

    <!-- Primary: floor → space → timetable calendar -->
    <SpaceSlotCalendar
      v-if="view === 'calendar'"
      ref="calendarRef"
      v-model:date-from="calendarFrom"
      v-model:date-to="calendarTo"
      @open-event="(id) => router.push('/admin/events/' + id)"
    />

    <!-- Create Event Modal -->
    <div v-if="showCreate" class="modal-overlay" @click.self="showCreate = false">
      <div class="modal-box create-event-modal">
        <h3>{{ t('admin.events.newEventModal') }}</h3>
        <form @submit.prevent="handleCreateEvent">
          <div class="create-form-grid">
            <div class="form-group"><label>{{ t('admin.events.eventName') }}</label><input v-model="createForm.name" required /></div>
            <div class="form-group">
              <label>{{ t('admin.events.initialStatus') }}</label>
              <select v-model="createForm.status">
                <option value="draft">{{ t('admin.events.columns.inquiry') }}</option>
                <option value="pending">{{ t('admin.events.columns.review') }}</option>
                <option value="confirmed">{{ t('admin.events.columns.confirmed') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ t('admin.events.clientName') }}</label><input v-model="createForm.client_name" /></div>
            <div class="form-group"><label>{{ t('admin.events.clientEmail') }}</label><input v-model="createForm.client_email" type="email" /></div>
            <div class="form-group"><label>{{ t('admin.events.clientPhone') }}</label><input v-model="createForm.client_phone" /></div>
            <div class="form-group">
              <label>{{ t('admin.events.eventType') }}</label>
              <select v-model="createForm.event_type">
                <option>conference</option>
                <option>workshop</option>
                <option>exhibition</option>
                <option>performance</option>
                <option>private</option>
                <option>community</option>
              </select>
            </div>
            <div class="form-group"><label>{{ t('admin.events.attendees') }}</label><input v-model.number="createForm.attendee_count" type="number" min="0" /></div>
            <div class="form-group">
              <label>{{ t('admin.events.assignSpace') }}</label>
              <select v-model="createForm.space_id" @change="onCreateSpaceChange">
                <option :value="null">{{ t('admin.events.noSpaceYet') }}</option>
                <option v-for="s in spaceStore.items" :key="s.id" :value="s.id">{{ s.name }} (Floor {{ s.floor }})</option>
              </select>
            </div>
          </div>

          <div v-if="createForm.space_id && createSlotDefs.length" class="create-schedule-section">
            <h4>{{ t('admin.events.pickSchedule') }}</h4>
            <SchedulePicker
              v-model:active-date="createActiveDate"
              :slots="createSlotDefs"
              :taken-set="createTakenSet"
              :min-date="createWindowMin"
              :max-date="createWindowMax"
              :selections="createSelections"
              @toggle="onCreateToggleSlot"
              @remove="onCreateRemoveSlot"
              @pick="onCreateScheduleDatePick"
            />
          </div>

          <div v-else-if="!createForm.space_id" class="create-fallback-dates">
            <div style="display: flex; gap: 12px">
              <div class="form-group" style="flex: 1"><label>{{ t('admin.events.startDate') }}</label><input type="date" v-model="createForm.start_date" /></div>
              <div class="form-group" style="flex: 1"><label>{{ t('admin.events.endDate') }}</label><input type="date" v-model="createForm.end_date" /></div>
            </div>
            <p class="create-hint">{{ t('admin.events.noSpaceDateHint') }}</p>
          </div>

          <div class="form-group"><label>{{ t('common.description') }}</label><textarea v-model="createForm.description" rows="2"></textarea></div>

          <p v-if="createError" class="confirm-error">{{ createError }}</p>
          <p v-if="createSlotConflict" class="confirm-error">{{ createSlotConflict }}</p>

          <div class="form-actions">
            <button type="submit" class="btn-primary" :disabled="createSaving || !!createSlotConflict">
              {{ createSaving ? t('common.loading') : t('admin.events.createEvent') }}
            </button>
            <button type="button" class="btn-ghost" @click="showCreate = false">{{ t('common.cancel') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- Assignment Modal -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal-box assignment-modal">
        <h3>{{ t('admin.events.confirmAssignTitle', { name: assigningEvent?.name }) }}</h3>

        <!-- Step 1: Space Matcher -->
        <div class="step-card">
          <h4>{{ t('admin.events.confirmStepSpace') }}</h4>
          <div v-if="step >= 1">
            <div v-for="s in sortedSpacesForAssignment" :key="s.id" class="space-option" :class="{ conflict: s._conflict, selected: selectedSpace?.id === s.id }" @click="selectedSpace = s">
              <div>
                <strong>{{ s.name }}</strong> <span class="badge badge-available">{{ s.status }}</span>
                <span v-if="capacityFit(s)" :class="['badge', capacityFit(s)]">{{ capacityFitLabel(s) }}</span>
              </div>
              <div class="space-stats">
                Floor {{ s.floor }} · Capacity {{ s.capacity }}
                <span v-if="assigningEvent?.attendee_count"> · {{ assigningEvent.attendee_count }} attendees</span>
                <span v-if="s._conflict" class="conflict-warn">⚠ Conflict detected</span>
              </div>
            </div>
            <button class="btn-primary btn-sm" @click="step = 2; loadApprovedMaterials()" :disabled="!selectedSpace" style="margin-top: 12px">{{ t('admin.events.confirmNextMaterials') }}</button>
          </div>
        </div>

        <!-- Step 2: Approved materials summary -->
        <div class="step-card" v-if="step >= 2">
          <h4>{{ t('admin.events.confirmStepMaterials') }}</h4>
          <div v-if="approvedMaterialsLoading" class="muted">{{ t('common.loading') }}</div>
          <div v-else-if="!approvedMaterials.length" class="muted">{{ t('admin.materials.noMaterials') }}</div>
          <div v-else class="materials-summary">
            <div v-for="a in approvedMaterials" :key="a.asset_id" class="asset-row">
              <span>{{ a.asset_name }}</span>
              <span class="badge badge-medium">× {{ a.quantity_reserved ?? a.quantity }}</span>
              <span class="badge badge-available">{{ a.status }}</span>
            </div>
          </div>
          <button class="btn-primary btn-sm" @click="step = 3" style="margin-top: 12px">{{ t('admin.events.confirmNextPlan') }}</button>
        </div>

        <!-- Step 3: Generate Plan -->
        <div class="step-card" v-if="step >= 3">
          <h4>{{ t('admin.events.confirmStepPlan') }}</h4>
          <div class="gen-tasks">
            <div v-for="t in generatedTasks" :key="t.title" class="gen-task">
              <span>{{ t.title }}</span>
              <span :class="['badge', 'badge-medium']">{{ t.assigned_to }}</span>
              <span class="badge badge-pending">pending</span>
            </div>
          </div>
          <button class="btn-primary" @click="confirmEvent" :disabled="confirming" style="margin-top: 12px">
            {{ confirming ? t('common.loading') : t('admin.events.confirmEvent') }}
          </button>
          <p v-if="confirmError" class="confirm-error">{{ confirmError }}</p>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import axios from "axios";
import { useEventStore } from "../stores/events";
import { useSpaceStore } from "../stores/spaces";
import { useAssetStore } from "../stores/assets";
import {
  kanbanColumnFor, matchesEventSearch, sortEventsBySlotDate, defaultCalendarRange,
} from "../utils/eventDisplay";
import Breadcrumb from "../components/Breadcrumb.vue";
import TooltipIcon from "../components/TooltipIcon.vue";
import EventKanbanCard from "../components/events/EventKanbanCard.vue";
import SpaceSlotCalendar from "../components/events/SpaceSlotCalendar.vue";
import SchedulePicker from "../components/SchedulePicker.vue";
import { useWebSocket } from "../ws";

const { t } = useI18n();

const eventStore = useEventStore();
const spaceStore = useSpaceStore();
const assetStore = useAssetStore();
const router = useRouter();
const { on: wsOn } = useWebSocket();

const view = ref("calendar");
const calendarFrom = ref(defaultCalendarRange().from);
const calendarTo = ref(defaultCalendarRange().to);
const searchQuery = ref("");
const filterMode = ref("all");
const dragError = ref("");

const columns = computed(() => [
  { id: "inquiry", label: t("admin.events.columns.inquiry"), emptyArt: "📥", emptyMsg: t("admin.events.empty.inquiry") },
  { id: "review", label: t("admin.events.columns.review"), emptyArt: "🔍", emptyMsg: t("admin.events.empty.review") },
  { id: "materials_review", label: t("admin.events.columns.materialsReview"), emptyArt: "📦", emptyMsg: t("admin.events.empty.materialsReview") },
  { id: "quote_sent", label: t("admin.events.columns.quoteSent"), emptyArt: "📄", emptyMsg: t("admin.events.empty.quoteSent") },
  { id: "confirmed", label: t("admin.events.columns.confirmed"), emptyArt: "✓", emptyMsg: t("admin.events.empty.confirmed") },
  { id: "in_progress", label: t("admin.events.columns.in_progress"), emptyArt: "⚙", emptyMsg: t("admin.events.empty.in_progress") },
  { id: "done", label: t("admin.events.columns.done"), emptyArt: "🏁", emptyMsg: t("admin.events.empty.done") },
]);

const calendarRef = ref(null);
const showModal = ref(false);
const assigningEvent = ref(null);
const showCreate = ref(false);
const createForm = reactive({
  name: "", description: "", status: "draft", start_date: "", end_date: "",
  client_name: "", client_email: "", client_phone: "", event_type: "conference",
  attendee_count: 0, space_id: null,
});
const createSpaceDetail = ref(null);
const createSlotDefs = ref([]);
const createTakenSet = ref(new Set());
const createSelections = reactive({});
const createActiveDate = ref("");
const createError = ref("");
const createSlotConflict = ref("");
const createSaving = ref(false);
const step = ref(1);
const selectedSpace = ref(null);
const approvedMaterials = ref([]);
const approvedMaterialsLoading = ref(false);
const confirming = ref(false);
const confirmError = ref("");

function getEvents(colId) {
  return eventStore.items.filter((e) => kanbanColumnFor(e) === colId || e.status === colId);
}

function filteredEvents(colId) {
  let list = getEvents(colId);
  if (filterMode.value === "unassigned") {
    list = list.filter((e) => !e.space_id && !e.space_name);
  } else if (filterMode.value === "rental") {
    list = list.filter((e) => e.submission_type === "rental_application");
  }
  if (searchQuery.value.trim()) {
    list = list.filter((e) => matchesEventSearch(e, searchQuery.value.trim()));
  }
  return sortEventsBySlotDate(list);
}

function goDetail(e) {
  router.push("/admin/events/" + e.id);
}

function onDragStart(e, event) {
  e.dataTransfer.setData("text/plain", event.id.toString());
  e.dataTransfer.effectAllowed = "move";
}

async function onDrop(e, colId) {
  const id = parseInt(e.dataTransfer.getData("text/plain"));
  const event = eventStore.items.find((ev) => ev.id === id);
  if (!event) return;
  const reverseMap = { inquiry: "draft", review: "pending", confirmed: "confirmed", in_progress: "in_progress", done: "done" };
  const newStatus = reverseMap[colId] || colId;
  if (newStatus === event.status) return;

  if (colId === "confirmed" && !event.space_id) {
    dragError.value = t("admin.events.dragNeedSpace");
    alert(dragError.value);
    return;
  }

  await eventStore.update(id, { ...event, status: newStatus });
}

async function moveEvent(e, colId) {
  const reverseMap = { review: "pending", confirmed: "confirmed", in_progress: "in_progress", done: "done" };
  const newStatus = reverseMap[colId] || colId;
  await eventStore.update(e.id, { ...e, status: newStatus });
}

function materialsReady(e) {
  if (!e) return false
  return e.materials_status === 'approved' || (e.materials_pending_count === 0 && e.materials_status !== 'pending')
}

async function approveAllMaterials(e) {
  try {
    await eventStore.approveMaterials(e.id)
    await eventStore.fetchAll()
  } catch (err) {
    alert(err.response?.data?.error || err.message)
  }
}

async function loadApprovedMaterials() {
  const e = assigningEvent.value
  if (!e) return
  approvedMaterialsLoading.value = true
  try {
    const { data } = await axios.get(`/api/events/${e.id}/assets`)
    const list = data?.data ?? []
    approvedMaterials.value = list.filter((a) => a.status === 'approved' || a.status === 'reserved')
  } catch {
    approvedMaterials.value = []
  } finally {
    approvedMaterialsLoading.value = false
  }
}

async function sendQuote(e) {
  try {
    await eventStore.sendQuote(e.id);
    await eventStore.fetchAll();
    const updated = eventStore.items.find((x) => x.id === e.id);
    const email = updated?.client_email || e.client_email;
    const ref = updated?.ref_number || e.ref_number || "";
    const total = Number(updated?.quote_total || e.quote_total || 0).toFixed(2);
    if (email) {
      const subject = encodeURIComponent(`Your Pyramid quote — ${ref}`);
      const body = encodeURIComponent(`Hello,\n\nYour quote for ${updated?.name || e.name} is ready.\nReference: ${ref}\nTotal: €${total}\n\nPlease reply to confirm.\n\nPyramid x Pragma`);
      window.location.href = `mailto:${email}?subject=${subject}&body=${body}`;
    }
  } catch (err) {
    alert(err.response?.data?.error || err.message);
  }
}

function capacityFit(space) {
  const need = assigningEvent.value?.attendee_count || 0;
  if (!need) return "";
  if (space._conflict) return "";
  if (space.capacity >= need && space.capacity <= need * 1.5) return "badge-available";
  if (space.capacity >= need) return "badge-medium";
  return "badge-low";
}

function capacityFitLabel(space) {
  const need = assigningEvent.value?.attendee_count || 0;
  if (!need) return "";
  if (space.capacity >= need && space.capacity <= need * 1.5) return "Best fit";
  if (space.capacity >= need) return "Fits";
  return "Too small";
}

const sortedSpacesForAssignment = computed(() => {
  const need = assigningEvent.value?.attendee_count || 0;
  return [...spaceStore.items].sort((a, b) => {
    if (a._conflict !== b._conflict) return a._conflict ? 1 : -1;
    if (!need) return a.name.localeCompare(b.name);
    const aOk = a.capacity >= need ? 0 : 2;
    const bOk = b.capacity >= need ? 0 : 2;
    if (aOk !== bOk) return aOk - bOk;
    return Math.abs(a.capacity - need) - Math.abs(b.capacity - need);
  });
});

async function checkSpaceConflicts() {
  const e = assigningEvent.value;
  if (!e) return;
  await eventStore.fetchOne(e.id, true);
  const ev = eventStore.items.find((x) => x.id === e.id) || e;
  const slots = (ev.slots || []).map((s) => ({
    date: s.date || (s.slot_date ? String(s.slot_date).slice(0, 10) : ""),
    start_time: s.start_time || s.startTime || "09:00",
    end_time: s.end_time || s.endTime || "18:00",
    label: s.label || "All day",
  })).filter((s) => s.date);

  for (const s of spaceStore.items) {
    s._conflict = false;
    if (!slots.length) continue;
    try {
      const { data } = await axios.post(`/api/public/spaces/${s.id}/check-slots`, { slots });
      if (!data?.data?.free) s._conflict = true;
    } catch {
      /* ignore */
    }
  }
}

function openAssignment(e) {
  if (!materialsReady(e)) {
    alert(t('admin.materials.approvalRequired'))
    return
  }
  assigningEvent.value = e;
  step.value = 1;
  selectedSpace.value = null;
  approvedMaterials.value = [];
  confirmError.value = "";
  showModal.value = true;
  checkSpaceConflicts();
}

async function confirmEvent() {
  const e = assigningEvent.value;
  if (!selectedSpace.value) return;
  confirming.value = true;
  confirmError.value = "";
  try {
    const { data: check } = await axios.post(`/api/events/${e.id}/check-space`, {
      space_id: selectedSpace.value.id,
    });
    if (!check.data?.free) {
      const names = (check.data?.conflicts || []).flatMap((c) => c.event_names || []).join(", ");
      confirmError.value = t("admin.events.spaceConflict", { names: names || "existing booking" });
      return;
    }

    await axios.put(`/api/events/${e.id}/assign-space`, { space_id: selectedSpace.value.id });
    await eventStore.update(e.id, { ...e, status: "confirmed", space_id: selectedSpace.value.id });
    showModal.value = false;
    await eventStore.fetchAll();
    await assetStore.fetchAll();
  } catch (err) {
    confirmError.value = err.response?.data?.error || err.message;
  } finally {
    confirming.value = false;
  }
}

const generatedTasks = computed(() => {
  if (!assigningEvent.value) return [];
  return [
    { title: `Setup chairs & tables`, assigned_to: "Inventory Staff" },
    { title: `Test AV equipment`, assigned_to: "Inventory Staff" },
    { title: `Prepare signage`, assigned_to: "Event Manager" },
    { title: `Client confirmation`, assigned_to: "Event Manager" },
    { title: `Teardown & return assets`, assigned_to: "Inventory Staff" },
  ];
});

function todayIso() {
  return new Date().toISOString().slice(0, 10);
}

const createWindowMin = computed(() => createSpaceDetail.value?.available_from || todayIso());
const createWindowMax = computed(() => {
  const to = createSpaceDetail.value?.available_to;
  if (to) return to;
  return new Date(Date.now() + 90 * 864e5).toISOString().slice(0, 10);
});

const createSlotsPayload = computed(() => {
  const out = [];
  for (const [date, sel] of Object.entries(createSelections)) {
    if (sel?.__allday) continue;
    for (const sl of createSlotDefs.value) {
      if (sel?.[sl.label]) {
        out.push({ date, start_time: sl.start_time, end_time: sl.end_time, label: sl.label });
      }
    }
  }
  return out.sort((a, b) => a.date.localeCompare(b.date));
});

function resetCreateForm() {
  Object.assign(createForm, {
    name: "", description: "", status: "draft", start_date: "", end_date: "",
    client_name: "", client_email: "", client_phone: "", event_type: "conference",
    attendee_count: 0, space_id: null,
  });
  createSpaceDetail.value = null;
  createSlotDefs.value = [];
  createTakenSet.value = new Set();
  Object.keys(createSelections).forEach((k) => delete createSelections[k]);
  createActiveDate.value = "";
  createError.value = "";
  createSlotConflict.value = "";
}

async function onCreateSpaceChange() {
  createError.value = "";
  createSlotConflict.value = "";
  Object.keys(createSelections).forEach((k) => delete createSelections[k]);
  createSlotDefs.value = [];
  createTakenSet.value = new Set();
  createSpaceDetail.value = null;

  const spaceId = createForm.space_id;
  if (!spaceId) return;

  try {
    const space = await spaceStore.getOne(spaceId);
    createSpaceDetail.value = space;
    createSlotDefs.value = space?.slots || [];
    const min = space?.available_from || todayIso();
    const max = createWindowMax.value;
    createActiveDate.value = min >= todayIso() ? min : todayIso();

    if (createSlotDefs.value.length) {
      const { data } = await axios.get(`/api/public/spaces/${spaceId}/slots`, { params: { from: min, to: max } });
      createSlotDefs.value = data?.data?.slots || createSlotDefs.value;
      createTakenSet.value = new Set((data?.data?.taken || []).map((t) => `${t.date}|${t.label}`));
    }
  } catch {
    createError.value = t("admin.events.spaceLoadFailed");
  }
}

function ensureCreateDay(date) {
  if (!createSelections[date]) createSelections[date] = {};
}

function onCreateToggleSlot({ date, slot }) {
  if (createTakenSet.value.has(`${date}|${slot.label}`)) return;
  ensureCreateDay(date);
  createSelections[date][slot.label] = !createSelections[date][slot.label];
  if (!createSelections[date][slot.label]) {
    if (!Object.values(createSelections[date]).some(Boolean)) delete createSelections[date];
  }
  validateCreateSlots();
}

function onCreateRemoveSlot({ date, label, allday }) {
  if (allday || label === t("common.fullDay")) {
    delete createSelections[date];
    validateCreateSlots();
    return;
  }
  if (createSelections[date]) {
    createSelections[date][label] = false;
    if (!Object.values(createSelections[date]).some(Boolean)) delete createSelections[date];
  }
  validateCreateSlots();
}

function onCreateScheduleDatePick(iso) {
  if (createSlotDefs.value.length) return;
  if (createSelections[iso]) delete createSelections[iso];
  else createSelections[iso] = { __allday: true };
  validateCreateSlots();
}

async function validateCreateSlots() {
  createSlotConflict.value = "";
  const spaceId = createForm.space_id;
  const slots = createSlotsPayload.value;
  if (!spaceId || !slots.length) return;
  try {
    const { data } = await axios.post(`/api/public/spaces/${spaceId}/check-slots`, { slots });
    if (!data?.data?.free) {
      const names = (data?.data?.conflicts || []).flatMap((c) => c.event_names || []).filter(Boolean);
      createSlotConflict.value = names.length
        ? t("admin.events.slotConflictNamed", { names: names.join(", ") })
        : t("admin.events.slotConflict");
    }
  } catch {
    /* ignore pre-check failures */
  }
}

function openCreate() {
  resetCreateForm();
  showCreate.value = true;
}

async function handleCreateEvent() {
  createError.value = "";
  createSaving.value = true;

  const slots = createSlotsPayload.value;
  const spaceId = createForm.space_id || null;

  if (spaceId && createSlotDefs.value.length && !slots.length) {
    createError.value = t("admin.events.selectSchedule");
    createSaving.value = false;
    return;
  }

  let startDate = createForm.start_date || null;
  let endDate = createForm.end_date || null;
  if (slots.length) {
    const dates = slots.map((s) => s.date).sort();
    startDate = dates[0];
    endDate = dates[dates.length - 1];
  }

  const payload = {
    name: createForm.name,
    description: createForm.description,
    status: createForm.status,
    client_name: createForm.client_name,
    client_email: createForm.client_email,
    client_phone: createForm.client_phone,
    event_type: createForm.event_type,
    attendee_count: createForm.attendee_count || 0,
    space_id: spaceId,
    start_date: startDate ? new Date(startDate).toISOString() : null,
    end_date: endDate ? new Date(endDate).toISOString() : null,
    slots,
  };

  try {
    await eventStore.create(payload);
    showCreate.value = false;
    resetCreateForm();
    await eventStore.fetchAll();
    calendarRef.value?.loadCalendar?.();
  } catch (err) {
    const msg = err.response?.data?.error || err.message;
    if (err.response?.status === 409) {
      createSlotConflict.value = msg;
    } else {
      createError.value = msg;
    }
  } finally {
    createSaving.value = false;
  }
}

onMounted(async () => {
  await eventStore.fetchAll();
  spaceStore.fetchAll();
  assetStore.fetchAll();
  wsOn("materials_pending", () => eventStore.fetchAll());
  wsOn("materials_approved", () => eventStore.fetchAll());
});
</script>

<style scoped>
.kanban-board {
  display: flex;
  gap: 16px;
  overflow-x: auto;
  padding-bottom: 16px;
}
.kanban-col {
  flex: 1;
  min-width: 260px;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.kanban-col-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--color-header);
}
.kanban-count {
  background: var(--color-bg);
  color: #fff;
  font-size: 11px;
  font-weight: 700;
  padding: 2px 8px;
}
.kanban-empty {
  text-align: center;
  padding: 24px 12px;
  color: var(--color-muted);
}
.empty-art {
  font-size: 28px;
  margin-bottom: 8px;
}
.kanban-empty p {
  font-size: 12px;
  font-weight: 600;
}

.kanban-card {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 3px 3px 0 var(--color-brand);
  padding: 12px;
  cursor: grab;
  transition: box-shadow 0.1s;
}
.kanban-card:active {
  cursor: grabbing;
}
.kanban-card:hover {
  box-shadow: 1px 1px 0 #000;
}
.card-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}
.card-top strong {
  font-size: 13px;
}
.card-meta {
  font-size: 11px;
  color: #666;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.card-badges { display: flex; gap: 6px; margin: 4px 0; flex-wrap: wrap; }
.card-ref { font-size: 10px; font-weight: 700; color: var(--color-muted); }
.card-type { font-size: 9px; font-weight: 700; background: var(--color-surface); border: 1px solid var(--color-border); padding: 1px 4px; }
.block-slot { font-size: 8px; opacity: 0.85; }
.confirm-error { color: var(--color-danger); font-size: 12px; margin-top: 8px; font-weight: 600; }
.card-actions {
  margin-top: 10px;
}

.assignment-modal {
  max-width: 640px !important;
}
.create-event-modal {
  max-width: 920px !important;
  width: min(96vw, 920px);
  max-height: 92vh;
  overflow-y: auto;
}
.create-form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 12px;
}
.create-schedule-section {
  margin: 16px 0;
  padding-top: 12px;
  border-top: 1px solid var(--color-header);
}
.create-schedule-section h4 {
  font-size: 14px;
  font-weight: 800;
  margin-bottom: 12px;
}
.create-fallback-dates {
  margin: 8px 0 12px;
}
.create-hint {
  font-size: 12px;
  color: var(--color-muted);
  margin: 4px 0 0;
}
@media (max-width: 640px) {
  .create-form-grid {
    grid-template-columns: 1fr;
  }
}
.step-card {
  border: 1px solid var(--color-header);
  padding: 16px;
  margin-bottom: 12px;
  background: var(--color-surface);
}
.step-card h4 {
  font-size: 14px;
  font-weight: 800;
  margin-bottom: 10px;
}
.space-option {
  border: 2px solid #ddd;
  padding: 10px 12px;
  margin-bottom: 6px;
  cursor: pointer;
}
.space-option:hover,
.space-option.selected {
  border-color: var(--color-text);
  background: var(--color-surface);
}
.space-option.conflict {
  border-color: #ff3b3b;
  background: #ff3b3b11;
}
.space-stats {
  font-size: 12px;
  color: #666;
  margin-top: 4px;
}
.conflict-warn {
  color: #ff3b3b;
  font-weight: 700;
  margin-left: 8px;
}
.asset-row {
  display: flex;
  align-items: center;
  padding: 6px 0;
  font-size: 13px;
}
.gen-tasks {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.gen-task {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  padding: 6px 0;
  border-bottom: 1px solid #ddd;
}
.gen-task span:first-child {
  flex: 1;
  font-weight: 600;
}

/* Room Occupancy View */
.toolbar-search {
  width: 200px;
  padding: 8px 10px;
  font-size: 13px;
  border: 1px solid var(--color-header);
  font-family: inherit;
}
.toolbar-select {
  padding: 8px 10px;
  font-size: 13px;
  border: 1px solid var(--color-header);
  font-family: inherit;
  background: var(--color-surface);
}

.view-toggle {
  display: flex;
  border: 1px solid var(--color-header);
}
.toggle-btn {
  padding: 8px 16px;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  background: var(--color-surface);
  border: none;
  font-family: "Inter", sans-serif;
}
.toggle-btn.active {
  background: var(--color-bg);
  color: #fff;
}

.room-view {
  margin-top: 0;
}
.room-nav {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;
}
.room-timeline {
  border: 1px solid var(--color-header);
  background: var(--color-surface);
  overflow-x: auto;
}
.room-header-row {
  display: flex;
  background: var(--color-bg);
  color: #fff;
}
.room-row {
  display: flex;
  border-top: 1px solid var(--color-header);
}
.room-row:first-child {
  border-top: none;
}
.room-label {
  width: 120px;
  min-width: 120px;
  padding: 12px;
  border-right: 1px solid var(--color-header);
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 12px;
  background: var(--color-surface);
}
.room-label strong {
  font-size: 13px;
}
.day-col {
  flex: 1;
  min-width: 120px;
  padding: 8px;
  border-right: 1px solid #ddd;
  min-height: 80px;
  position: relative;
}
.day-col:last-child {
  border-right: none;
}
.day-col.today {
  border-left: 3px solid var(--color-brand);
  background: var(--color-brand-dim);
}
.day-name {
  font-size: 11px;
  color: var(--color-muted);
  font-weight: 700;
}
.day-date {
  font-size: 13px;
  font-weight: 800;
}

.room-event-block {
  padding: 4px 6px;
  margin-bottom: 4px;
  border: 1px solid var(--color-header);
  cursor: pointer;
  font-size: 10px;
  display: flex;
  flex-direction: column;
}
.room-event-block:hover {
  opacity: 0.8;
}
.block-draft,
.block-inquiry {
  background: #e0e0e0;
}
.block-pending,
.block-review {
  background: #ffd23f;
  color: var(--color-text);
}
.block-confirmed {
  background: var(--color-brand);
  color: #fff;
}
.block-in_progress {
  background: #06d6a0;
  color: var(--color-text);
}
.block-done {
  background: var(--color-bg);
  color: #fff;
}
.block-name {
  font-weight: 700;
}
.block-attendees {
  font-size: 9px;
  opacity: 0.8;
}

.free-slot {
  color: #06d6a0;
  font-size: 11px;
  font-weight: 700;
  padding: 4px 0;
}
.conflicting {
  background: #ff3b3b11;
}
</style>
