<template>
  <div v-if="showPanel" class="card">
    <div class="panel-head">
      <h3>{{ t('admin.eventDetail.customLayout') }}</h3>
      <div class="head-actions">
        <span v-if="!editing && hasCustomChanges" class="custom-badge">{{ t('admin.eventDetail.customLayoutBadge') }}</span>
        <template v-if="editable && space">
          <button v-if="!editing" type="button" class="btn-ghost btn-sm" @click="startEdit">{{ t('common.edit') }}</button>
          <template v-else>
            <button type="button" class="btn-primary btn-sm" :disabled="saving" @click="save">{{ t('common.save') }}</button>
            <button type="button" class="btn-ghost btn-sm" @click="cancelEdit">{{ t('common.cancel') }}</button>
          </template>
        </template>
      </div>
    </div>

    <SpaceLayoutEditor
      v-if="editing"
      :layout-json="editLayoutJson"
      :shape="spaceShape"
      :space-name="space?.name || t('admin.eventDetail.customLayoutRoom')"
      :assets="layoutAssets"
      @update:layout-json="editLayoutJson = $event"
    />

    <SpaceArrangement
      v-else-if="hasLayoutItems"
      :layout-json="displayLayoutJson"
      :shape="spaceShape"
      :name="space?.name || t('admin.eventDetail.customLayoutRoom')"
      :width="640"
      :height="400"
    />

    <div v-if="diff.added.length || diff.removed.length || diff.moved.length" class="diff-section">
      <div v-if="diff.added.length" class="diff-block">
        <h4>{{ t('admin.eventDetail.layoutAdded') }}</h4>
        <ul>
          <li v-for="(item, i) in diff.added" :key="'a' + i">{{ item }}</li>
        </ul>
      </div>
      <div v-if="diff.removed.length" class="diff-block">
        <h4>{{ t('admin.eventDetail.layoutRemoved') }}</h4>
        <ul>
          <li v-for="(item, i) in diff.removed" :key="'r' + i">{{ item }}</li>
        </ul>
      </div>
      <div v-if="diff.moved.length" class="diff-block">
        <h4>{{ t('admin.eventDetail.layoutMoved') }}</h4>
        <ul>
          <li v-for="(item, i) in diff.moved" :key="'m' + i">{{ item }}</li>
        </ul>
      </div>
    </div>

    <div v-if="editing" class="notes-block">
      <h4>{{ t('admin.eventDetail.layoutNotes') }}</h4>
      <textarea v-model="editNotes" rows="3" class="notes-input" />
    </div>
    <div v-else-if="event.custom_layout_notes" class="notes-block">
      <h4>{{ t('admin.eventDetail.layoutNotes') }}</h4>
      <p>{{ event.custom_layout_notes }}</p>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import axios from 'axios'
import SpaceArrangement from '../SpaceArrangement.vue'
import SpaceLayoutEditor from '../SpaceLayoutEditor.vue'
import { useAssetStore } from '../../stores/assets'
import { diffLayouts, hasCustomLayout } from '../../utils/layoutDiff.js'

const props = defineProps({
  event: { type: Object, required: true },
  space: { type: Object, default: null },
  editable: { type: Boolean, default: true },
})

const emit = defineEmits(['updated'])

const { t } = useI18n()
const assetStore = useAssetStore()

const editing = ref(false)
const saving = ref(false)
const editLayoutJson = ref('[]')
const editNotes = ref('')

const spaceShape = computed(() => props.space?.shape || 'rect')
const layoutAssets = computed(() => assetStore.items.filter((a) => a.status !== 'unavailable'))

const displayLayoutJson = computed(() => {
  const custom = props.event?.custom_layout_json
  if (custom && custom !== '[]') return custom
  return props.space?.layout_json || '[]'
})

const hasLayoutItems = computed(() => {
  try {
    const items = JSON.parse(displayLayoutJson.value || '[]')
    return Array.isArray(items) && items.length > 0
  } catch {
    return false
  }
})

const hasCustomChanges = computed(() =>
  hasCustomLayout(props.space?.layout_json || '', props.event?.custom_layout_json || ''),
)

const showPanel = computed(() => {
  const notes = (props.event?.custom_layout_notes || '').trim()
  return !!props.space || hasCustomChanges.value || hasLayoutItems.value || !!notes || editing.value
})

const diff = computed(() =>
  diffLayouts(props.space?.layout_json || '', displayLayoutJson.value),
)

function startEdit() {
  const custom = props.event?.custom_layout_json
  const hasCustom = custom && custom !== '[]'
  editLayoutJson.value = hasCustom ? custom : (props.space?.layout_json || '[]')
  editNotes.value = props.event?.custom_layout_notes || ''
  editing.value = true
}

function cancelEdit() {
  editing.value = false
}

async function save() {
  saving.value = true
  try {
    await axios.put(`/api/events/${props.event.id}/layout`, {
      custom_layout_json: JSON.parse(editLayoutJson.value || '[]'),
      custom_layout_notes: editNotes.value,
    })
    editing.value = false
    emit('updated')
  } catch (err) {
    alert(err.response?.data?.error || err.message)
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  if (!assetStore.items.length) await assetStore.fetchAll()
})
</script>

<style scoped>
.panel-head { display: flex; justify-content: space-between; align-items: center; gap: 12px; margin-bottom: 12px; flex-wrap: wrap; }
.panel-head h3 { margin: 0; font-size: 15px; font-weight: 800; }
.head-actions { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.custom-badge { font-size: 11px; font-weight: 700; padding: 2px 8px; background: var(--color-brand-dim); border: 1px solid var(--color-brand); }
.diff-section { margin-top: 14px; display: grid; gap: 10px; }
.diff-block h4 { font-size: 12px; font-weight: 800; margin: 0 0 4px; }
.diff-block ul { margin: 0; padding-left: 18px; font-size: 13px; }
.notes-block { margin-top: 14px; }
.notes-block h4 { font-size: 12px; font-weight: 800; margin: 0 0 6px; }
.notes-block p { margin: 0; font-size: 13px; white-space: pre-wrap; }
.notes-input { width: 100%; padding: 8px; border: 1px solid var(--color-header); font-family: inherit; font-size: 13px; }
</style>
