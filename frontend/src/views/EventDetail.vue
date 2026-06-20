<template>
  <section v-if="event">
    <Breadcrumb />
    <EventHeader
      :event="event"
      :next-stage="nextStage"
      :can-send-quote="canSendQuote"
      @export-pdf="exportPDF"
      @export-quote="exportQuote"
      @send-quote="sendQuote"
      @cycle-stage="cycleStage"
    />

    <div class="detail-grid">
      <div class="detail-main">
        <ClientCard :event="event" @send-email="sendEmail" />

        <EventScheduleEditor
          v-if="hasSlots || event.start_date"
          class="section-gap"
          :event-id="event.id"
          :space-id="event.space_id"
          :slots="event.slots || []"
          :start-date="event.start_date"
          :end-date="event.end_date"
          :space-name="space?.name || ''"
          @updated="refreshEvent"
        />

        <ApplicationSummary
          v-if="isRental"
          class="section-gap"
          :special-requirements="event.special_requirements"
        />

        <div v-else class="card section-gap">
          <h3>{{ t('admin.eventDetail.eventDetails') }}</h3>
          <div class="client-grid">
            <div><strong>{{ t('admin.eventDetail.type') }}</strong> {{ event.event_type || '—' }}</div>
            <div><strong>{{ t('admin.eventDetail.date') }}</strong> {{ event.start_date?.slice(0, 10) || '—' }}</div>
            <div v-if="event.setup_date"><strong>{{ t('admin.eventDetail.setup') }}</strong> {{ event.setup_date?.slice(0, 10) }}</div>
            <div v-if="event.teardown_date"><strong>{{ t('admin.eventDetail.teardown') }}</strong> {{ event.teardown_date?.slice(0, 10) }}</div>
            <div><strong>{{ t('admin.eventDetail.attendees') }}</strong> {{ event.attendee_count || 0 }}</div>
            <div><strong>{{ t('admin.eventDetail.space') }}</strong>
              <router-link v-if="space" :to="'/admin/spaces/' + space.id + '/floorplan'">{{ space.name }}</router-link>
              <span v-else>{{ t('admin.eventDetail.unassigned') }}</span>
            </div>
            <div><strong>{{ t('admin.eventDetail.catering') }}</strong> {{ event.catering_required ? t('common.yes') : t('common.no') }}</div>
            <div><strong>{{ t('admin.eventDetail.av') }}</strong> {{ event.av_required ? t('common.yes') : t('common.no') }}</div>
          </div>
          <div v-if="plainSpecialReqs" class="special-reqs">
            <strong>{{ t('admin.eventDetail.specialRequirements') }}</strong>
            <p>{{ plainSpecialReqs }}</p>
          </div>
        </div>

        <CustomLayoutPanel
          class="section-gap"
          :event="event"
          :space="space"
          @updated="refreshEvent"
        />

        <MaterialsPanel
          v-if="event"
          class="section-gap"
          :event-id="event.id"
          :event-space-id="event.space_id"
          :event-slots="event.slots || []"
          @updated="refreshEvent"
        />

        <EventTaskBoard v-if="event" :event-id="event.id" class="section-gap" />

        <NotesAndActivity
          class="section-gap"
          :notes="notes"
          :change-log="event.change_log"
          :quote-history="event.quote_history"
          @save-notes="saveNotes"
        />
      </div>

      <div class="detail-sidebar">
        <QuotePanel
          :event-id="event.id"
          :quote-total="event.quote_total"
          :quote-breakdown="event.quote_breakdown"
          :quote-history="event.quote_history"
          @export="exportQuote"
        />

        <SpacePreview
          class="section-gap"
          :space="space"
          :special-requirements="event.special_requirements"
          :has-custom-layout="hasCustomLayoutFlag"
        />

        <div v-if="isRental && customerOffer" class="card section-gap">
          <h3>{{ t('admin.eventDetail.customerOffer') }}</h3>
          <div class="offer-grid">
            <div v-if="customerOffer.perM2"><span>{{ t('application.fields.oferta_juaj_per_m2_eur') }}</span><strong>€{{ customerOffer.perM2 }}</strong></div>
            <div v-if="customerOffer.monthly"><span>{{ t('application.fields.qira_mujore_sipas_ofertes') }}</span><strong>€{{ customerOffer.monthly }}</strong></div>
          </div>
          <p class="offer-note">{{ t('admin.eventDetail.customerOfferNote') }}</p>
        </div>

        <div class="card section-gap">
          <h3>{{ t('admin.eventDetail.documents') }}</h3>
          <div v-for="(doc, i) in documents" :key="i" class="doc-row">
            <a
              v-if="docLink(doc)"
              :href="doc.url"
              target="_blank"
              rel="noopener"
              class="doc-name"
            >{{ doc.name }}</a>
            <span v-else class="doc-name">{{ doc.name }}</span>
            <span class="doc-date">{{ doc.uploaded_at?.slice(0, 10) }}</span>
          </div>
          <p v-if="!documents.length" class="empty">{{ t('admin.eventDetail.noDocuments') }}</p>
          <label class="btn-ghost btn-sm upload-label" :class="{ disabled: uploadingDoc }">
            {{ uploadingDoc ? t('common.uploading') : t('admin.eventDetail.uploadDocument') }}
            <input
              type="file"
              hidden
              accept=".pdf,.png,.jpg,.jpeg,.webp,.gif,.doc,.docx,.xls,.xlsx,.txt"
              :disabled="uploadingDoc"
              @change="onDocUpload"
            />
          </label>
        </div>

        <div class="card section-gap">
          <h3>{{ t('admin.eventDetail.quickStats') }}</h3>
          <div class="stat-row"><span>{{ t('admin.eventDetail.daysUntilEvent') }}</span><span>{{ daysUntil }}</span></div>
          <div class="stat-row"><span>{{ t('admin.eventDetail.tasksDoneStat') }}</span><span>{{ taskPercent }}%</span></div>
          <div class="stat-row"><span>{{ t('admin.eventDetail.lastUpdated') }}</span><span>{{ event.updated_at?.slice(0, 10) }}</span></div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import axios from 'axios'
import { useEventStore } from '../stores/events.js'
import { useSpaceStore } from '../stores/spaces.js'
import { useTaskStore } from '../stores/tasks.js'
import { localizedAdminStatus } from '../utils/tracking.js'
import { parseApplication } from '../utils/applicationDisplay.js'
import { hasCustomLayout } from '../utils/layoutDiff.js'
import Breadcrumb from '../components/Breadcrumb.vue'
import EventHeader from '../components/event/EventHeader.vue'
import ClientCard from '../components/event/ClientCard.vue'
import ApplicationSummary from '../components/event/ApplicationSummary.vue'
import EventScheduleEditor from '../components/event/EventScheduleEditor.vue'
import QuotePanel from '../components/event/QuotePanel.vue'
import NotesAndActivity from '../components/event/NotesAndActivity.vue'
import SpacePreview from '../components/event/SpacePreview.vue'
import CustomLayoutPanel from '../components/event/CustomLayoutPanel.vue'
import MaterialsPanel from '../components/event/MaterialsPanel.vue'
import EventTaskBoard from '../components/event/EventTaskBoard.vue'

const { t } = useI18n()
const route = useRoute()
const eventStore = useEventStore()
const spaceStore = useSpaceStore()
const taskStore = useTaskStore()

const notes = ref('')
const uploadingDoc = ref(false)

const event = computed(() => eventStore.items.find((e) => e.id === Number(route.params.id)))

const parsedApp = computed(() => parseApplication(event.value?.special_requirements))
const isRental = computed(() =>
  event.value?.submission_type === 'rental_application' || parsedApp.value.type === 'rental_application'
)
const plainSpecialReqs = computed(() =>
  parsedApp.value.type === 'plain_text' ? parsedApp.value.text : ''
)
const hasSlots = computed(() => (event.value?.slots || []).length > 0)

const space = computed(() => {
  const sid = event.value?.space_id
  if (!sid) return null
  return spaceStore.items.find((s) => s.id === sid) || null
})

const hasCustomLayoutFlag = computed(() => {
  const raw = event.value?.custom_layout_json || ''
  const notes = (event.value?.custom_layout_notes || '').trim()
  if (notes) return true
  if (!raw || raw === '[]') return false
  return hasCustomLayout(space.value?.layout_json || '', raw)
})

const customerOffer = computed(() => {
  if (parsedApp.value.type !== 'rental_application') return null
  const o = parsedApp.value.data?.oferta_juaj || {}
  return {
    perM2: o.oferta_juaj_per_m2_eur || '',
    monthly: o.qira_mujore_sipas_ofertes || '',
  }
})

const eventTasks = computed(() => taskStore.forEvent(Number(route.params.id)))
const taskTotal = computed(() => eventTasks.value.length)
const taskDone = computed(() => eventTasks.value.filter((tk) => tk.status === 'done').length)
const taskPercent = computed(() => (taskTotal.value ? Math.round((taskDone.value / taskTotal.value) * 100) : 0))

const daysUntil = computed(() => {
  if (!event.value?.start_date) return 0
  return Math.ceil((new Date(event.value.start_date) - new Date()) / 86400000)
})

const nextStage = computed(() => {
  const stages = ['draft', 'pending', 'confirmed', 'in_progress', 'done']
  const idx = stages.indexOf(event.value?.status)
  const next = stages[idx + 1] || 'done'
  return localizedAdminStatus(t, next === 'draft' ? 'inquiry' : next === 'pending' ? 'review' : next)
})

const canSendQuote = computed(() => {
  const e = event.value
  if (!e) return false
  const label = (e.status_label || '').toLowerCase()
  if (label.includes('quote sent')) return false
  if (e.materials_status === 'pending') return false
  return e.status === 'draft' || e.status === 'pending' || e.status === 'review' || e.materials_status === 'approved'
})

const documents = computed(() => {
  const raw = event.value?.document_urls
  if (!raw || raw === '[]') return []
  try {
    return typeof raw === 'string' ? JSON.parse(raw) : raw
  } catch {
    return []
  }
})

function docLink(doc) {
  return doc?.url && doc.url !== '#'
}

async function onDocUpload(e) {
  const file = e.target.files?.[0]
  e.target.value = ''
  if (!file || !event.value) return
  uploadingDoc.value = true
  try {
    const form = new FormData()
    form.append('file', file)
    await axios.post(`/api/events/${event.value.id}/documents`, form, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
    await refreshEvent()
  } catch (err) {
    alert(t('common.exportFailed', { error: err.response?.data?.error || err.message }))
  } finally {
    uploadingDoc.value = false
  }
}

async function saveNotes(val) {
  if (!event.value) return
  await axios.patch(`/api/events/${event.value.id}/notes`, { internal_notes: val })
  await refreshEvent()
}

async function cycleStage() {
  const map = { draft: 'pending', pending: 'confirmed', confirmed: 'in_progress', in_progress: 'done' }
  const ns = map[event.value?.status] || 'done'
  await eventStore.update(event.value.id, { ...event.value, status: ns })
  await refreshEvent()
}

async function refreshEvent() {
  await eventStore.fetchOne(route.params.id, true)
  if (event.value) notes.value = event.value.internal_notes || ''
}

async function downloadExport(path, filename) {
  try {
    const resp = await axios.get(path, { responseType: 'blob' })
    const url = window.URL.createObjectURL(new Blob([resp.data]))
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    document.body.appendChild(a)
    a.click()
    a.remove()
    window.URL.revokeObjectURL(url)
  } catch (e) {
    alert(t('common.exportFailed', { error: e.response?.data?.error || e.message }))
  }
}

function exportPDF() {
  downloadExport(`/api/events/${route.params.id}/export/pdf`, `pyramid-event-${route.params.id}.pdf`)
}
function exportQuote() {
  downloadExport(`/api/events/${route.params.id}/export/quote`, `pyramid-quote-${route.params.id}.pdf`)
}
async function sendQuote() {
  if (!event.value) return
  try {
    await eventStore.sendQuote(event.value.id)
    await refreshEvent()
    const email = event.value.client_email
    const ref = event.value.ref_number || ''
    const total = Number(event.value.quote_total || 0).toFixed(2)
    if (email) {
      const subject = encodeURIComponent(`Your Pyramid quote — ${ref}`)
      const body = encodeURIComponent(`Hello,\n\nYour quote for ${event.value.name} is ready.\nReference: ${ref}\nTotal: €${total}\n\nPlease reply to confirm.\n\nPyramid x Pragma`)
      window.location.href = `mailto:${email}?subject=${subject}&body=${body}`
    }
  } catch (e) {
    alert(t('common.exportFailed', { error: e.response?.data?.error || e.message }))
  }
}
function sendEmail() {
  const email = event.value?.client_email
  if (email) window.location.href = `mailto:${email}`
}

onMounted(async () => {
  await Promise.all([
    eventStore.fetchOne(route.params.id, true),
    spaceStore.fetchAll(),
    taskStore.fetchByEvent(Number(route.params.id)),
  ])
  if (event.value) notes.value = event.value.internal_notes || ''
})
</script>

<style scoped>
.detail-grid { display: grid; grid-template-columns: 1fr 340px; gap: 24px; }
.section-gap { margin-top: 16px; }
.card h3 { font-size: 15px; font-weight: 800; margin-bottom: 14px; }
.client-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; font-size: 13px; }
.client-grid a { color: var(--color-brand); }
.special-reqs { margin-top: 12px; font-size: 13px; }
.special-reqs p { white-space: pre-wrap; margin-top: 4px; }
.phase-note { font-size: 13px; color: var(--color-muted); margin: 0; }
.offer-grid { display: flex; flex-direction: column; gap: 8px; font-size: 13px; }
.offer-grid div { display: flex; justify-content: space-between; }
.offer-note { font-size: 11px; color: var(--color-muted); margin-top: 8px; }
.doc-row { display: flex; justify-content: space-between; padding: 8px 0; border-bottom: 1px solid var(--color-border); font-size: 13px; gap: 8px; }
.doc-name { flex: 1; color: var(--color-text); text-decoration: none; font-weight: 600; }
a.doc-name { color: var(--color-brand); }
a.doc-name:hover { text-decoration: underline; }
.doc-date { color: var(--color-muted); font-size: 11px; flex-shrink: 0; }
.upload-label { display: inline-block; margin-top: 8px; cursor: pointer; }
.upload-label.disabled { opacity: 0.6; pointer-events: none; }
.empty { font-size: 13px; color: var(--color-muted); }
.stat-row { display: flex; justify-content: space-between; padding: 8px 0; border-bottom: 1px solid var(--color-border); font-size: 13px; }
@media (max-width: 900px) { .detail-grid { grid-template-columns: 1fr; } }
</style>
