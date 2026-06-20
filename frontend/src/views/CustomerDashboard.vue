<template>
  <div class="cust-dash">
    <div class="cust-header anim-fade-up">
      <span class="cust-avatar">{{ auth.user?.name?.charAt(0) }}</span>
      <div>
        <h2>{{ t('customer.dashboardWelcome', { name: auth.user?.name }) }}</h2>
        <p class="cust-role">{{ t('customer.customerRole', { email: auth.user?.email }) }}</p>
      </div>
      <router-link to="/spaces" class="brut-btn-orange brut-btn-sm">{{ t('customer.submitNew') }}</router-link>
    </div>

    <div class="cust-grid">
      <div class="brut-card">
        <h3>{{ t('customer.myRequests') }}</h3>
        <div v-if="loading" class="cust-empty">{{ t('common.loading') }}</div>
        <div v-else-if="requests.length === 0" class="cust-empty">
          <p>{{ t('customer.noRequests') }} <router-link to="/spaces">{{ t('customer.bookFirst') }}</router-link></p>
        </div>
        <div v-for="r in requests" :key="r.id" class="req-item">
          <div>
            <strong>{{ r.name }}</strong>
            <span :class="['brut-badge', stageBadge(r.status)]" style="margin-left: 8px">{{ localizedStage(t, r.status) }}</span>
          </div>
          <div class="req-meta">{{ t('customer.requestMeta', { date: r.start_date?.slice(0, 10), count: r.attendee_count }) }}</div>
          <router-link :to="'/track/' + r.ref_number" class="req-link">{{ t('customer.viewArrow') }}</router-link>
        </div>
      </div>

      <div class="brut-card">
        <h3>{{ t('customer.accountSettings') }}</h3>
        <div class="form-group"><label>{{ t('common.name') }}</label><input v-model="profile.name" class="brut-input" /></div>
        <div class="form-group"><label>{{ t('common.email') }}</label><input :value="auth.user?.email" class="brut-input" disabled /></div>
        <div class="form-group"><label>{{ t('common.phone') }}</label><input v-model="profile.phone" class="brut-input" /></div>
        <div class="form-group"><label>{{ t('customer.company') }}</label><input v-model="profile.company" class="brut-input" /></div>
        <button class="brut-btn-primary" style="width: 100%" @click="saveProfile" :disabled="saving">
          {{ saving ? t('customer.saving') : t('customer.saveChanges') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { useAuthStore } from "../stores/auth";
import { localizedStage } from "../utils/tracking";
import axios from "axios";

const { t } = useI18n();
const auth = useAuthStore();
const requests = ref([]);
const loading = ref(true);
const saving = ref(false);
const profile = reactive({ name: "", phone: "", company: "" });

function stageBadge(s) {
  if (s === "confirmed" || s === "done") return "brut-badge-green";
  if (s === "pending" || s === "review") return "brut-badge-yellow";
  return "";
}

async function saveProfile() {
  saving.value = true;
  try {
    await axios.put("/api/auth/me", { name: profile.name, phone: profile.phone, company: profile.company });
    auth.fetchMe();
  } catch {
  } finally {
    saving.value = false;
  }
}

onMounted(async () => {
  if (auth.user) Object.assign(profile, { name: auth.user.name, phone: auth.user.phone || "", company: auth.user.company || "" });
  try {
    const { data } = await axios.get("/api/customer/requests");
    requests.value = data.data || data || [];
  } catch {
  } finally {
    loading.value = false;
  }
});
</script>

<style scoped>
.cust-dash {
  max-width: 900px;
  margin: 0 auto;
  padding: 40px 24px;
}
.cust-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 32px;
  flex-wrap: wrap;
}
.cust-avatar {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  background: var(--color-orange);
  color: var(--color-white);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  font-weight: 900;
  border: 2px solid var(--color-black);
}
.cust-header h2 {
  font-size: var(--text-xl);
  font-weight: 800;
}
.cust-role {
  font-size: var(--text-sm);
  color: var(--color-gray-500);
}
.cust-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
  align-items: start;
}
.cust-empty {
  text-align: center;
  padding: 32px;
  color: var(--color-gray-500);
  font-weight: 600;
}
.cust-empty a {
  color: var(--color-orange);
  font-weight: 700;
}
.req-item {
  padding: 12px 0;
  border-bottom: 1px solid var(--color-gray-300);
}
.req-item:last-child {
  border-bottom: none;
}
.req-meta {
  font-size: var(--text-xs);
  color: var(--color-gray-500);
  margin-top: 2px;
}
.req-link {
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--color-orange);
}
@media (max-width: 768px) {
  .cust-grid {
    grid-template-columns: 1fr;
  }
}
</style>
