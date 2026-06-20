<template>
  <div class="card">
    <h3>{{ t('admin.eventDetail.spacePreview') }}</h3>
    <template v-if="space">
      <p><strong>{{ space.name }}</strong></p>
      <p class="meta">{{ t('admin.eventDetail.floorLabel', { floor: space.floor }) }} · {{ t('admin.eventDetail.capacityLabel', { n: space.capacity }) }}</p>
      <p v-if="applicationArea" class="meta">{{ t('application.fields.siperfaqja') }}: {{ applicationArea }} m²</p>
      <p v-if="hasCustomLayout" class="custom-link">{{ t('admin.eventDetail.viewCustomLayout') }}</p>
      <router-link :to="'/admin/spaces/' + space.id + '/floorplan'" class="link">{{ t('admin.eventDetail.viewFloorPlan') }}</router-link>
    </template>
    <p v-else class="unassigned">{{ t('admin.eventDetail.noSpaceAssigned') }}</p>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { parseApplication } from '../../utils/applicationDisplay.js'

const props = defineProps({
  space: { type: Object, default: null },
  specialRequirements: { type: String, default: '' },
  hasCustomLayout: { type: Boolean, default: false },
})

const { t } = useI18n()

const applicationArea = computed(() => {
  const p = parseApplication(props.specialRequirements)
  if (p.type !== 'rental_application') return ''
  return p.data?.aplikim_per?.siperfaqja || ''
})
</script>

<style scoped>
.card h3 { font-size: 15px; font-weight: 800; margin-bottom: 14px; }
.meta { font-size: 12px; color: var(--color-muted); margin: 4px 0; }
.custom-link { font-size: 12px; font-weight: 700; color: var(--color-brand); margin: 6px 0; }
.link { font-size: 13px; color: var(--color-brand); }
.unassigned { color: var(--color-muted); font-size: 13px; }
</style>
