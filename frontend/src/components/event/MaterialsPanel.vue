<template>
  <div class="card">
    <div class="panel-header">
      <h3>{{ t('admin.materials.title', { count: items.length }) }}</h3>
      <div class="header-actions">
        <div v-if="summary" class="progress-chip">
          {{ t('admin.materials.progress', { approved: summary.approved, total: summary.total }) }}
        </div>
        <button v-if="editable" class="btn-primary btn-sm" @click="openAdd">{{ t('admin.materials.addAsset') }}</button>
      </div>
    </div>

    <div v-if="deploySummary.total > 0" class="deploy-progress">
      {{ t('admin.logistics.deployProgress', { deployed: deploySummary.deployed, total: deploySummary.total }) }}
    </div>

    <div v-if="loading" class="empty">{{ t('common.loading') }}</div>

    <template v-else>
      <div v-if="summary && !summary.all_approved && summary.total > 0" class="banner-warn">
        {{ t('admin.materials.approvalRequired') }}
      </div>

      <table v-if="items.length" class="data-table">
        <thead>
          <tr>
            <th>{{ t('admin.eventDetail.colAsset') }}</th>
            <th>{{ t('admin.eventDetail.colReserved') }}</th>
            <th>{{ t('admin.eventDetail.colStatus') }}</th>
            <th v-if="editable" class="col-actions">{{ t('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in items" :key="a.id" :class="rowClass(a.status)">
            <td>{{ a.asset_name }}</td>
            <td>
              <input
                v-if="editable && editingId === a.asset_id"
                v-model.number="editQty"
                type="number"
                min="1"
                class="qty-input"
              />
              <span v-else>{{ a.quantity_reserved ?? a.quantity }}</span>
            </td>
            <td>
              <span :class="['status-badge', statusClass(a.status)]">{{ statusLabel(a.status) }}</span>
              <span v-if="isFullyDeployed(a)" class="deployed-hint">{{ t('admin.logistics.fullyDeployed') }}</span>
            </td>
            <td v-if="editable" class="actions">
              <template v-if="editingId === a.asset_id">
                <button class="btn-primary btn-sm" @click="saveEdit(a)">{{ t('common.save') }}</button>
                <button class="btn-ghost btn-sm" @click="cancelEdit">{{ t('common.cancel') }}</button>
              </template>
              <template v-else-if="a.status === 'pending_approval'">
                <button class="btn-primary btn-sm" @click="approveOne(a)">{{ t('admin.materials.approve') }}</button>
                <button class="btn-ghost btn-sm" @click="rejectOne(a)">{{ t('admin.materials.reject') }}</button>
                <button class="btn-ghost btn-sm" @click="startEdit(a)">{{ t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" @click="removeAsset(a)">{{ t('common.delete') }}</button>
              </template>
              <template v-else-if="canDeploy(a)">
                <button class="btn-primary btn-sm" @click="openDeploy(a)">{{ t('admin.logistics.deploy') }}</button>
                <button class="btn-ghost btn-sm" @click="startEdit(a)">{{ t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" @click="removeAsset(a)">{{ t('common.delete') }}</button>
              </template>
              <template v-else-if="a.status === 'rejected'">
                <button class="btn-ghost btn-sm" @click="startEdit(a)">{{ t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" @click="removeAsset(a)">{{ t('common.delete') }}</button>
              </template>
              <template v-else>
                <button class="btn-ghost btn-sm" @click="startEdit(a)">{{ t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" @click="removeAsset(a)">{{ t('common.delete') }}</button>
              </template>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-else class="empty">{{ t('admin.materials.noMaterials') }}</p>

      <div v-if="deployments.length" class="deployments-section">
        <div class="deployments-header">
          <h4>{{ t('admin.logistics.activeDeployments') }}</h4>
          <button v-if="activeDeployments.length" class="btn-ghost btn-sm" @click="returnAll">{{ t('admin.logistics.returnAll') }}</button>
        </div>
        <table class="data-table compact">
          <thead>
            <tr>
              <th>{{ t('admin.eventDetail.colAsset') }}</th>
              <th>{{ t('admin.eventDetail.space') }}</th>
              <th>{{ t('admin.logistics.when') }}</th>
              <th>{{ t('admin.logistics.deployedQty') }}</th>
              <th>{{ t('admin.eventDetail.colStatus') }}</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="d in deployments" :key="d.id" :class="deploymentRowClass(d)">
              <td>{{ d.asset_name }}</td>
              <td>{{ d.space_name }}</td>
              <td>{{ d.slot_date }} · {{ d.slot_label }}</td>
              <td>
                <template v-if="d.status === 'deployed'">{{ d.quantity }}</template>
                <template v-else>
                  {{ d.returned_quantity ?? d.quantity }} / {{ d.quantity }}
                </template>
              </td>
              <td>
                <span :class="['status-badge', deploymentStatusClass(d)]">{{ deploymentStatusLabel(d) }}</span>
                <span v-if="d.missing_quantity > 0" class="missing-badge">{{ t('admin.logistics.missingUnits', { count: d.missing_quantity }) }}</span>
                <p v-if="d.return_note" class="return-note">{{ d.return_note }}</p>
              </td>
              <td>
                <button v-if="d.status === 'deployed'" class="btn-ghost btn-sm" @click="openReturn(d)">{{ t('admin.logistics.return') }}</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="editable" class="panel-actions">
        <button class="btn-ghost btn-sm" @click="repropose">{{ t('admin.materials.reEstimate') }}</button>
        <button v-if="summary?.pending" class="btn-primary btn-sm" :disabled="approving" @click="approveAll">
          {{ t('admin.materials.approveAll') }}
        </button>
      </div>
    </template>

    <div v-if="showAdd" class="modal-overlay" @click.self="showAdd = false">
      <div class="modal-box">
        <h4>{{ t('admin.materials.addAsset') }}</h4>
        <div class="form-group">
          <label>{{ t('admin.eventDetail.colAsset') }}</label>
          <select v-model.number="addForm.asset_id">
            <option :value="null">{{ t('admin.logistics.allMaterials') }}</option>
            <option v-for="a in availableAssets" :key="a.id" :value="a.id">{{ a.name }} ({{ a.available ?? a.quantity }})</option>
          </select>
        </div>
        <div class="form-group">
          <label>{{ t('admin.logistics.quantity') }}</label>
          <input v-model.number="addForm.quantity" type="number" min="1" />
        </div>
        <p v-if="addError" class="deploy-error">{{ addError }}</p>
        <div class="form-actions">
          <button class="btn-primary" :disabled="adding" @click="submitAdd">{{ t('common.create') }}</button>
          <button class="btn-ghost" @click="showAdd = false">{{ t('common.cancel') }}</button>
        </div>
      </div>
    </div>

    <div v-if="showReturn" class="modal-overlay" @click.self="showReturn = false">
      <div class="modal-box">
        <h4>{{ t('admin.logistics.returnTitle', { name: returnTarget?.asset_name }) }}</h4>
        <p class="return-meta">{{ returnTarget?.slot_date }} · {{ returnTarget?.slot_label }} · {{ t('admin.logistics.deployedQty') }}: {{ returnTarget?.quantity }}</p>
        <div class="form-group">
          <label>{{ t('admin.logistics.returnedQty') }}</label>
          <input v-model.number="returnForm.quantity" type="number" min="0" :max="returnTarget?.quantity || 1" />
        </div>
        <div class="form-group">
          <label>{{ t('admin.logistics.returnNote') }}</label>
          <textarea v-model="returnForm.note" rows="2" />
        </div>
        <p v-if="returnForm.quantity < (returnTarget?.quantity || 0)" class="partial-hint">{{ t('admin.logistics.missingUnits', { count: (returnTarget?.quantity || 0) - (returnForm.quantity || 0) }) }}</p>
        <p v-if="returnError" class="deploy-error">{{ returnError }}</p>
        <div class="form-actions">
          <button class="btn-primary" :disabled="returning" @click="submitReturn">{{ t('admin.logistics.return') }}</button>
          <button class="btn-ghost" @click="showReturn = false">{{ t('common.cancel') }}</button>
        </div>
      </div>
    </div>

    <div v-if="showDeploy" class="modal-overlay" @click.self="showDeploy = false">
      <div class="modal-box">
        <h4>{{ t('admin.logistics.deployTitle', { name: deployTarget?.asset_name }) }}</h4>
        <div class="form-group">
          <label>{{ t('admin.eventDetail.space') }}</label>
          <select v-model.number="deployForm.space_id">
            <option v-for="s in spaces" :key="s.id" :value="s.id">{{ s.name }}</option>
          </select>
        </div>
        <div class="form-group">
          <label>{{ t('admin.logistics.slotDate') }}</label>
          <select v-model="deployForm.slot_date">
            <option v-for="d in slotDateOptions" :key="d" :value="d">{{ d }}</option>
          </select>
        </div>
        <div class="form-group">
          <label>{{ t('admin.logistics.slotLabel') }}</label>
          <select v-model="deployForm.slot_label">
            <option v-for="sl in slotLabelOptions" :key="sl" :value="sl">{{ sl }}</option>
          </select>
        </div>
        <div class="form-group">
          <label>{{ t('admin.logistics.quantity') }}</label>
          <input v-model.number="deployForm.quantity" type="number" min="1" :max="deployMaxQty" />
        </div>
        <p v-if="deployError" class="deploy-error">{{ deployError }}</p>
        <div class="form-actions">
          <button class="btn-primary" :disabled="deploying" @click="submitDeploy">{{ t('admin.logistics.deploy') }}</button>
          <button class="btn-ghost" @click="showDeploy = false">{{ t('common.cancel') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import axios from 'axios'
import { useSpaceStore } from '../../stores/spaces'
import { useAssetStore } from '../../stores/assets'

const props = defineProps({
  eventId: { type: Number, required: true },
  eventSpaceId: { type: Number, default: null },
  eventSlots: { type: Array, default: () => [] },
  editable: { type: Boolean, default: true },
})

const emit = defineEmits(['updated'])

const { t } = useI18n()
const spaceStore = useSpaceStore()
const assetStore = useAssetStore()

const items = ref([])
const summary = ref(null)
const deployments = ref([])
const loading = ref(false)
const approving = ref(false)
const editingId = ref(null)
const editQty = ref(1)
const showDeploy = ref(false)
const deployTarget = ref(null)
const deployForm = ref({ space_id: null, slot_date: '', slot_label: 'All day', quantity: 1 })
const deployError = ref('')
const deploying = ref(false)
const showAdd = ref(false)
const addForm = ref({ asset_id: null, quantity: 1 })
const addError = ref('')
const adding = ref(false)
const showReturn = ref(false)
const returnTarget = ref(null)
const returnForm = ref({ quantity: 1, note: '' })
const returnError = ref('')
const returning = ref(false)

const spaces = computed(() => spaceStore.items)
const availableAssets = computed(() => {
  const reserved = new Set(items.value.map((i) => i.asset_id))
  return assetStore.items.filter((a) => a.status !== 'unavailable' && !reserved.has(a.id))
})
const activeDeployments = computed(() => deployments.value.filter((d) => d.status === 'deployed'))

const deploySummary = computed(() => {
  let total = 0
  let deployed = 0
  for (const a of items.value) {
    if (!['approved', 'reserved'].includes(a.status)) continue
    const budget = a.quantity_reserved ?? a.quantity ?? 0
    total += budget
    const out = activeDeployments.value.filter((d) => d.asset_id === a.asset_id).reduce((s, d) => s + d.quantity, 0)
    deployed += Math.min(out, budget)
  }
  return { total, deployed }
})

const slotDateOptions = computed(() => {
  const dates = [...new Set((props.eventSlots || []).map((s) => s.date || s.slot_date?.slice?.(0, 10)).filter(Boolean))]
  if (dates.length) return dates.sort()
  return [new Date().toISOString().slice(0, 10)]
})

const slotLabelOptions = computed(() => {
  const labels = [...new Set((props.eventSlots || []).map((s) => s.label).filter(Boolean))]
  if (labels.length) return labels
  return labels.length ? labels : ['Full Day', 'All day']
})

const deployMaxQty = computed(() => {
  if (!deployTarget.value) return 0
  return remainingDeployQty(deployTarget.value)
})

function deployedQtyForAsset(assetId) {
  return deployments.value
    .filter((d) => d.asset_id === assetId && d.status === 'deployed')
    .reduce((s, d) => s + d.quantity, 0)
}

function remainingDeployQty(a) {
  const budget = a.quantity_reserved ?? a.quantity ?? 0
  return Math.max(0, budget - deployedQtyForAsset(a.asset_id))
}

function isFullyDeployed(a) {
  return ['approved', 'reserved'].includes(a.status) && remainingDeployQty(a) === 0 && deployedQtyForAsset(a.asset_id) > 0
}

function hasActiveDeployment(a) {
  return activeDeployments.value.some((d) => d.asset_id === a.asset_id)
}

function openAdd() {
  addForm.value = { asset_id: null, quantity: 1 }
  addError.value = ''
  showAdd.value = true
}

async function submitAdd() {
  if (!addForm.value.asset_id || addForm.value.quantity < 1) {
    addError.value = t('common.required')
    return
  }
  adding.value = true
  addError.value = ''
  try {
    await axios.post(`/api/events/${props.eventId}/assets`, {
      asset_id: addForm.value.asset_id,
      quantity: addForm.value.quantity,
    })
    showAdd.value = false
    await load()
    emit('updated')
  } catch (err) {
    addError.value = err.response?.data?.error || err.message
  } finally {
    adding.value = false
  }
}

function canDeploy(a) {
  return ['approved', 'reserved'].includes(a.status) && props.eventSpaceId && remainingDeployQty(a) > 0
}

function deploymentStatusLabel(d) {
  if (d.status === 'returned_partial') return t('admin.logistics.statusReturnedPartial')
  if (d.status === 'returned') return t('admin.logistics.statusReturnedOk')
  if (d.status === 'deployed') return t('admin.logistics.deployed')
  return d.status
}

function deploymentStatusClass(d) {
  if (d.status === 'returned') return 'st-returned-ok'
  if (d.status === 'returned_partial') return 'st-returned-partial'
  return 'st-deployed'
}

function deploymentRowClass(d) {
  if (d.status === 'returned_partial') return 'row-partial'
  if (d.status === 'returned') return 'row-returned'
  return ''
}

function statusClass(status) {
  if (status === 'approved' || status === 'reserved') return 'st-approved'
  if (status === 'rejected' || status === 'returned') return 'st-rejected'
  return 'st-pending'
}

function statusLabel(status) {
  const map = {
    pending_approval: t('admin.materials.statusPending'),
    approved: t('admin.materials.statusApproved'),
    rejected: t('admin.materials.statusRejected'),
    reserved: t('admin.materials.statusReserved'),
    returned: t('admin.logistics.statusReturned'),
  }
  return map[status] || status
}

function rowClass(status) {
  if (status === 'pending_approval') return 'row-pending'
  if (status === 'rejected') return 'row-rejected'
  return ''
}

async function loadDeployments() {
  try {
    const { data } = await axios.get(`/api/events/${props.eventId}/deployments`)
    deployments.value = data?.data ?? []
  } catch {
    deployments.value = []
  }
}

async function loadSummary() {
  try {
    const { data } = await axios.get(`/api/events/${props.eventId}/assets/summary`)
    summary.value = data?.data ?? null
  } catch {
    summary.value = null
  }
}

async function load() {
  if (!props.eventId) return
  loading.value = true
  try {
    const { data } = await axios.get(`/api/events/${props.eventId}/assets`)
    items.value = data?.data ?? []
    await Promise.all([loadSummary(), loadDeployments()])
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

function openDeploy(a) {
  if (!props.eventSpaceId) {
    alert(t('admin.logistics.needSpace'))
    return
  }
  const remaining = remainingDeployQty(a)
  if (remaining <= 0) {
    alert(t('admin.logistics.fullyDeployed'))
    return
  }
  deployTarget.value = a
  deployForm.value = {
    space_id: props.eventSpaceId,
    slot_date: slotDateOptions.value[0] || '',
    slot_label: slotLabelOptions.value[0] || 'Full Day',
    quantity: remaining,
  }
  deployError.value = ''
  showDeploy.value = true
}

async function submitDeploy() {
  if (!deployTarget.value) return
  deploying.value = true
  deployError.value = ''
  try {
    await axios.post(`/api/events/${props.eventId}/deployments`, {
      asset_id: deployTarget.value.asset_id,
      space_id: deployForm.value.space_id,
      slot_date: deployForm.value.slot_date,
      slot_label: deployForm.value.slot_label,
      quantity: deployForm.value.quantity,
    })
    showDeploy.value = false
    await load()
    emit('updated')
  } catch (err) {
    deployError.value = err.response?.data?.error || err.message
  } finally {
    deploying.value = false
  }
}

function openReturn(d) {
  returnTarget.value = d
  returnForm.value = { quantity: d.quantity, note: '' }
  returnError.value = ''
  showReturn.value = true
}

async function submitReturn() {
  if (!returnTarget.value) return
  const qty = returnForm.value.quantity
  if (qty < 0 || qty > returnTarget.value.quantity) {
    returnError.value = t('admin.logistics.returnedQty')
    return
  }
  returning.value = true
  returnError.value = ''
  try {
    await axios.post(`/api/events/${props.eventId}/deployments/return`, {
      returns: [{
        deployment_id: returnTarget.value.id,
        quantity: qty,
        note: returnForm.value.note || undefined,
      }],
    })
    showReturn.value = false
    await load()
    emit('updated')
  } catch (err) {
    returnError.value = err.response?.data?.error || err.message
  } finally {
    returning.value = false
  }
}

async function returnAll() {
  if (!activeDeployments.value.length) return
  try {
    await axios.post(`/api/events/${props.eventId}/deployments/return`, {})
    await load()
    emit('updated')
  } catch (err) {
    alert(err.response?.data?.error || err.message)
  }
}

function startEdit(a) {
  editingId.value = a.asset_id
  editQty.value = a.quantity_reserved ?? a.quantity ?? 1
}

function cancelEdit() {
  editingId.value = null
}

async function saveEdit(a) {
  try {
    await axios.put(`/api/events/${props.eventId}/assets/${a.asset_id}`, { quantity: editQty.value })
    editingId.value = null
    await load()
    emit('updated')
  } catch (err) {
    alert(err.response?.data?.error || err.message)
  }
}

async function removeAsset(a) {
  if (hasActiveDeployment(a)) {
    alert(t('admin.materials.cannotRemoveDeployed'))
    return
  }
  if (!confirm(t('admin.eventDetail.confirmReleaseAsset', { name: a.asset_name }))) return
  try {
    await axios.delete(`/api/events/${props.eventId}/assets/${a.asset_id}`)
    await load()
    emit('updated')
  } catch (err) {
    alert(err.response?.data?.error || err.message)
  }
}

async function approveOne(a) {
  approving.value = true
  try {
    await axios.post(`/api/events/${props.eventId}/assets/approve`, { asset_ids: [a.asset_id] })
    await load()
    emit('updated')
  } catch (err) {
    alert(err.response?.data?.error || err.message)
  } finally {
    approving.value = false
  }
}

async function approveAll() {
  approving.value = true
  try {
    await axios.post(`/api/events/${props.eventId}/assets/approve`, {})
    await load()
    emit('updated')
  } catch (err) {
    alert(err.response?.data?.error || err.message)
  } finally {
    approving.value = false
  }
}

async function rejectOne(a) {
  const reason = prompt(t('admin.materials.rejectReason'))
  if (reason === null) return
  try {
    await axios.post(`/api/events/${props.eventId}/assets/reject`, { asset_ids: [a.asset_id], reason: reason || '' })
    await load()
    emit('updated')
  } catch (err) {
    alert(err.response?.data?.error || err.message)
  }
}

async function repropose() {
  try {
    await axios.post(`/api/events/${props.eventId}/assets/propose`)
    await load()
    emit('updated')
  } catch (err) {
    alert(err.response?.data?.error || err.message)
  }
}

watch(() => props.eventId, load)
onMounted(async () => {
  if (!spaceStore.items.length) await spaceStore.fetchAll()
  if (!assetStore.items.length) await assetStore.fetchAll()
  load()
})

defineExpose({ reload: load, summary, allApproved: () => summary.value?.all_approved })
</script>

<style scoped>
.card h3 { font-size: 15px; font-weight: 800; }
.panel-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 14px; gap: 8px; flex-wrap: wrap; }
.header-actions { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.progress-chip { font-size: 12px; font-weight: 700; padding: 4px 10px; background: var(--color-brand-dim); border: 1px solid var(--color-brand); }
.deploy-progress { font-size: 12px; font-weight: 600; margin-bottom: 10px; color: var(--color-brand); }
.banner-warn { font-size: 12px; font-weight: 600; color: var(--color-danger); margin-bottom: 10px; padding: 8px 10px; background: rgba(255, 59, 59, 0.08); border: 1px solid var(--color-danger); }
.empty { font-size: 13px; color: var(--color-muted); }
.qty-input { width: 64px; padding: 4px 6px; }
.actions { white-space: nowrap; }
.col-actions { width: 240px; }
.panel-actions { display: flex; gap: 8px; margin-top: 12px; flex-wrap: wrap; }
.deployments-section { margin-top: 16px; padding-top: 12px; border-top: 1px solid var(--color-header); }
.deployments-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px; }
.deployments-header h4 { font-size: 13px; font-weight: 800; margin: 0; }
.data-table.compact { box-shadow: none; font-size: 12px; }
.status-badge { font-size: 11px; font-weight: 700; padding: 2px 8px; border: 1px solid var(--color-header); }
.st-pending { background: #ffd23f; }
.st-approved, .st-reserved { background: var(--color-success); }
.st-rejected { background: var(--color-danger); color: #fff; }
.row-pending { background: rgba(255, 210, 63, 0.08); }
.row-rejected { background: rgba(255, 59, 59, 0.06); }
.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 100; }
.modal-box { background: var(--color-surface); border: 1px solid var(--color-header); box-shadow: 6px 6px 0 #000; padding: 20px; width: 400px; max-width: 95vw; }
.modal-box h4 { margin: 0 0 14px; font-size: 15px; }
.form-group { margin-bottom: 10px; }
.form-group label { display: block; font-size: 12px; font-weight: 700; margin-bottom: 4px; }
.form-group input, .form-group select { width: 100%; padding: 8px; border: 1px solid var(--color-header); font-family: inherit; }
.form-actions { display: flex; gap: 8px; margin-top: 14px; }
.deploy-error { color: var(--color-danger); font-size: 12px; margin-top: 8px; }
.deployed-hint { display: block; font-size: 11px; color: var(--color-muted); margin-top: 4px; max-width: 220px; }
.missing-badge { display: inline-block; margin-left: 6px; font-size: 10px; font-weight: 700; color: var(--color-danger); }
.return-note { margin: 4px 0 0; font-size: 11px; color: var(--color-muted); }
.return-meta { font-size: 12px; color: var(--color-muted); margin: 0 0 12px; }
.partial-hint { font-size: 12px; color: var(--color-danger); margin: 0; }
.st-returned-ok { background: #c8e6c9; }
.st-returned-partial { background: #ffe0b2; }
.st-deployed { background: var(--color-brand-dim); }
.row-returned { background: rgba(76, 175, 80, 0.06); }
.row-partial { background: rgba(255, 152, 0, 0.08); }
</style>
