<template>
  <PublicLayout v-if="!isAdminRoute">
    <router-view />
  </PublicLayout>
  <div v-else-if="auth.isLoggedIn" id="app-layout">
    <aside class="sidebar">
      <div class="sidebar-brand">
        <div class="brand-icon">▲</div>
        <div>
          <div class="brand-title">{{ LOGO_MAIN }}</div>
          <div class="brand-sub">{{ LOGO_SUB }}</div>
        </div>
      </div>

      <!-- Progress indicator for in-progress events -->
      <div v-if="inProgressCount > 0" class="progress-bar">
        <div class="progress-fill"></div>
        <span>{{ t('admin.eventsInProgress', inProgressCount) }}</span>
      </div>

      <nav class="sidebar-nav">
        <router-link to="/admin" class="nav-item"> <span class="nav-icon">◇</span> {{ t('nav.dashboard') }} </router-link>
        <router-link to="/admin/events" class="nav-item"> <span class="nav-icon">◆</span> {{ t('nav.eventRequests') }} </router-link>
        <router-link to="/admin/spaces" class="nav-item"> <span class="nav-icon">◈</span> {{ t('nav.spaces') }} </router-link>
        <router-link to="/admin/floors" class="nav-item"> <span class="nav-icon">▦</span> {{ t('admin.floors.title') }} </router-link>
        <router-link v-if="auth.canManageInventory" to="/admin/inventory" class="nav-item"> <span class="nav-icon">⬡</span> {{ t('nav.inventory') }} </router-link>
      </nav>

      <div class="sidebar-lang">
        <LanguageSwitcher />
      </div>

      <div class="sidebar-user">
        <div class="user-avatar">{{ auth.user?.name?.charAt(0) }}</div>
        <div class="user-info">
          <div class="user-name">{{ auth.user?.name }}</div>
          <div class="user-role">{{ formatRole(auth.user?.role) }}</div>
        </div>
        <button class="logout-btn" @click="handleLogout" :title="t('nav.logout')">↪</button>
      </div>
    </aside>

    <main class="content">
      <router-view />
    </main>

    <!-- Toast notifications -->
    <ToastNotification ref="toastRef" />

    <!-- AI Chat drawer -->
    <ChatDrawer :page-context="chatContext" :quick-questions="chatQuestions" />

    <!-- Mobile bottom tab nav (admin only) -->
    <nav class="mobile-tabs" v-if="auth.isLoggedIn && isAdminRoute">
      <router-link to="/admin" class="mobile-tab" :class="{ active: route.path === '/admin' }">
        <span class="mobile-tab-icon">🏠</span> {{ t('nav.dashboard') }}
        <span class="mobile-tab-dot"></span>
      </router-link>
      <router-link to="/admin/events" class="mobile-tab" :class="{ active: route.path.startsWith('/admin/events') }">
        <span class="mobile-tab-icon">📋</span> {{ t('nav.events') }}
        <span class="mobile-tab-dot"></span>
      </router-link>
      <router-link to="/admin/spaces" class="mobile-tab" :class="{ active: route.path.startsWith('/admin/spaces') }">
        <span class="mobile-tab-icon">🏛️</span> {{ t('nav.spaces') }}
        <span class="mobile-tab-dot"></span>
      </router-link>
      <router-link to="/admin/inventory" class="mobile-tab" :class="{ active: route.path === '/admin/inventory' }">
        <span class="mobile-tab-icon">📦</span> {{ t('nav.inventory') }}
        <span class="mobile-tab-dot"></span>
      </router-link>
    </nav>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from "vue";
import { useRouter, useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { useAuthStore } from "./stores/auth";
import { useEventStore } from "./stores/events";
import { LOGO_MAIN, LOGO_SUB } from "./constants/branding";
import ToastNotification from "./components/ToastNotification.vue";
import ChatDrawer from "./components/ChatDrawer.vue";
import LanguageSwitcher from "./components/LanguageSwitcher.vue";
import PublicLayout from "./layouts/PublicLayout.vue";

const { t } = useI18n();

const auth = useAuthStore();
const router = useRouter();
const route = useRoute();
const eventStore = useEventStore();
const toastRef = ref(null);

const inProgressCount = computed(() => eventStore.items.filter((e) => e.status === "in_progress" || e.status === "confirmed").length);

const isAdminRoute = computed(() => route.path.startsWith("/admin"));

const chatContext = computed(() => {
  const name = route.name;
  if (name === "Dashboard") return t("admin.chatContext.dashboard");
  if (name === "EventRequests") return t("admin.chatContext.eventRequests", { count: eventStore.items.length });
  if (name === "Spaces") return t("admin.chatContext.spaces");
  if (name === "Inventory") return t("admin.chatContext.inventory");
  if (name === "FloorPlan") return t("admin.chatContext.floorPlan");
  return t("admin.chatContext.default");
});

const chatQuestions = computed(() => {
  const name = route.name;
  if (name === "EventRequests") return [t("chat.helpNavigate"), t("chat.whatCanYouDo")];
  if (name === "Inventory") return [t("chat.helpNavigate"), t("chat.whatCanYouDo")];
  if (name === "Spaces") return [t("chat.helpNavigate"), t("chat.whatCanYouDo")];
  return [t("chat.helpNavigate"), t("chat.whatCanYouDo")];
});

function formatRole(role) {
  return t(`admin.roles.${role}`, role);
}

function handleLogout() {
  auth.logout();
  router.push("/login");
}

function loadAdminEvents() {
  if (auth.isLoggedIn && route.path.startsWith("/admin")) {
    eventStore.fetchAll();
  }
}

onMounted(loadAdminEvents);

watch(
  () => [auth.isLoggedIn, route.path],
  () => loadAdminEvents(),
);
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}
body {
  font-family: "Inter", system-ui, sans-serif;
  background: #f5f0e8;
  color: #0d0d0d;
}
#app-layout {
  display: flex;
  min-height: 100vh;
}

.mobile-tabs {
  display: none;
}

/* ── SIDEBAR ── */
.sidebar {
  width: 240px;
  background: #0d0d0d;
  color: #fff;
  display: flex;
  flex-direction: column;
  padding: 0;
  border-right: 2px solid #000;
}
.sidebar-brand {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 24px 20px;
  border-bottom: 2px solid #333;
}
.brand-icon {
  font-size: 28px;
  color: #ff6b35;
}
.brand-title {
  font-size: 16px;
  font-weight: 800;
  letter-spacing: 2px;
}
.brand-sub {
  font-size: 11px;
  color: #999;
  letter-spacing: 1px;
}

.progress-bar {
  margin: 12px 16px;
  padding: 8px 12px;
  background: #ff6b3522;
  border: 2px solid #ff6b35;
  font-size: 11px;
  color: #ff6b35;
  font-weight: 700;
  position: relative;
  overflow: hidden;
}
.progress-fill {
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 30%;
  background: #ff6b3544;
  animation: progressPulse 2s infinite;
}
@keyframes progressPulse {
  0%,
  100% {
    width: 20%;
  }
  50% {
    width: 40%;
  }
}

.sidebar-nav {
  flex: 1;
  padding: 16px 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.nav-item {
  color: #ccc;
  text-decoration: none;
  padding: 10px 16px;
  font-size: 14px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 10px;
  border-left: 3px solid transparent;
  transition: all 0.15s;
}
.nav-item:hover {
  background: #1a1a1a;
  color: #fff;
}
.nav-item.router-link-active {
  background: #1a1a1a;
  color: #ff6b35;
  border-left-color: #ff6b35;
}
.nav-icon {
  font-size: 14px;
  width: 18px;
  text-align: center;
}

.sidebar-lang {
  padding: 12px 20px;
  border-top: 2px solid #333;
}

.sidebar-user {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 16px 20px;
  border-top: 2px solid #333;
}
.user-avatar {
  width: 36px;
  height: 36px;
  background: #ff6b35;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  font-size: 16px;
  border: 2px solid #fff;
}
.user-info {
  flex: 1;
  min-width: 0;
}
.user-name {
  font-size: 13px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.user-role {
  font-size: 11px;
  color: #ff6b35;
}
.logout-btn {
  background: none;
  border: 2px solid #444;
  color: #999;
  width: 32px;
  height: 32px;
  cursor: pointer;
  font-size: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
}
.logout-btn:hover {
  border-color: #ff6b35;
  color: #ff6b35;
}

/* ── MAIN ── */
.content {
  flex: 1;
  padding: 40px;
  overflow-y: auto;
}

/* ── SHARED ── */
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 28px;
}
.page-header h2 {
  font-size: 28px;
  font-weight: 800;
  color: #0d0d0d;
}

.btn-primary {
  background: #0d0d0d;
  color: #fff;
  border: 2px solid #0d0d0d;
  padding: 10px 24px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  box-shadow: 4px 4px 0px #000;
  transition: all 0.1s;
  font-family: "Inter", sans-serif;
}
.btn-primary:hover {
  box-shadow: 2px 2px 0px #000;
  transform: translate(2px, 2px);
}
.btn-ghost {
  background: #fff;
  color: #0d0d0d;
  border: 2px solid #0d0d0d;
  padding: 10px 24px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  box-shadow: 4px 4px 0px #000;
  transition: all 0.1s;
  font-family: "Inter", sans-serif;
}
.btn-ghost:hover {
  box-shadow: 2px 2px 0px #000;
  transform: translate(2px, 2px);
}
.btn-sm {
  padding: 6px 14px;
  font-size: 12px;
  box-shadow: 2px 2px 0px #000;
}
.btn-sm:hover {
  box-shadow: 1px 1px 0px #000;
  transform: translate(1px, 1px);
}

.card {
  background: #fff;
  border: 2px solid #000;
  box-shadow: 4px 4px 0px #000;
  padding: 24px;
}

input,
select,
textarea {
  width: 100%;
  background: #fff;
  border: 2px solid #000;
  padding: 12px 16px;
  font-size: 14px;
  font-family: "Inter", sans-serif;
  border-radius: 0;
  outline: none;
  transition: border-left 0.1s;
}
input:focus,
select:focus,
textarea:focus {
  border-left: 4px solid #ff6b35;
}

.badge {
  display: inline-block;
  padding: 4px 12px;
  font-size: 11px;
  font-weight: 700;
  border: 2px solid #000;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.badge-confirmed,
.badge-inquiry,
.badge-review,
.badge-done,
.badge-in_progress {
  background: #ff6b35;
  color: #fff;
}
.badge-pending,
.badge-draft {
  background: #ffd23f;
  color: #000;
}
.badge-cancelled {
  background: #ff3b3b;
  color: #fff;
}
.badge-available {
  background: #06d6a0;
  color: #000;
}
.badge-todo {
  background: #ffd23f;
  color: #000;
}
.badge-in_progress {
  background: #ff6b35;
  color: #fff;
}
.badge-done {
  background: #06d6a0;
  color: #000;
}
.badge-high {
  background: #ff3b3b;
  color: #fff;
}
.badge-medium {
  background: #ffd23f;
  color: #000;
}
.badge-low {
  background: #e0e0e0;
  color: #000;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  background: #fff;
  border: 2px solid #000;
}
.card .data-table {
  border: none;
  box-shadow: none;
  margin-top: 4px;
}
.card .data-table td:first-child,
.card .data-table th:first-child {
  padding-left: 0;
}
.card .data-table td:last-child,
.card .data-table th:last-child {
  padding-right: 0;
}
.data-table thead {
  background: #0d0d0d;
  color: #fff;
}
.data-table th {
  padding: 14px 16px;
  text-align: left;
  font-size: 12px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 1px;
}
.data-table td {
  padding: 14px 16px;
  border-bottom: 2px solid #000;
}
.data-table tbody tr:nth-child(even) {
  background: #f5f0e8;
}
.data-table tbody tr:hover {
  background: #ff6b3522;
}
.empty-cell {
  text-align: center;
  color: #999;
  padding: 40px !important;
  font-weight: 600;
}

.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}
.modal-box {
  background: #fff;
  border: 2px solid #000;
  box-shadow: 8px 8px 0px #000;
  padding: 32px;
  max-width: 520px;
  width: 90%;
  max-height: 80vh;
  overflow-y: auto;
}
.modal-box h3 {
  font-size: 20px;
  font-weight: 800;
  margin-bottom: 20px;
}
.form-group {
  margin-bottom: 16px;
}
.form-group label {
  display: block;
  font-size: 12px;
  font-weight: 700;
  text-transform: uppercase;
  margin-bottom: 6px;
  letter-spacing: 0.5px;
}
.form-actions {
  display: flex;
  gap: 12px;
  margin-top: 24px;
}
</style>
