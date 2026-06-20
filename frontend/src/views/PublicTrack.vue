<template>
  <div class="track-page">
    <div class="track-container">
      <div class="page-header">
        <h2>{{ t('tracking.title') }}</h2>
        <p class="page-desc">{{ t('tracking.subtitle') }}</p>
      </div>

      <div class="track-search">
        <input
          v-model="searchRef"
          :placeholder="t('tracking.searchPlaceholder')"
          @keyup.enter="goTrack"
        />
        <button class="btn-primary btn-sm" @click="goTrack">{{ t('tracking.trackButton') }}</button>
      </div>

      <div v-if="auth.isCustomer && myRequests.length" class="my-requests">
        <div class="my-requests-label">{{ t('tracking.yourRequests') }}</div>
        <div class="my-requests-list">
          <button
            v-for="r in myRequests"
            :key="r.ref_number || r.id"
            class="my-request-chip"
            @click="goTrackRef(r.ref_number)"
          >
            <span class="chip-ref">{{ r.ref_number }}</span>
            <span class="chip-name">{{ r.name || t('common.untitledEvent') }}</span>
          </button>
        </div>
      </div>

      <div v-if="notFound" class="receipt receipt-error">
        <div class="receipt-body">
          <div class="nf-icon">✕</div>
          <h3>{{ t('tracking.notFound') }}</h3>
          <p>{{ t('tracking.notFoundHint') }}</p>
          <p class="nf-hint">{{ t('tracking.formatHint') }}</p>
          <a href="/spaces" class="btn-primary">{{ t('tracking.submitNewRequest') }}</a>
        </div>
      </div>

      <div v-if="loading" class="receipt">
        <div class="receipt-body loading-body">{{ t('tracking.loadingReceipt') }}</div>
      </div>

      <div v-if="data && !loading" ref="receiptEl" class="receipt slide-up">
        <div class="receipt-top">
          <div class="receipt-logo">▲</div>
          <div class="receipt-brand">{{ LOGO_MAIN }} × {{ LOGO_SUB }}</div>
          <div class="receipt-type">{{ t('tracking.receipt.title') }}</div>
        </div>

        <div class="receipt-divider">- - - - - - - - - - - - - - - - - - - -</div>

        <div class="receipt-ref-block">
          <span class="receipt-ref-label">{{ t('tracking.receipt.reference') }}</span>
          <span class="receipt-ref-value">{{ data.ref_number || "—" }}</span>
          <span class="receipt-date">{{ t('tracking.receipt.issued', { date: fmtDate(data.created_at) }) }}</span>
        </div>

        <div class="receipt-divider">- - - - - - - - - - - - - - - - - - - -</div>

        <div class="receipt-status-row">
          <span class="status-badge" :class="statusClass">{{ localizedStage(t, data) }}</span>
        </div>

        <div class="stage-track">
          <div class="stage-rail">
            <div class="stage-rail-fill" :style="{ width: stageProgress }"></div>
          </div>
          <div v-for="(s, i) in stages" :key="s.key" class="stage-step">
            <div :class="['stage-dot', { done: s.done, current: s.current, pending: !s.done && !s.current }]">
              <span v-if="s.done">✓</span>
              <span v-else>{{ i + 1 }}</span>
            </div>
            <span :class="['stage-name', { active: s.done || s.current }]">{{ s.label }}</span>
          </div>
        </div>

        <div class="status-msg">{{ localizedStageMessage(t, data) }}</div>

        <div class="receipt-divider thin">- - - - - - - - - - - - - - - - - - - -</div>

        <table class="receipt-table">
          <thead>
            <tr>
              <th>{{ t('tracking.receipt.item') }}</th>
              <th>{{ t('tracking.receipt.detail') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in receiptRows" :key="row.label">
              <td>{{ row.label }}</td>
              <td>{{ row.value }}</td>
            </tr>
          </tbody>
        </table>

        <div class="receipt-divider thin">- - - - - - - - - - - - - - - - - - - -</div>

        <div v-if="data.quote_total" class="receipt-total">
          <span>{{ t('tracking.receipt.quoteTotal') }}</span>
          <span class="total-amount">€{{ data.quote_total?.toFixed(2) || "0.00" }}</span>
        </div>
        <div v-else class="receipt-total muted">
          <span>{{ t('tracking.receipt.quote') }}</span>
          <span>{{ t('tracking.receipt.quotePending') }}</span>
        </div>

        <div class="receipt-divider">- - - - - - - - - - - - - - - - - - - -</div>

        <div class="receipt-footer">
          <p>{{ t('tracking.lastUpdated', { time: formatTimeAgo(data.stage_updated_at) }) }}</p>
          <p>{{ t('tracking.questionsEmail') }} <a :href="'mailto:' + CONTACT_EMAIL">{{ CONTACT_EMAIL }}</a></p>
          <p class="receipt-thanks">{{ t('tracking.receipt.thankYou') }}</p>
        </div>

        <div class="receipt-tear"></div>
      </div>

      <div v-if="data && !loading" class="receipt-actions">
        <button class="btn-primary btn-sm" @click="downloadPdf" :disabled="pdfLoading">
          {{ pdfLoading ? t('tracking.generating') : t('tracking.downloadPdf') }}
        </button>
        <button class="btn-ghost btn-sm" @click="copyLink">
          {{ copied ? t('tracking.copied') : t('tracking.copyLink') }}
        </button>
      </div>

      <div v-if="data" class="share-box">
        <div class="share-label">{{ t('tracking.trackingLink') }}</div>
        <input :value="shareUrl" readonly class="share-input" @focus="$event.target.select()" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useAuthStore } from "../stores/auth";
import { LOGO_MAIN, LOGO_SUB, CONTACT_EMAIL } from "../constants/branding";
import { localizedStage, localizedStageMessage, trackingStages, timeAgo } from "../utils/tracking";
import { stageKeyFromTracking } from "../constants/applicationForm";
import axios from "axios";

const { t, locale } = useI18n();
const route = useRoute();
const router = useRouter();
const auth = useAuthStore();

const data = ref(null);
const loading = ref(false);
const notFound = ref(false);
const searchRef = ref("");
const copied = ref(false);
const pdfLoading = ref(false);
const myRequests = ref([]);
const receiptEl = ref(null);

const STAGE_TO_STATUS = {
  Inquiry: "inquiry",
  Review: "review",
  "Quote Sent": "quote_sent",
  Confirmed: "confirmed",
  "In Progress": "in_progress",
  Done: "done",
  Cancelled: "cancelled",
};

const trackStatus = computed(() => {
  if (!data.value) return "inquiry";
  return stageKeyFromTracking(data.value);
});

const stages = computed(() => trackingStages(t, data.value || "inquiry"));

const stageProgress = computed(() => {
  const list = stages.value;
  const currentIdx = list.findIndex((s) => s.current);
  if (currentIdx < 0) return "0%";
  return (currentIdx / (list.length - 1)) * 100 + "%";
});

const statusClass = computed(() => {
  const s = (trackStatus.value || "inquiry").toLowerCase();
  return `status-${s}`;
});

const receiptRows = computed(() => {
  if (!data.value) return [];
  const d = data.value;
  return [
    { label: t("tracking.receipt.event"), value: d.event_name || "—" },
    { label: t("tracking.receipt.type"), value: d.event_type || "—" },
    { label: t("tracking.receipt.eventDate"), value: fmtDate(d.event_date) },
    { label: t("tracking.receipt.endDate"), value: fmtDate(d.event_end_date) },
    { label: t("tracking.receipt.attendees"), value: d.attendee_count ?? "—" },
    { label: t("tracking.receipt.space"), value: d.space_name || t("common.toBeAssigned") },
    { label: t("tracking.receipt.avEquipment"), value: d.av_required ? t("common.yes") : t("common.no") },
    { label: t("tracking.receipt.catering"), value: d.catering_required ? t("common.yes") : t("common.no") },
  ];
});

const shareUrl = computed(() => {
  const ref = data.value?.ref_number || route.params.ref;
  return ref ? window.location.origin + "/track/" + encodeURIComponent(ref) : window.location.origin + "/track";
});

function normalizeRef(input) {
  return input.trim().toUpperCase();
}

function fmtDate(d) {
  return d
    ? new Date(d).toLocaleDateString(locale.value, { year: "numeric", month: "short", day: "numeric" })
    : "—";
}

function formatTimeAgo(iso) {
  return timeAgo(t, iso) || "—";
}

async function fetchTrack(ref) {
  const normalized = normalizeRef(ref);
  if (!normalized) return;

  loading.value = true;
  notFound.value = false;
  data.value = null;
  try {
    const { data: resp } = await axios.get("/api/public/track/" + encodeURIComponent(normalized));
    const d = resp.data || resp;
    data.value = d;
    searchRef.value = d.ref_number || normalized;
  } catch {
    notFound.value = true;
  } finally {
    loading.value = false;
  }
}

async function fetchMyRequests() {
  if (!auth.isCustomer) return;
  try {
    const { data: resp } = await axios.get("/api/customer/requests");
    myRequests.value = resp.data || resp || [];
  } catch {
    myRequests.value = [];
  }
}

function goTrackRef(ref) {
  if (!ref) return;
  router.push("/track/" + encodeURIComponent(ref));
}

function goTrack() {
  const ref = normalizeRef(searchRef.value);
  if (!ref) return;
  if (route.params.ref === ref) {
    fetchTrack(ref);
    return;
  }
  router.push("/track/" + encodeURIComponent(ref));
}

async function copyLink() {
  try {
    await navigator.clipboard.writeText(shareUrl.value);
    copied.value = true;
    setTimeout(() => (copied.value = false), 2000);
  } catch {}
}

async function downloadPdf() {
  const d = data.value;
  if (!d) return;

  pdfLoading.value = true;
  try {
    const { jsPDF } = await import("jspdf");
    const doc = new jsPDF({ unit: "mm", format: "a5" });
    const w = doc.internal.pageSize.getWidth();
    const m = 14;
    let y = m;
    const status = trackStatus.value;

    const line = () => {
      doc.setDrawColor(180);
      doc.setLineDashPattern([1, 1], 0);
      doc.line(m, y, w - m, y);
      doc.setLineDashPattern([], 0);
      y += 6;
    };

    const row = (label, value) => {
      doc.setFont("helvetica", "normal");
      doc.setFontSize(9);
      doc.setTextColor(100);
      doc.text(label, m, y);
      doc.setFont("helvetica", "bold");
      doc.setTextColor(10);
      doc.text(String(value), w - m, y, { align: "right" });
      y += 6;
    };

    doc.setFont("helvetica", "bold");
    doc.setFontSize(16);
    doc.setTextColor(10);
    doc.text(`${LOGO_MAIN} × ${LOGO_SUB}`, w / 2, y, { align: "center" });
    y += 6;
    doc.setFont("helvetica", "normal");
    doc.setFontSize(9);
    doc.setTextColor(100);
    doc.text(t("tracking.receipt.pdfTitle"), w / 2, y, { align: "center" });
    y += 8;
    line();

    doc.setFont("courier", "bold");
    doc.setFontSize(13);
    doc.setTextColor(255, 92, 0);
    doc.text(d.ref_number || "—", w / 2, y, { align: "center" });
    y += 5;
    doc.setFont("helvetica", "normal");
    doc.setFontSize(8);
    doc.setTextColor(100);
    doc.text(t("tracking.receipt.issued", { date: fmtDate(d.created_at) }), w / 2, y, { align: "center" });
    y += 8;
    line();

    doc.setFont("helvetica", "bold");
    doc.setFontSize(11);
    doc.setTextColor(10);
    doc.text(t("tracking.receipt.status", { stage: localizedStage(t, status) }), w / 2, y, { align: "center" });
    y += 6;
    doc.setFont("helvetica", "normal");
    doc.setFontSize(9);
    doc.setTextColor(60);
    const msg = doc.splitTextToSize(localizedStageMessage(t, status), w - m * 2);
    doc.text(msg, w / 2, y, { align: "center" });
    y += msg.length * 4 + 4;
    line();

    receiptRows.value.forEach((r) => row(r.label, r.value));
    y += 2;
    line();

    doc.setFont("helvetica", "bold");
    doc.setFontSize(11);
    doc.setTextColor(10);
    if (d.quote_total) {
      doc.text(t("tracking.receipt.quoteTotal"), m, y);
      doc.setTextColor(255, 92, 0);
      doc.text("€" + d.quote_total.toFixed(2), w - m, y, { align: "right" });
    } else {
      doc.text(`${t("tracking.receipt.quote")}: ${t("tracking.receipt.quotePending")}`, m, y);
    }
    y += 10;
    line();

    doc.setFont("helvetica", "normal");
    doc.setFontSize(8);
    doc.setTextColor(100);
    doc.text(t("tracking.lastUpdated", { time: formatTimeAgo(d.stage_updated_at) }), w / 2, y, { align: "center" });
    y += 4;
    doc.text(CONTACT_EMAIL, w / 2, y, { align: "center" });
    y += 4;
    doc.text(t("tracking.receipt.thankYou"), w / 2, y, { align: "center" });

    doc.save((d.ref_number || "receipt") + ".pdf");
  } finally {
    pdfLoading.value = false;
  }
}

onMounted(() => {
  fetchMyRequests();
  if (route.params.ref) {
    searchRef.value = route.params.ref;
    fetchTrack(route.params.ref);
  }
});

watch(
  () => route.params.ref,
  (ref) => {
    if (ref) {
      searchRef.value = ref;
      fetchTrack(ref);
    } else {
      data.value = null;
      notFound.value = false;
      loading.value = false;
    }
  },
);
</script>

<style scoped>
.track-page {
  width: 100%;
  min-height: calc(100vh - 64px);
  background: var(--color-cream);
  padding: 48px 20px 64px;
}
.track-container {
  max-width: 480px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 24px;
}
.page-header {
  text-align: center;
  scroll-margin-top: 80px;
}
.page-header h2 {
  font-size: clamp(24px, 5vw, 30px);
  font-weight: 800;
  color: var(--color-black);
  margin: 0 0 6px;
}
.page-desc {
  font-size: 14px;
  color: var(--color-gray-500);
  margin: 0;
}

.track-search {
  display: flex;
  gap: 10px;
}
.track-search input {
  flex: 1;
  font-family: monospace;
  font-size: 15px;
  min-width: 0;
}

.my-requests {
  background: var(--color-white);
  border: 2px solid var(--color-black);
  padding: 14px 16px;
}
.my-requests-label {
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  color: var(--color-gray-500);
  margin-bottom: 8px;
}
.my-requests-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.my-request-chip {
  display: flex;
  flex-direction: column;
  gap: 2px;
  background: var(--color-orange-light);
  border: 1px solid var(--color-gray-300);
  padding: 8px 12px;
  cursor: pointer;
  font-family: inherit;
  text-align: left;
}
.my-request-chip:hover {
  border-color: var(--color-orange);
}
.chip-ref {
  font-family: monospace;
  font-size: 11px;
  font-weight: 700;
  color: var(--color-orange);
}
.chip-name {
  font-size: 12px;
  color: var(--color-black);
}

.receipt {
  background: var(--color-white);
  border: 2px solid var(--color-black);
  box-shadow: 6px 6px 0 var(--color-black);
  font-family: "Courier New", Courier, monospace;
  position: relative;
}
.receipt-error .receipt-body {
  text-align: center;
  padding: 40px 24px;
  font-family: var(--font-body);
}
.loading-body {
  text-align: center;
  padding: 48px;
  font-family: var(--font-body);
  color: var(--color-gray-500);
}

.receipt-top {
  text-align: center;
  padding: 28px 24px 16px;
  font-family: var(--font-body);
}
.receipt-logo {
  font-size: 28px;
  color: var(--color-orange);
  margin-bottom: 4px;
}
.receipt-brand {
  font-size: 16px;
  font-weight: 900;
  letter-spacing: 1px;
  color: var(--color-black);
}
.receipt-type {
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 2px;
  color: var(--color-gray-500);
  margin-top: 4px;
}

.receipt-divider {
  text-align: center;
  font-size: 11px;
  color: var(--color-gray-300);
  letter-spacing: 2px;
  padding: 0 16px;
  overflow: hidden;
  white-space: nowrap;
  user-select: none;
}
.receipt-divider.thin {
  font-size: 10px;
  padding: 0 24px;
}

.receipt-ref-block {
  text-align: center;
  padding: 16px 24px;
  font-family: var(--font-body);
}
.receipt-ref-label {
  display: block;
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 1px;
  color: var(--color-gray-500);
  margin-bottom: 6px;
}
.receipt-ref-value {
  display: block;
  font-family: "Courier New", Courier, monospace;
  font-size: 20px;
  font-weight: 800;
  color: var(--color-orange);
  letter-spacing: 1px;
  word-break: break-all;
}
.receipt-date {
  display: block;
  font-size: 11px;
  color: var(--color-gray-500);
  margin-top: 6px;
}

.receipt-status-row {
  text-align: center;
  padding: 12px 24px 4px;
  font-family: var(--font-body);
}
.status-badge {
  display: inline-block;
  padding: 6px 16px;
  font-size: 12px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  border: 2px solid var(--color-black);
}
.status-inquiry,
.status-draft {
  background: #4a90d9;
  color: #fff;
}
.status-review,
.status-pending {
  background: var(--color-yellow);
  color: var(--color-black);
}
.status-confirmed {
  background: var(--color-green);
  color: var(--color-black);
}
.status-in_progress {
  background: var(--color-orange);
  color: #fff;
}
.status-done {
  background: var(--color-black);
  color: #fff;
}
.status-cancelled {
  background: var(--color-red);
  color: #fff;
}

.stage-track {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 6px 2px;
  position: relative;
  margin: 16px 16px 12px;
  padding-top: 4px;
  font-family: var(--font-body);
}
.stage-rail {
  position: absolute;
  top: 16px;
  left: 10%;
  right: 10%;
  height: 2px;
  background: var(--color-gray-300);
  z-index: 0;
}
.stage-rail-fill {
  height: 100%;
  background: var(--color-orange);
  transition: width 500ms ease;
}
.stage-step {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  position: relative;
  z-index: 1;
  min-width: 0;
}
.stage-dot {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 900;
  flex-shrink: 0;
}
.stage-dot.pending {
  background: #fff;
  border: 2px solid var(--color-gray-300);
  color: var(--color-black);
}
.stage-dot.done {
  background: var(--color-orange);
  border: 2px solid var(--color-orange);
  color: #fff;
}
.stage-dot.current {
  background: var(--color-black);
  border: 2px solid var(--color-black);
  color: #fff;
  animation: pulse 2s infinite;
}
@keyframes pulse {
  0%,
  100% {
    box-shadow: 0 0 0 0 rgba(255, 92, 0, 0.4);
  }
  50% {
    box-shadow: 0 0 0 5px rgba(255, 92, 0, 0.15);
  }
}
.stage-name {
  font-size: 8px;
  color: var(--color-gray-500);
  font-weight: 600;
  text-align: center;
  line-height: 1.2;
}
.stage-name.active {
  color: var(--color-black);
  font-weight: 800;
}

.status-msg {
  margin: 0 20px 16px;
  padding: 12px 14px;
  background: var(--color-orange-light);
  border-left: 3px solid var(--color-orange);
  font-size: 13px;
  font-weight: 600;
  line-height: 1.5;
  color: var(--color-black);
  font-family: var(--font-body);
}

.receipt-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
  font-family: var(--font-body);
}
.receipt-table thead {
  display: none;
}
.receipt-table td {
  padding: 7px 24px;
  border-bottom: 1px dashed var(--color-gray-300);
  vertical-align: top;
}
.receipt-table td:first-child {
  color: var(--color-gray-500);
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.3px;
  width: 42%;
}
.receipt-table td:last-child {
  color: var(--color-black);
  font-weight: 600;
  text-align: right;
}
.receipt-table tr:last-child td {
  border-bottom: none;
}

.receipt-total {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 14px 24px;
  font-family: var(--font-body);
  font-size: 14px;
  font-weight: 800;
  color: var(--color-black);
}
.receipt-total.muted {
  color: var(--color-gray-500);
  font-weight: 600;
  font-size: 13px;
}
.total-amount {
  font-family: "Courier New", Courier, monospace;
  font-size: 18px;
  color: var(--color-orange);
}

.receipt-footer {
  text-align: center;
  padding: 12px 24px 20px;
  font-family: var(--font-body);
  font-size: 11px;
  color: var(--color-gray-500);
  line-height: 1.7;
}
.receipt-footer a {
  color: var(--color-orange);
  font-weight: 700;
}
.receipt-thanks {
  margin-top: 6px;
  font-weight: 700;
  color: var(--color-black);
}

.receipt-tear {
  height: 8px;
  background: linear-gradient(135deg, var(--color-cream) 33.33%, transparent 33.33%) 0 0,
    linear-gradient(225deg, var(--color-cream) 33.33%, transparent 33.33%) 0 0;
  background-size: 12px 8px;
  background-color: var(--color-white);
  border-top: 2px dashed var(--color-gray-300);
}

.receipt-actions {
  display: flex;
  gap: 10px;
  justify-content: center;
}
.receipt-actions .btn-primary,
.receipt-actions .btn-ghost {
  flex: 1;
  max-width: 200px;
  text-align: center;
  font-family: var(--font-body);
}

.share-box {
  background: var(--color-white);
  border: 2px solid var(--color-black);
  padding: 14px 16px;
}
.share-label {
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  color: var(--color-gray-500);
  margin-bottom: 8px;
}
.share-input {
  width: 100%;
  font-size: 11px;
  font-family: monospace;
  border: 1px solid var(--color-gray-300);
  padding: 8px 10px;
  background: var(--color-gray-100);
}

.nf-icon {
  width: 52px;
  height: 52px;
  border-radius: 50%;
  background: var(--color-red);
  color: #fff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  margin-bottom: 12px;
  border: 2px solid var(--color-black);
}
.nf-hint {
  font-family: monospace;
  color: var(--color-orange);
  font-weight: 700;
  margin: 8px 0 16px;
  font-size: 13px;
}

@media (max-width: 480px) {
  .track-page {
    padding: 32px 14px 48px;
  }
  .receipt-ref-value {
    font-size: 16px;
  }
  .stage-name {
    font-size: 7px;
  }
  .stage-dot {
    width: 24px;
    height: 24px;
    font-size: 10px;
  }
  .receipt-actions {
    flex-direction: column;
  }
  .receipt-actions .btn-primary,
  .receipt-actions .btn-ghost {
    max-width: 100%;
  }
}
</style>
