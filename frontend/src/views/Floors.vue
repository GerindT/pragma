<template>
  <section>
    <header class="page-header">
      <h2>{{ t('admin.floors.title') }}</h2>
      <button class="btn-primary" @click="openCreate">{{ t('admin.floors.newFloor') }}</button>
    </header>

    <p class="intro">{{ t('admin.floors.intro') }}</p>

    <div class="floor-grid">
      <div v-for="f in store.items" :key="f.id" class="card floor-card">
        <div class="floor-thumb" :class="{ empty: !f.image_url }">
          <img v-if="f.image_url" :src="f.image_url" :alt="f.name" />
          <span v-else>{{ t('admin.floors.noPlan') }}</span>
        </div>
        <div class="floor-body">
          <div class="floor-head">
            <h3>{{ f.name }}</h3>
            <span class="badge badge-available">{{ t('admin.floors.level', { level: f.level }) }}</span>
          </div>
          <div class="floor-actions">
            <button class="btn-primary btn-sm" @click="$router.push(`/admin/floors/${f.id}/editor`)">{{ t('admin.floors.openEditor') }}</button>
            <label class="btn-ghost btn-sm upload-btn">
              {{ uploadingId === f.id ? t('admin.floors.uploading') : t('admin.floors.uploadPlan') }}
              <input type="file" accept="image/*" @change="onUpload($event, f)" hidden />
            </label>
            <button class="btn-ghost btn-sm" @click="openEdit(f)">{{ t('common.edit') }}</button>
            <button class="btn-ghost btn-sm danger" @click="confirmDelete(f)">{{ t('common.delete') }}</button>
          </div>
        </div>
      </div>
      <div v-if="store.items.length === 0" class="card empty-state">
        <p>{{ t('admin.floors.empty') }}</p>
      </div>
    </div>

    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal-box">
        <h3>{{ editing ? t('admin.floors.editFloor') : t('admin.floors.newFloorModal') }}</h3>
        <form @submit.prevent="handleSave">
          <div class="form-group"><label>{{ t('common.name') }}</label><input v-model="form.name" required placeholder="e.g. Ground Floor" /></div>
          <div style="display: flex; gap: 12px">
            <div class="form-group" style="flex: 1"><label>{{ t('admin.floors.levelLabel') }}</label><input v-model.number="form.level" type="number" /></div>
            <div class="form-group" style="flex: 1"><label>{{ t('admin.floors.displayOrder') }}</label><input v-model.number="form.display_order" type="number" /></div>
          </div>
          <div class="form-group">
            <label>{{ t('common.status') }}</label>
            <select v-model="form.status">
              <option value="active">{{ localizedAdminStatus(t, 'active') }}</option>
              <option value="hidden">{{ localizedAdminStatus(t, 'hidden') }}</option>
            </select>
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
import { useFloorStore } from "../stores/floors";
import { localizedAdminStatus } from "../utils/tracking";

const { t } = useI18n();
const store = useFloorStore();
const showModal = ref(false);
const editing = ref(null);
const uploadingId = ref(null);
const form = reactive({ name: "", level: 0, display_order: 0, status: "active" });

function openCreate() {
  editing.value = null;
  Object.assign(form, { name: "", level: 0, display_order: store.items.length, status: "active" });
  showModal.value = true;
}
function openEdit(f) {
  editing.value = f.id;
  Object.assign(form, { name: f.name, level: f.level, display_order: f.display_order, status: f.status });
  showModal.value = true;
}
async function handleSave() {
  if (editing.value) await store.update(editing.value, { ...form });
  else await store.create({ ...form });
  showModal.value = false;
}
async function onUpload(e, floor) {
  const file = e.target.files?.[0];
  if (!file) return;
  uploadingId.value = floor.id;
  try {
    await store.uploadImage(floor.id, file);
  } catch (err) {
    alert("Upload failed: " + (err.response?.data?.error || err.message));
  } finally {
    uploadingId.value = null;
    e.target.value = "";
  }
}
async function confirmDelete(f) {
  if (confirm(t('common.deleteConfirm', { name: f.name }))) await store.remove(f.id);
}

onMounted(() => store.fetchAll());
</script>

<style scoped>
.intro {
  color: #555;
  font-size: 14px;
  margin-bottom: 20px;
  max-width: 640px;
}
.floor-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 24px;
}
.floor-card {
  padding: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.floor-thumb {
  height: 180px;
  background: #f5f0e8;
  display: flex;
  align-items: center;
  justify-content: center;
  border-bottom: 2px solid #000;
  color: #999;
  font-weight: 600;
  font-size: 13px;
}
.floor-thumb img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.floor-body {
  padding: 16px 20px 20px;
}
.floor-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 14px;
}
.floor-head h3 {
  font-size: 18px;
  font-weight: 800;
}
.floor-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.upload-btn {
  display: inline-flex;
  align-items: center;
  text-align: center;
}
.danger:hover {
  background: #ff3b3b;
  color: #fff;
}
.empty-state {
  grid-column: 1 / -1;
  text-align: center;
  padding: 48px;
  color: #999;
  font-weight: 600;
}
</style>
