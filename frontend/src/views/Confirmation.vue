<template>
  <div class="confirmation-page">
    <div v-if="loading" class="loading-state">
      <div class="skeleton-checkmark"></div>
      <div class="skeleton-line w-50"></div>
      <div class="skeleton-line w-70"></div>
      <div class="skeleton-line w-40"></div>
    </div>

    <div v-else-if="error" class="error-state">
      <div class="error-icon">⚠️</div>
      <h2 class="error-title">{{ t('tracking.confirmation.notFound') }}</h2>
      <p class="error-desc">{{ error }}</p>
      <div class="error-actions">
        <router-link to="/book" class="btn-primary">{{ t('nav.bookEvent') }}</router-link>
        <router-link to="/track" class="btn-ghost">{{ t('nav.trackRequest') }}</router-link>
      </div>
    </div>

    <div v-else class="confirmation-card">
      <div class="checkmark-circle">
        <span class="checkmark">✓</span>
      </div>

      <h1 class="confirmation-heading">{{ t('tracking.confirmation.successTitle') }}</h1>
      <p class="confirmation-subhead">{{ t('tracking.confirmation.successMsg') }}</p>

      <div class="ref-box">
        <span class="ref-label">{{ t('tracking.receipt.reference') }}</span>
        <span class="ref-value">{{ request.ref_number }}</span>
      </div>

      <div class="summary-grid">
        <div class="summary-item">
          <span class="summary-label">{{ t('tracking.receipt.event') }}</span>
          <span class="summary-value">{{ request.name || t('common.untitledEvent') }}</span>
        </div>
        <div class="summary-item">
          <span class="summary-label">{{ t('common.date') }}</span>
          <span class="summary-value">{{ formatDate(request.start_date) }}</span>
        </div>
        <div class="summary-item">
          <span class="summary-label">{{ t('tracking.receipt.space') }}</span>
          <span class="summary-value">{{ request.space_name || t('common.toBeAssigned') }}</span>
        </div>
        <div class="summary-item">
          <span class="summary-label">{{ t('tracking.receipt.attendees') }}</span>
          <span class="summary-value">{{ request.attendee_count || "—" }}</span>
        </div>
        <div class="summary-item summary-full" v-if="request.description">
          <span class="summary-label">{{ t('common.description') }}</span>
          <span class="summary-value">{{ request.description }}</span>
        </div>
      </div>

      <div class="status-row">
        <span class="status-label-text">{{ t('common.status') }}:</span>
        <span :class="['badge', stageBadgeClass(request.status)]">{{ localizedStage(t, request.status) }}</span>
      </div>

      <div class="cta-links">
        <router-link :to="'/track/' + request.ref_number" class="link-card">
          <span class="link-arrow">→</span>
          <span>{{ t('tracking.confirmation.trackRequest') }}</span>
        </router-link>
        <router-link to="/book" class="link-card link-card-alt">
          <span class="link-arrow">→</span>
          <span>{{ t('tracking.confirmation.bookAnother') }}</span>
        </router-link>
      </div>

      <div class="contact-note">
        <span class="contact-icon">📧</span>
        {{ t('tracking.questionsEmail') }}
        <a :href="'mailto:' + CONTACT_EMAIL">{{ CONTACT_EMAIL }}</a>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import axios from "axios";
import { CONTACT_EMAIL } from "../constants/branding";
import { localizedStage } from "../utils/tracking";

const { t, locale } = useI18n();
const route = useRoute();

const request = ref({});
const loading = ref(true);
const error = ref("");

function stageBadgeClass(status) {
  const s = (status || "").toLowerCase();
  const map = {
    draft: "badge-inquiry",
    inquiry: "badge-inquiry",
    pending: "badge-review",
    review: "badge-review",
    confirmed: "badge-confirmed",
    in_progress: "badge-in_progress",
    done: "badge-done",
    cancelled: "badge-cancelled",
  };
  return map[s] || "";
}

function formatDate(dateStr) {
  if (!dateStr) return "—";
  const d = new Date(dateStr);
  return d.toLocaleDateString(locale.value, {
    weekday: "long",
    year: "numeric",
    month: "long",
    day: "numeric",
  });
}

async function fetchRequest() {
  const ref = route.params.ref;
  if (!ref) {
    error.value = t("tracking.confirmation.noRef");
    loading.value = false;
    return;
  }

  loading.value = true;
  try {
    const { data } = await axios.get(`/api/customer/requests/${ref}`);
    request.value = data.data || data;
  } catch (e) {
    if (e.response?.status === 404) {
      error.value = `${t("tracking.confirmation.notFoundMsg", { ref })} ${t("tracking.confirmation.notFoundHint")}`;
    } else {
      error.value = e.response?.data?.error || t("tracking.confirmation.loadFailed");
    }
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  fetchRequest();
});
</script>

<style scoped>
.confirmation-page {
  font-family: "Inter", sans-serif;
  background: var(--color-surface);
  min-height: calc(100vh - 64px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 48px 16px;
}

.loading-state {
  text-align: center;
  max-width: 500px;
  width: 100%;
}
.skeleton-checkmark {
  width: 80px;
  height: 80px;
  border-radius: 50%;
  background: #eee;
  margin: 0 auto 24px;
}
.skeleton-line {
  height: 16px;
  background: #eee;
  margin: 0 auto 10px;
  border-radius: 0;
}
.w-50 {
  width: 50%;
}
.w-70 {
  width: 70%;
}
.w-40 {
  width: 40%;
}

.error-state {
  text-align: center;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 8px 8px 0 var(--color-brand);
  padding: 48px 40px;
  max-width: 480px;
  width: 100%;
}
.error-icon {
  font-size: 48px;
  margin-bottom: 16px;
  display: block;
}
.error-title {
  font-size: 24px;
  font-weight: 800;
  color: var(--color-text);
  margin-bottom: 8px;
}
.error-desc {
  font-size: 14px;
  color: #666;
  margin-bottom: 24px;
  line-height: 1.6;
}
.error-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  flex-wrap: wrap;
}

.confirmation-card {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 8px 8px 0 var(--color-brand);
  padding: 48px 40px;
  max-width: 560px;
  width: 100%;
  text-align: center;
  animation: cardIn 0.5s ease;
}
@keyframes cardIn {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.checkmark-circle {
  width: 80px;
  height: 80px;
  border-radius: 50%;
  background: #06d6a0;
  border: 2px solid var(--color-header);
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 24px;
  animation: popIn 0.4s ease 0.1s both;
}
@keyframes popIn {
  from {
    transform: scale(0);
  }
  70% {
    transform: scale(1.1);
  }
  to {
    transform: scale(1);
  }
}
.checkmark {
  font-size: 40px;
  color: var(--color-text);
  font-weight: 900;
  line-height: 1;
}

.confirmation-heading {
  font-size: 32px;
  font-weight: 800;
  color: var(--color-text);
  margin-bottom: 8px;
}
.confirmation-subhead {
  font-size: 15px;
  color: #666;
  margin-bottom: 32px;
}

.ref-box {
  display: inline-block;
  background: var(--color-brand);
  border: 2px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  padding: 16px 32px;
  margin-bottom: 32px;
  animation: popIn 0.4s ease 0.2s both;
}
.ref-label {
  display: block;
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 1px;
  color: rgba(255, 255, 255, 0.8);
  margin-bottom: 4px;
}
.ref-value {
  display: block;
  font-family: "Courier New", Courier, monospace;
  font-size: 22px;
  font-weight: 800;
  color: #fff;
  letter-spacing: 1px;
}

.summary-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  text-align: left;
  margin-bottom: 24px;
  padding: 20px;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
}
.summary-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.summary-full {
  grid-column: 1 / -1;
}
.summary-label {
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  color: var(--color-muted);
  letter-spacing: 0.5px;
}
.summary-value {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text);
}

.status-row {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-bottom: 28px;
}
.status-label-text {
  font-size: 13px;
  font-weight: 700;
  color: #555;
}

.cta-links {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 24px;
}
.link-card {
  display: flex;
  align-items: center;
  gap: 10px;
  background: var(--color-bg);
  color: #fff;
  border: 2px solid var(--color-bg);
  box-shadow: 4px 4px 0 var(--color-brand);
  padding: 16px 24px;
  font-size: 15px;
  font-weight: 700;
  text-decoration: none;
  transition: all 0.15s;
  font-family: "Inter", sans-serif;
}
.link-card:hover {
  box-shadow: 2px 2px 0 var(--color-brand);
  transform: translate(2px, 2px);
}
.link-card-alt {
  background: var(--color-surface);
  color: var(--color-text);
  border: 1px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
}
.link-card-alt:hover {
  box-shadow: 2px 2px 0 var(--color-brand);
  transform: translate(2px, 2px);
}
.link-arrow {
  font-size: 18px;
  flex-shrink: 0;
}

.contact-note {
  display: flex;
  align-items: center;
  justify-content: center;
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
.contact-note a:hover {
  text-decoration: underline;
}

.badge-inquiry {
  background: #4a90d9;
  color: #fff;
}
.badge-review {
  background: #ffd23f;
  color: var(--color-text);
}

.btn-primary {
  display: inline-block;
  background: var(--color-bg);
  color: #fff;
  border: 2px solid var(--color-bg);
  padding: 12px 28px;
  font-size: 14px;
  font-weight: 700;
  text-decoration: none;
  box-shadow: 4px 4px 0 var(--color-brand);
  transition: all 0.15s;
  cursor: pointer;
  font-family: "Inter", sans-serif;
}
.btn-primary:hover {
  box-shadow: 2px 2px 0 var(--color-brand);
  transform: translate(2px, 2px);
}
.btn-ghost {
  display: inline-block;
  background: var(--color-surface);
  color: var(--color-text);
  border: 1px solid var(--color-header);
  padding: 12px 28px;
  font-size: 14px;
  font-weight: 700;
  text-decoration: none;
  box-shadow: 4px 4px 0 var(--color-brand);
  transition: all 0.15s;
  cursor: pointer;
  font-family: "Inter", sans-serif;
}
.btn-ghost:hover {
  box-shadow: 2px 2px 0 var(--color-brand);
  transform: translate(2px, 2px);
}

@media (max-width: 600px) {
  .confirmation-card {
    padding: 32px 24px;
  }
  .confirmation-heading {
    font-size: 26px;
  }
  .summary-grid {
    grid-template-columns: 1fr;
  }
  .ref-value {
    font-size: 18px;
  }
}
</style>
