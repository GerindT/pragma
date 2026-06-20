<template>
  <div class="card">
    <div class="schedule-head">
      <h3>{{ t('admin.eventDetail.schedule') }}</h3>
      <button v-if="editable && !editing" type="button" class="btn-ghost btn-sm" @click="startEdit">{{ t('common.edit') }}</button>
      <template v-else-if="editing">
        <button type="button" class="btn-primary btn-sm" :disabled="saving" @click="save">{{ t('common.save') }}</button>
        <button type="button" class="btn-ghost btn-sm" @click="cancelEdit">{{ t('common.cancel') }}</button>
      </template>
    </div>

    <template v-if="editing">
      <SchedulePicker
        v-model:active-date="activeDate"
        :slots="slotDefs"
        :taken-set="takenSet"
        :min-date="windowMin"
        :max-date="windowMax"
        :selections="selections"
        @toggle="onToggleSlot"
        @remove="onRemoveSlot"
        @pick="onScheduleDatePick"
      />
      <p v-if="slotConflict" class="field-error">{{ slotConflict }}</p>
    </template>

    <EventSchedule
      v-else
      :slots="slots"
      :start-date="startDate"
      :end-date="endDate"
      :space-name="spaceName"
      bare
    />
  </div>
</template>

<script setup>
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import axios from 'axios'
import SchedulePicker from '../SchedulePicker.vue'
import EventSchedule from './EventSchedule.vue'
import { useSpaceStore } from '../../stores/spaces'

const props = defineProps({
  eventId: { type: Number, required: true },
  spaceId: { type: Number, default: null },
  slots: { type: Array, default: () => [] },
  startDate: { type: String, default: '' },
  endDate: { type: String, default: '' },
  spaceName: { type: String, default: '' },
  editable: { type: Boolean, default: true },
})

const emit = defineEmits(['updated'])

const { t } = useI18n()
const spaceStore = useSpaceStore()

const editing = ref(false)
const saving = ref(false)
const slotDefs = ref([])
const takenSet = ref(new Set())
const selections = reactive({})
const activeDate = ref('')
const spaceDetail = ref(null)
const slotConflict = ref('')

const windowMin = computed(() => spaceDetail.value?.available_from || todayIso())
const windowMax = computed(() => {
  const to = spaceDetail.value?.available_to
  if (to) return to
  return new Date(Date.now() + 90 * 864e5).toISOString().slice(0, 10)
})

const slotsPayload = computed(() => {
  const out = []
  for (const [date, sel] of Object.entries(selections)) {
    if (sel?.__allday) continue
    for (const sl of slotDefs.value) {
      if (sel?.[sl.label]) {
        out.push({ date, start_time: sl.start_time, end_time: sl.end_time, label: sl.label })
      }
    }
  }
  return out.sort((a, b) => a.date.localeCompare(b.date))
})

function todayIso() {
  return new Date().toISOString().slice(0, 10)
}

function slotsToSelections(eventSlots) {
  const sel = {}
  for (const s of eventSlots || []) {
    const date = s.date || s.slot_date?.slice?.(0, 10)
    if (!date) continue
    if (!sel[date]) sel[date] = {}
    const label = s.label || 'Full Day'
    sel[date][label] = true
  }
  return sel
}

function clearSelections() {
  Object.keys(selections).forEach((k) => delete selections[k])
}

async function loadSpaceSchedule() {
  slotConflict.value = ''
  slotDefs.value = []
  takenSet.value = new Set()
  spaceDetail.value = null
  if (!props.spaceId) return

  try {
    const space = await spaceStore.getOne(props.spaceId)
    spaceDetail.value = space
    slotDefs.value = space?.slots || []
    const min = space?.available_from || todayIso()
    activeDate.value = min >= todayIso() ? min : todayIso()

    if (slotDefs.value.length) {
      const { data } = await axios.get(`/api/public/spaces/${props.spaceId}/slots`, {
        params: { from: min, to: windowMax.value },
      })
      slotDefs.value = data?.data?.slots || slotDefs.value
      const taken = (data?.data?.taken || []).map((x) => `${x.date}|${x.label}`)
      takenSet.value = new Set(taken)
      for (const s of props.slots || []) {
        const date = s.date || s.slot_date?.slice?.(0, 10)
        const label = s.label || 'Full Day'
        if (date && label) takenSet.value.delete(`${date}|${label}`)
      }
    }
  } catch {
    slotConflict.value = t('admin.events.spaceLoadFailed')
  }
}

function startEdit() {
  clearSelections()
  Object.assign(selections, slotsToSelections(props.slots))
  loadSpaceSchedule()
  editing.value = true
}

function cancelEdit() {
  editing.value = false
  slotConflict.value = ''
}

function ensureDay(date) {
  if (!selections[date]) selections[date] = {}
}

function onToggleSlot({ date, slot }) {
  if (takenSet.value.has(`${date}|${slot.label}`)) return
  ensureDay(date)
  selections[date][slot.label] = !selections[date][slot.label]
  if (!selections[date][slot.label]) {
    if (!Object.values(selections[date]).some(Boolean)) delete selections[date]
  }
  validateSlots()
}

function onRemoveSlot({ date, label, allday }) {
  if (allday || label === t('common.fullDay')) {
    delete selections[date]
    validateSlots()
    return
  }
  if (selections[date]) {
    selections[date][label] = false
    if (!Object.values(selections[date]).some(Boolean)) delete selections[date]
  }
  validateSlots()
}

function onScheduleDatePick(iso) {
  if (slotDefs.value.length) return
  if (selections[iso]) delete selections[iso]
  else selections[iso] = { __allday: true }
  validateSlots()
}

async function validateSlots() {
  slotConflict.value = ''
}

async function save() {
  const slots = slotsPayload.value
  if (props.spaceId && slotDefs.value.length && !slots.length) {
    slotConflict.value = t('admin.events.selectSchedule')
    return
  }
  saving.value = true
  slotConflict.value = ''
  try {
    await axios.put(`/api/events/${props.eventId}/slots`, {
      slots,
      space_id: props.spaceId || undefined,
    })
    editing.value = false
    emit('updated')
  } catch (err) {
    slotConflict.value = err.response?.data?.error || err.message
  } finally {
    saving.value = false
  }
}

watch(() => props.spaceId, () => {
  if (editing.value) loadSpaceSchedule()
})
</script>

<style scoped>
.schedule-head { display: flex; align-items: center; gap: 8px; margin-bottom: 12px; flex-wrap: wrap; }
.schedule-head h3 { margin: 0; font-size: 15px; font-weight: 800; flex: 1; }
.field-error { color: var(--color-danger); font-size: 12px; margin-top: 8px; }
</style>
