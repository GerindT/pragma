<template>
  <div class="tracking-page">
    <div class="page-header">
      <h2>{{ t('customer.myRequests') }}</h2>
    </div>

    <div v-if="requests.length === 0 && !loading" class="empty-state">
      <div class="empty-icon">📋</div>
      <h3 class="empty-title">{{ t('customer.noRequests') }}</h3>
      <p class="empty-desc">{{ t('customer.emptyDesc') }}</p>
      <router-link to="/book" class="btn-primary empty-cta">{{ t('nav.bookEvent') }}</router-link>
    </div>

    <div v-if="loading" class="loading-state">
      <div class="skeleton-card" v-for="n in 3" :key="n">
        <div class="skeleton-line w-60"></div>
        <div class="skeleton-line w-40"></div>
        <div class="skeleton-line w-30"></div>
      </div>
    </div>

    <div v-if="requests.length > 0" class="requests-list">
      <div
        v-for="req in requests"
        :key="req.ref_number || req.id"
        :class="['request-card', { expanded: expandedId === (req.ref_number || req.id) }]"
      >
        <div class="card-header" @click="toggleExpand(req)">
          <div class="card-header-left">
            <div class="ref-number">{{ req.ref_number }}</div>
            <div class="event-name">{{ req.name || t('common.untitledEvent') }}</div>
          </div>
          <div class="card-header-right">
            <span :class="['badge', stageBadgeClass(req.status)]">{{ localizedStage(t, req.status) }}</span>
            <button class="btn-sm btn-ghost expand-btn">
              {{ expandedId === (req.ref_number || req.id) ? t('customer.hideDetails') : t('customer.viewDetails') }}
            </button>
          </div>
        </div>

        <div class="card-meta">
          <div class="meta-item">
            <span class="meta-label">{{ t('common.submitted') }}</span>
            <span class="meta-value">{{ formatDate(req.created_at || req.submitted_at) }}</span>
          </div>
          <div class="meta-item">
            <span class="meta-label">{{ t('customer.eventDate') }}</span>
            <span class="meta-value">{{ formatDate(req.start_date) }}</span>
          </div>
          <div class="meta-item">
            <span class="meta-label">{{ t('tracking.receipt.space') }}</span>
            <span class="meta-value">{{ req.space_name || t('common.toBeAssigned') }}</span>
          </div>
        </div>

        <div v-if="expandedId === (req.ref_number || req.id)" class="card-detail">
          <div class="stage-explanation">
            <div class="stage-explanation-icon">{{ stageIcon(req.status) }}</div>
            <p>{{ localizedStageMessage(t, req.status) }}</p>
          </div>

          <div class="detail-grid">
            <div class="detail-item">
              <span class="detail-label">{{ t('customer.eventName') }}</span>
              <span class="detail-value">{{ req.name || '—' }}</span>
            </div>
            <div class="detail-item">
              <span class="detail-label">{{ t('customer.startDate') }}</span>
              <span class="detail-value">{{ formatDate(req.start_date) }}</span>
            </div>
            <div class="detail-item">
              <span class="detail-label">{{ t('customer.endDate') }}</span>
              <span class="detail-value">{{ formatDate(req.end_date) }}</span>
            </div>
            <div class="detail-item">
              <span class="detail-label">{{ t('tracking.receipt.space') }}</span>
              <span class="detail-value">{{ req.space_name || t('common.toBeAssigned') }}</span>
            </div>
            <div class="detail-item">
              <span class="detail-label">{{ t('tracking.receipt.attendees') }}</span>
              <span class="detail-value">{{ req.attendee_count || '—' }}</span>
            </div>
            <div class="detail-item">
              <span class="detail-label">{{ t('common.status') }}</span>
              <span class="detail-value">
                <span :class="['badge', stageBadgeClass(req.status)]">{{ localizedStage(t, req.status) }}</span>
              </span>
            </div>
            <div class="detail-item detail-full" v-if="req.description">
              <span class="detail-label">{{ t('common.description') }}</span>
              <span class="detail-value">{{ req.description }}</span>
            </div>
          </div>

          <div v-if="showQuote(req)" class="quote-section">
            <h4 class="quote-heading">💰 {{ t('customer.quoteBreakdown') }}</h4>
            <table class="quote-table">
              <thead>
                <tr>
                  <th>{{ t('tracking.receipt.item') }}</th>
                  <th>{{ t('customer.quoteQty') }}</th>
                  <th>{{ t('customer.quoteRate') }}</th>
                  <th>{{ t('customer.quoteAmount') }}</th>
                </tr>
              </thead>
              <tbody>
                <template v-if="req.quote_items && req.quote_items.length">
                  <tr v-for="(item, idx) in req.quote_items" :key="idx">
                    <td>{{ item.description || item.name || t('tracking.receipt.item') + ' ' + (idx + 1) }}</td>
                    <td>{{ item.quantity || 1 }}</td>
                    <td>{{ formatCurrency(item.rate || item.unit_price || 0) }}</td>
                    <td>{{ formatCurrency(item.amount || item.total || (item.rate || 0) * (item.quantity || 1)) }}</td>
                  </tr>
                </template>
                <tr v-else>
                  <td>{{ t('customer.eventPackage') }}</td>
                  <td>1</td>
                  <td>{{ formatCurrency(req.quote_total) }}</td>
                  <td>{{ formatCurrency(req.quote_total) }}</td>
                </tr>
              </tbody>
              <tfoot>
                <tr>
                  <td colspan="3"><strong>{{ t('common.total') }}</strong></td>
                  <td><strong>{{ formatCurrency(req.quote_total) }}</strong></td>
                </tr>
              </tfoot>
            </table>
          </div>

          <div class="contact-note">
            <span class="contact-icon">📧</span>
            {{ t('tracking.questionsEmail') }}
            <a :href="'mailto:' + CONTACT_EMAIL">{{ CONTACT_EMAIL }}</a>
          </div>
        </div>
      </div>
    </div>

    <div class="toast-container" v-if="wsToasts.length">
      <TransitionGroup name="toast">
        <div v-for="toast in wsToasts" :key="toast.id" class="toast-item">
          <span class="toast-icon">🔔</span>
          <span>{{ toast.message }}</span>
          <button class="toast-close" @click="dismissToast(toast.id)">×</button>
        </div>
      </TransitionGroup>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import { useWebSocket } from '../ws'
import { CONTACT_EMAIL } from '../constants/branding'
import { localizedStage, localizedStageMessage } from '../utils/tracking'
import { stageKeyFromTracking } from '../constants/applicationForm'
import axios from 'axios'

const { t, locale } = useI18n()
const router = useRouter()
const auth = useAuthStore()

const requests = ref([])
const loading = ref(true)
const expandedId = ref(null)
const wsToasts = ref([])
let toastId = 0

if (!auth.isAuthenticated) {
  router.replace({ name: 'CustomerLogin', query: { redirect: '/track' } })
}

const { on, off } = useWebSocket()

async function fetchRequests() {
  loading.value = true
  try {
    const { data } = await axios.get('/api/customer/requests')
    requests.value = Array.isArray(data) ? data : (data.requests || data.data || [])
  } catch (e) {
    console.error('Failed to fetch requests:', e)
    requests.value = []
  } finally {
    loading.value = false
  }
}

function toggleExpand(req) {
  const id = req.ref_number || req.id
  expandedId.value = expandedId.value === id ? null : id
}

function stageBadgeClass(status) {
  const s = (status || '').toLowerCase()
  const map = {
    draft: 'badge-inquiry',
    inquiry: 'badge-inquiry',
    pending: 'badge-review',
    review: 'badge-review',
    quote_sent: 'badge-review',
    confirmed: 'badge-confirmed',
    in_progress: 'badge-in_progress',
    done: 'badge-done',
    cancelled: 'badge-cancelled',
  }
  return map[s] || ''
}

function showQuote(req) {
  if (!req?.quote_total || req.quote_total <= 0) return false
  const key = stageKeyFromTracking(req)
  return key === 'quoteSent' || key === 'confirmed' || key === 'inProgress' || key === 'done'
}

function stageIcon(status) {
  const s = (status || '').toLowerCase()
  const map = {
    draft: '📝',
    inquiry: '📝',
    pending: '🔍',
    review: '🔍',
    confirmed: '✅',
    in_progress: '🔧',
    done: '🎉',
    cancelled: '❌',
  }
  return map[s] || '📋'
}

function formatDate(dateStr) {
  if (!dateStr) return '—'
  const d = new Date(dateStr)
  return d.toLocaleDateString(locale.value, { year: 'numeric', month: 'short', day: 'numeric' })
}

function formatCurrency(val) {
  if (val == null) return '—'
  return '€' + Number(val).toLocaleString(locale.value, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function addToast(message) {
  const id = ++toastId
  wsToasts.value.push({ id, message })
  setTimeout(() => dismissToast(id), 6000)
}

function dismissToast(id) {
  wsToasts.value = wsToasts.value.filter((toast) => toast.id !== id)
}

function handleStageChange(msg) {
  const payload = msg.payload || msg.data || msg
  const refNumber = payload.ref_number || payload.event_ref

  if (!refNumber) return

  const idx = requests.value.findIndex((r) =>
    (r.ref_number || r.id) === refNumber || r.id === payload.event_id
  )

  if (idx === -1) return

  const req = requests.value[idx]

  if (payload.status && payload.status !== req.status) {
    const oldStage = localizedStage(t, req.status)
    const newStage = localizedStage(t, payload.status)
    req.status = payload.status
    if (payload.stage) req.stage = payload.stage

    addToast(t('customer.stageChanged', {
      eventName: req.name || t('common.untitledEvent'),
      oldStage,
      newStage,
    }))
  }

  if (payload.quote_total !== undefined) {
    req.quote_total = payload.quote_total
    if (payload.quote_items) req.quote_items = payload.quote_items
  }
}

onMounted(() => {
  fetchRequests()
  on('stage_change', handleStageChange)
  on('event_updated', handleStageChange)
})

onUnmounted(() => {
  off('stage_change', handleStageChange)
  off('event_updated', handleStageChange)
})
</script>

<style scoped>
.tracking-page {
  font-family: 'Inter', sans-serif;
  background: var(--color-surface);
  min-height: calc(100vh - 64px);
  padding: 40px 32px;
  max-width: 960px;
  margin: 0 auto;
}

.page-header {
  margin-bottom: 32px;
}
.page-header h2 {
  font-size: 32px;
  font-weight: 800;
  color: var(--color-text);
}

.empty-state {
  text-align: center;
  padding: 80px 32px;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 8px 8px 0 var(--color-brand);
}
.empty-icon { font-size: 56px; margin-bottom: 16px; }
.empty-title { font-size: 24px; font-weight: 800; color: var(--color-text); margin-bottom: 8px; }
.empty-desc { font-size: 15px; color: var(--color-muted); margin-bottom: 24px; }
.empty-cta {
  display: inline-block;
  background: var(--color-bg);
  color: #fff;
  border: 2px solid var(--color-bg);
  padding: 14px 36px;
  font-size: 15px;
  font-weight: 700;
  text-decoration: none;
  box-shadow: 4px 4px 0 var(--color-brand);
  transition: all 0.15s;
  cursor: pointer;
  font-family: 'Inter', sans-serif;
}
.empty-cta:hover {
  box-shadow: 2px 2px 0 var(--color-brand);
  transform: translate(2px, 2px);
}

.skeleton-card {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  padding: 24px;
  margin-bottom: 16px;
}
.skeleton-line {
  height: 16px;
  background: var(--color-border);
  margin-bottom: 10px;
  border-radius: 0;
}
.skeleton-line:last-child { margin-bottom: 0; }
.w-60 { width: 60%; }
.w-40 { width: 40%; }
.w-30 { width: 30%; }

.requests-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.request-card {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  transition: all 0.2s;
  cursor: default;
}
.request-card:hover {
  box-shadow: 0 6px 18px rgba(0,0,0,0.5);
  transform: translate(-1px, -1px);
}
.request-card.expanded {
  box-shadow: 0 6px 18px rgba(0,0,0,0.5);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 20px 24px;
  cursor: pointer;
  gap: 16px;
}
.card-header-left {
  flex: 1;
  min-width: 0;
}
.ref-number {
  font-family: 'Courier New', monospace;
  font-size: 14px;
  font-weight: 800;
  color: var(--color-brand);
  margin-bottom: 4px;
}
.event-name {
  font-size: 18px;
  font-weight: 800;
  color: var(--color-text);
}
.card-header-right {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.expand-btn {
  white-space: nowrap;
}

.card-meta {
  display: flex;
  gap: 32px;
  padding: 0 24px 16px;
  border-bottom: 1px solid var(--color-header);
}
.meta-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.meta-label {
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  color: var(--color-muted);
  letter-spacing: 0.5px;
}
.meta-value {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text);
}

.card-detail {
  padding: 24px;
  border-top: 0;
}

.stage-explanation {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  padding: 16px;
  margin-bottom: 20px;
}
.stage-explanation-icon {
  font-size: 24px;
  flex-shrink: 0;
}
.stage-explanation p {
  margin: 0;
  font-size: 14px;
  line-height: 1.5;
  color: var(--color-text);
}

.detail-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  margin-bottom: 20px;
}
.detail-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.detail-full {
  grid-column: 1 / -1;
}
.detail-label {
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  color: var(--color-muted);
  letter-spacing: 0.5px;
}
.detail-value {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text);
}

.quote-section {
  margin-bottom: 20px;
}
.quote-heading {
  font-size: 16px;
  font-weight: 800;
  margin-bottom: 12px;
  color: var(--color-text);
}
.quote-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}
.quote-table th,
.quote-table td {
  padding: 8px 12px;
  border: 1px solid var(--color-header);
  text-align: left;
}
.quote-table thead {
  background: var(--color-bg);
  color: #fff;
}
.quote-table tfoot td {
  font-weight: 800;
}

.contact-note {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: #555;
}
.contact-icon {
  font-size: 15px;
}
.contact-note a {
  color: var(--color-brand);
  font-weight: 700;
  text-decoration: none;
}

.toast-container {
  position: fixed;
  bottom: 24px;
  right: 24px;
  z-index: 1000;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.toast-item {
  display: flex;
  align-items: center;
  gap: 10px;
  background: var(--color-bg);
  color: #fff;
  border: 2px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  padding: 12px 16px;
  font-size: 13px;
  font-weight: 600;
  max-width: 360px;
}
.toast-close {
  background: none;
  border: none;
  color: #fff;
  font-size: 18px;
  cursor: pointer;
  margin-left: auto;
}
.toast-enter-active,
.toast-leave-active {
  transition: all 0.3s ease;
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateX(20px);
}

@media (max-width: 768px) {
  .tracking-page {
    padding: 24px 16px;
  }
  .card-meta {
    flex-direction: column;
    gap: 12px;
  }
  .detail-grid {
    grid-template-columns: 1fr;
  }
  .card-header {
    flex-direction: column;
  }
}
</style>
