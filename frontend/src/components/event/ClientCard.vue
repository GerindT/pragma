<template>
  <div class="card">
    <h3>{{ t('admin.eventDetail.clientInfo') }}</h3>
    <div class="client-grid">
      <div><strong>{{ t('admin.eventDetail.name') }}</strong> {{ displayName }}</div>
      <div><strong>{{ t('admin.eventDetail.email') }}</strong>
        <a v-if="displayEmail" :href="'mailto:' + displayEmail">{{ displayEmail }}</a>
        <span v-else>—</span>
      </div>
      <div><strong>{{ t('admin.eventDetail.phone') }}</strong>
        <a v-if="displayPhone" :href="'tel:' + displayPhone">{{ displayPhone }}</a>
        <span v-else>—</span>
      </div>
      <div v-if="applicant?.nipt"><strong>{{ t('application.fields.nipt') }}</strong> {{ applicant.nipt }}</div>
      <div v-if="applicant?.address"><strong>{{ t('application.fields.adresa') }}</strong> {{ applicant.address }}</div>
      <div v-if="applicant?.city"><strong>{{ t('application.fields.qyteti') }}</strong> {{ applicant.city }}</div>
      <div v-if="applicant?.entityType"><strong>{{ t('application.fields.lloji_i_entitetit') }}</strong> {{ formatEntityType(applicant.entityType) }}</div>
      <div v-if="!isRental"><strong>{{ t('admin.eventDetail.company') }}</strong> {{ event.client_company || '—' }}</div>
      <div v-if="applicant?.employees"><strong>{{ t('application.fields.numri_i_punonjesve') }}</strong> {{ applicant.employees }}</div>
    </div>
    <button v-if="displayEmail" class="btn-ghost btn-sm send-btn" @click="$emit('send-email')">{{ t('admin.eventDetail.sendEmail') }}</button>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { parseApplication, applicantFromApplication, formatEntityType } from '../../utils/applicationDisplay.js'

const props = defineProps({
  event: { type: Object, required: true },
})

defineEmits(['send-email'])

const { t } = useI18n()

const parsed = computed(() => parseApplication(props.event.special_requirements))
const isRental = computed(() =>
  props.event.submission_type === 'rental_application' || parsed.value.type === 'rental_application'
)
const applicant = computed(() =>
  isRental.value && parsed.value.type === 'rental_application' ? applicantFromApplication(parsed.value.data) : null
)

const displayName = computed(() => applicant.value?.name || props.event.client_name || '—')
const displayEmail = computed(() => applicant.value?.email || props.event.client_email || '')
const displayPhone = computed(() => applicant.value?.phone || props.event.client_phone || '')
</script>

<style scoped>
.card h3 { font-size: 15px; font-weight: 800; margin-bottom: 14px; }
.client-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; font-size: 13px; }
.client-grid a { color: var(--color-brand); }
.send-btn { margin-top: 12px; }
</style>
