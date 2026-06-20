<template>
  <section>
    <header class="page-header">
      <h2>{{ t('admin.spaces.title') }}</h2>
      <button class="btn-primary" @click="openCreate">{{ t('admin.spaces.newSpace') }}</button>
    </header>

    <div class="space-grid">
      <div v-for="s in store.items" :key="s.id" class="card space-card">
        <div class="space-header">
          <h3>{{ s.name }}</h3>
          <span :class="['badge', 'badge-' + s.status]">{{ localizedAdminStatus(t, s.status) }}</span>
        </div>
        <div class="space-meta">
          <div><strong>{{ t('common.capacity') }}:</strong> {{ s.capacity }}</div>
          <div><strong>{{ t('common.floor') }}:</strong> {{ floorName(s.floor_id) }}</div>
          <div><strong>{{ t('common.location') }}:</strong> {{ s.location || "—" }}</div>
        </div>
        <div class="amenity-chips" v-if="parseAmenities(s.amenities).length">
          <span v-for="a in parseAmenities(s.amenities)" :key="a.key" class="chip">{{ amenityIcon(a.key) }} {{ a.label }}</span>
        </div>
        <div class="space-actions">
          <button class="btn-primary btn-sm" @click="$router.push(`/admin/spaces/${s.id}/floorplan`)">{{ t('admin.spaces.roomLayout') }}</button>
          <button class="btn-ghost btn-sm" @click="openEdit(s)">{{ t('common.edit') }}</button>
          <button class="btn-ghost btn-sm" @click="store.remove(s.id)">{{ t('common.delete') }}</button>
        </div>
      </div>
      <div v-if="store.items.length === 0" class="card" style="text-align: center; padding: 48px; grid-column: 1/-1">
        <p style="font-weight: 700; color: var(--color-muted)">{{ t('admin.spaces.noSpaces') }}</p>
      </div>
    </div>

    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal-box">
        <h3>{{ editing ? t('admin.spaces.editSpace') : t('admin.spaces.newSpaceModal') }}</h3>
        <form @submit.prevent="handleSave">
          <div class="form-group"><label>{{ t('common.name') }}</label><input v-model="form.name" required /></div>
          <div style="display: flex; gap: 12px">
            <div class="form-group" style="flex: 1"><label>{{ t('common.capacity') }}</label><input v-model.number="form.capacity" type="number" /></div>
            <div class="form-group" style="flex: 1">
              <label>{{ t('common.floor') }}</label>
              <select v-model="form.floor_id">
                <option :value="null">{{ t('common.none') }}</option>
                <option v-for="f in floorStore.items" :key="f.id" :value="f.id">{{ f.name }}</option>
              </select>
            </div>
          </div>
          <div class="form-group"><label>{{ t('common.location') }}</label><input v-model="form.location" /></div>
          <div style="display: flex; gap: 12px">
            <div class="form-group" style="flex: 1">
              <label>{{ t('common.status') }}</label>
              <select v-model="form.status">
                <option value="available">{{ localizedAdminStatus(t, 'available') }}</option>
                <option value="occupied">{{ localizedAdminStatus(t, 'occupied') }}</option>
                <option value="maintenance">{{ localizedAdminStatus(t, 'maintenance') }}</option>
              </select>
            </div>
            <div class="form-group" style="flex: 1">
              <label>Room shape</label>
              <select v-model="form.shape">
                <option value="rect">Rectangle</option>
                <option value="circle">Circle</option>
                <option value="trapezoid">Trapezoid</option>
                <option value="l_shape">L-shape</option>
              </select>
            </div>
          </div>

          <div class="section-title">Booking window</div>
          <div style="display: flex; gap: 12px">
            <div class="form-group" style="flex: 1"><label>Available from</label><input v-model="form.available_from" type="date" /></div>
            <div class="form-group" style="flex: 1"><label>Available to</label><input v-model="form.available_to" type="date" /></div>
          </div>

          <div class="section-title">Time slots</div>
          <div class="form-group">
            <div v-for="(sl, i) in slots" :key="i" class="slot-row">
              <input v-model="sl.label" placeholder="Label (e.g. Morning)" class="slot-label" />
              <input v-model="sl.start_time" type="time" />
              <span>–</span>
              <input v-model="sl.end_time" type="time" />
              <button type="button" class="btn-ghost btn-sm" @click="slots.splice(i, 1)">✕</button>
            </div>
            <button type="button" class="btn-ghost btn-sm" @click="addSlot">+ Add slot</button>
            <p v-if="!slots.length" class="hint">No slots: the space is bookable for the whole day.</p>
          </div>

          <template v-if="editing">
            <div class="section-title">Photos</div>
            <div class="form-group">
              <div class="media-grid">
                <div v-for="(img, i) in images" :key="i" class="media-thumb">
                  <img :src="img" alt="" />
                </div>
              </div>
              <label class="btn-ghost btn-sm upload-btn">
                {{ uploadingImg ? "Uploading..." : "+ Add photo" }}
                <input type="file" accept="image/*" hidden @change="onUploadImage" />
              </label>
            </div>

            <div class="section-title">Documents</div>
            <div class="form-group">
              <ul class="doc-list">
                <li v-for="(d, i) in documents" :key="i"><a :href="d.url" target="_blank">📄 {{ d.name }}</a></li>
              </ul>
              <label class="btn-ghost btn-sm upload-btn">
                {{ uploadingDoc ? "Uploading..." : "+ Add document" }}
                <input type="file" hidden @change="onUploadDocument" />
              </label>
            </div>
          </template>
          <p v-else class="hint">Save the space first, then reopen it to add photos and documents.</p>

          <div class="section-title">Amenities</div>
          <div class="form-group">
            <div class="amenity-checklist">
              <label v-for="a in AMENITY_CATALOG" :key="a.key" class="amenity-toggle" :class="{ on: catalogSelected[a.key] }">
                <input type="checkbox" v-model="catalogSelected[a.key]" hidden />
                <span>{{ a.icon }} {{ amenityLabel(a.key) }}</span>
              </label>
            </div>
          </div>

          <div class="form-group">
            <label>Custom amenities</label>
            <div v-for="(c, i) in customAmenities" :key="i" class="custom-row">
              <input v-model="c.label" placeholder="e.g. Loading dock" />
              <button type="button" class="btn-ghost btn-sm" @click="customAmenities.splice(i, 1)">✕</button>
            </div>
            <button type="button" class="btn-ghost btn-sm" @click="customAmenities.push({ label: '' })">+ Add custom</button>
          </div>

          <div class="form-actions">
            <button type="submit" class="btn-primary">{{ editing ? t('common.update') : t('common.create') }}</button>
            <button type="button" class="btn-ghost" @click="showModal = false">{{ t('common.cancel') }}</button>
          </div>
        </form>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, reactive, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { useSpaceStore } from "../stores/spaces";
import { useFloorStore } from "../stores/floors";
import { AMENITY_CATALOG, amenityIcon, amenityLabel, parseAmenities } from "../constants/amenities";
import { localizedAdminStatus } from "../utils/tracking";

const { t } = useI18n();

const store = useSpaceStore();
const floorStore = useFloorStore();
const showModal = ref(false);
const editing = ref(null);
const form = reactive({ name: "", capacity: 0, floor_id: null, location: "", status: "available", shape: "rect", available_from: "", available_to: "" });
const catalogSelected = reactive({});
const customAmenities = reactive([]);
const slots = reactive([]);
const images = ref([]);
const documents = ref([]);
const uploadingImg = ref(false);
const uploadingDoc = ref(false);

function addSlot() {
  slots.push({ label: "", start_time: "09:00", end_time: "13:00" });
}

function floorName(id) {
  return floorStore.items.find((f) => f.id === id)?.name || "—";
}

function resetAmenityForm(amenities) {
  for (const a of AMENITY_CATALOG) catalogSelected[a.key] = false;
  customAmenities.splice(0, customAmenities.length);
  for (const a of parseAmenities(amenities)) {
    if (a.custom) customAmenities.push({ label: a.label });
    else if (a.key in catalogSelected) catalogSelected[a.key] = true;
  }
}

function buildAmenities() {
  const out = [];
  for (const a of AMENITY_CATALOG) {
    if (catalogSelected[a.key]) out.push({ key: a.key, label: a.label, enabled: true, custom: false });
  }
  for (const c of customAmenities) {
    const label = (c.label || "").trim();
    if (label) out.push({ key: label.toLowerCase().replace(/\s+/g, "_"), label, enabled: true, custom: true });
  }
  return out;
}

function parseList(raw) {
  if (Array.isArray(raw)) return raw;
  if (typeof raw === "string" && raw.trim()) {
    try { const v = JSON.parse(raw); return Array.isArray(v) ? v : []; } catch { return []; }
  }
  return [];
}

function openCreate() {
  editing.value = null;
  Object.assign(form, { name: "", capacity: 0, floor_id: null, location: "", status: "available", shape: "rect", available_from: "", available_to: "" });
  resetAmenityForm([]);
  slots.splice(0, slots.length);
  images.value = [];
  documents.value = [];
  showModal.value = true;
}
async function openEdit(s) {
  editing.value = s.id;
  Object.assign(form, {
    name: s.name,
    capacity: s.capacity,
    floor_id: s.floor_id ?? null,
    location: s.location || "",
    status: s.status,
    shape: s.shape || "rect",
    available_from: s.available_from || "",
    available_to: s.available_to || "",
  });
  resetAmenityForm(s.amenities);
  images.value = parseList(s.images);
  documents.value = parseList(s.documents);
  slots.splice(0, slots.length);
  showModal.value = true;
  try {
    const full = await store.getOne(s.id);
    images.value = parseList(full.images);
    documents.value = parseList(full.documents);
    for (const sl of full.slots || []) slots.push({ label: sl.label, start_time: sl.start_time, end_time: sl.end_time });
  } catch {}
}
async function handleSave() {
  const payload = {
    ...form,
    floor: form.floor_id ? floorStore.items.find((f) => f.id === form.floor_id)?.level || 0 : 0,
    amenities: buildAmenities(),
  };
  if (editing.value) {
    await store.update(editing.value, payload);
    await store.saveSlots(editing.value, slots.filter((s) => s.start_time && s.end_time));
    await store.fetchAll();
  } else {
    const created = await store.create(payload);
    if (created?.id && slots.length) await store.saveSlots(created.id, slots.filter((s) => s.start_time && s.end_time));
  }
  showModal.value = false;
}

async function onUploadImage(e) {
  const file = e.target.files?.[0];
  if (!file || !editing.value) return;
  uploadingImg.value = true;
  try {
    const res = await store.uploadImage(editing.value, file);
    images.value = parseList(res?.images);
  } finally { uploadingImg.value = false; e.target.value = ""; }
}
async function onUploadDocument(e) {
  const file = e.target.files?.[0];
  if (!file || !editing.value) return;
  uploadingDoc.value = true;
  try {
    const res = await store.uploadDocument(editing.value, file);
    documents.value = parseList(res?.documents);
  } finally { uploadingDoc.value = false; e.target.value = ""; }
}

onMounted(() => {
  store.fetchAll();
  floorStore.fetchAll();
});
</script>

<style scoped>
.space-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}
.space-card {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.space-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.space-header h3 {
  font-size: 18px;
  font-weight: 800;
}
.space-meta {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 14px;
}
.amenity-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.chip {
  font-size: 11px;
  font-weight: 600;
  background: #f5f0e8;
  border: 1px solid #000;
  padding: 2px 8px;
}
.space-actions {
  display: flex;
  gap: 8px;
  margin-top: auto;
  flex-wrap: wrap;
}
.amenity-checklist {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
}
.amenity-toggle {
  border: 2px solid #000;
  padding: 7px 10px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  background: #fff;
  user-select: none;
}
.amenity-toggle.on {
  background: #ff6b35;
  color: #fff;
}
.custom-row {
  display: flex;
  gap: 8px;
  margin-bottom: 6px;
  align-items: center;
}
.custom-row input {
  flex: 1;
}
.section-title {
  font-weight: 800;
  font-size: 13px;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin: 16px 0 8px;
  padding-top: 12px;
  border-top: 2px solid #000;
}
.slot-row {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-bottom: 6px;
}
.slot-row .slot-label {
  flex: 1;
}
.hint {
  font-size: 12px;
  color: var(--color-muted);
  margin-top: 6px;
}
.media-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 8px;
}
.media-thumb {
  width: 72px;
  height: 72px;
  border: 2px solid #000;
  overflow: hidden;
}
.media-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.doc-list {
  list-style: none;
  padding: 0;
  margin: 0 0 8px;
  font-size: 13px;
}
.doc-list li {
  padding: 4px 0;
}
.upload-btn {
  cursor: pointer;
  display: inline-block;
}
</style>
