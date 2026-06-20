<template>
  <div class="card">
    <h3>{{ t('admin.eventDetail.assets', { count: items.length }) }}</h3>
    <div v-if="loading" class="empty">{{ t('common.loading') }}</div>
    <table v-else-if="items.length" class="data-table">
      <thead>
        <tr>
          <th>{{ t('admin.eventDetail.colAsset') }}</th>
          <th>{{ t('admin.eventDetail.colReserved') }}</th>
          <th>{{ t('admin.eventDetail.colStatus') }}</th>
          <th v-if="editable" class="col-actions">{{ t('common.actions') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="a in items" :key="a.id">
          <td>{{ a.asset_name }}</td>
          <td>
            <input
              v-if="editable && editingId === a.asset_id"
              v-model.number="editQty"
              type="number"
              min="1"
              class="qty-input"
            />
            <span v-else>{{ a.quantity_reserved }}</span>
          </td>
          <td>{{ a.status }}</td>
          <td v-if="editable" class="actions">
            <template v-if="editingId === a.asset_id">
              <button class="btn-primary btn-sm" @click="saveEdit(a)">{{ t('common.save') }}</button>
              <button class="btn-ghost btn-sm" @click="cancelEdit">{{ t('common.cancel') }}</button>
            </template>
            <template v-else>
              <button class="btn-ghost btn-sm" @click="startEdit(a)">{{ t('common.edit') }}</button>
              <button class="btn-ghost btn-sm" @click="removeAsset(a)">{{ t('common.delete') }}</button>
            </template>
          </td>
        </tr>
      </tbody>
    </table>
    <p v-else class="empty">{{ t('admin.eventDetail.noAssetsReserved') }}</p>
    <p v-if="fulfillment != null" class="fulfillment">{{ t('admin.eventDetail.assetsFulfilled') }}: {{ fulfillment }}%</p>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import axios from 'axios'

const props = defineProps({
  eventId: { type: Number, required: true },
  editable: { type: Boolean, default: true },
})

const { t } = useI18n()
const items = ref([])
const loading = ref(false)
const editingId = ref(null)
const editQty = ref(1)

const fulfillment = computed(() => {
  if (!items.value.length) return null
  const ok = items.value.filter((a) => a.status === 'reserved' || a.status === 'fulfilled').length
  return Math.round((ok / items.value.length) * 100)
})

async function load() {
  if (!props.eventId) return
  loading.value = true
  try {
    const { data } = await axios.get(`/api/events/${props.eventId}/assets`)
    items.value = data?.data ?? []
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

function startEdit(a) {
  editingId.value = a.asset_id
  editQty.value = a.quantity_reserved
}

function cancelEdit() {
  editingId.value = null
}

async function saveEdit(a) {
  try {
    await axios.put(`/api/events/${props.eventId}/assets/${a.asset_id}`, {
      quantity: editQty.value,
    })
    editingId.value = null
    await load()
  } catch (err) {
    alert(err.response?.data?.error || err.message)
  }
}

async function removeAsset(a) {
  if (!confirm(t('admin.eventDetail.confirmReleaseAsset', { name: a.asset_name }))) return
  try {
    await axios.delete(`/api/events/${props.eventId}/assets/${a.asset_id}`)
    await load()
  } catch (err) {
    alert(err.response?.data?.error || err.message)
  }
}

watch(() => props.eventId, load)
onMounted(load)

defineExpose({ reload: load })
</script>

<style scoped>
.card h3 { font-size: 15px; font-weight: 800; margin-bottom: 14px; }
.empty { font-size: 13px; color: var(--color-muted); }
.fulfillment { font-size: 12px; margin-top: 8px; color: var(--color-muted); }
.qty-input { width: 64px; padding: 4px 6px; }
.actions { white-space: nowrap; }
.col-actions { width: 140px; }
</style>
