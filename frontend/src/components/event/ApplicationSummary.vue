<template>
  <div class="card">
    <h3>{{ t('admin.eventDetail.application') }}</h3>
    <div v-for="sec in sections" :key="sec.id" class="app-section">
      <h4>{{ sec.title }}</h4>
      <div class="field-grid">
        <div v-for="row in sec.rows" :key="row.key" class="field-row">
          <span class="field-label">{{ row.label }}</span>
          <span class="field-value">{{ row.value }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { parseApplication, applicationSections } from '../../utils/applicationDisplay.js'

const props = defineProps({
  specialRequirements: { type: String, default: '' },
})

const { t } = useI18n()

const sections = computed(() => {
  const parsed = parseApplication(props.specialRequirements)
  if (parsed.type !== 'rental_application') return []
  return applicationSections(parsed.data, t)
})
</script>

<style scoped>
.card h3 { font-size: 15px; font-weight: 800; margin-bottom: 14px; }
.app-section { margin-top: 16px; }
.app-section:first-of-type { margin-top: 0; }
.app-section h4 {
  font-size: 13px; font-weight: 700; color: var(--color-brand);
  margin-bottom: 8px; padding-bottom: 4px; border-bottom: 1px solid var(--color-border);
}
.field-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 6px 16px; }
.field-row { font-size: 13px; display: flex; flex-direction: column; gap: 2px; }
.field-label { color: var(--color-muted); font-size: 11px; font-weight: 600; text-transform: uppercase; letter-spacing: 0.03em; }
.field-value { font-weight: 500; word-break: break-word; }
@media (max-width: 600px) { .field-grid { grid-template-columns: 1fr; } }
</style>
