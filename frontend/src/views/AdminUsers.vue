<template>
  <section>
    <Breadcrumb />
    <header class="page-header">
      <h2>{{ t('admin.users.title') }}</h2>
      <button class="btn-primary" @click="showAddUser = true">{{ t('admin.users.addUser') }}</button>
    </header>

    <!-- Tabs -->
    <div class="view-toggle" style="margin-bottom: 24px">
      <button :class="['toggle-btn', { active: tab === 'users' }]" @click="tab = 'users'">{{ t('admin.users.usersTab') }}</button>
      <button :class="['toggle-btn', { active: tab === 'audit' }]" @click="tab = 'audit'">{{ t('admin.users.auditTab') }}</button>
    </div>

    <!-- Users Tab -->
    <div v-if="tab === 'users'">
      <div class="filter-bar">
        <select v-model="roleFilter" style="width: 160px">
          <option value="">All Roles</option>
          <option value="admin">Admin</option>
          <option value="event_manager">Event Manager</option>
          <option value="inventory_staff">Inventory Staff</option>
        </select>
        <input v-model="searchQuery" :placeholder="t('admin.users.search')" style="width: 250px" />
      </div>

      <table class="data-table">
        <thead>
          <tr>
            <th>User</th>
            <th>Email</th>
            <th>Role</th>
            <th>Status</th>
            <th>Last Login</th>
            <th>Login Count</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in filteredUsers" :key="u.id">
            <td>
              <span :class="['avatar', 'avatar-' + u.role]">{{ u.avatar_initials || u.name?.charAt(0) }}</span>
              {{ u.name }}
            </td>
            <td>{{ u.email }}</td>
            <td>
              <span :class="['badge', roleBadge(u.role)]">{{ formatRole(u.role) }}</span>
            </td>
            <td>
              <span :class="['badge', u.is_active ? 'badge-available' : 'badge-cancelled']">{{ u.is_active ? localizedAdminStatus(t, 'active') : t('admin.users.inactive') }}</span>
            </td>
            <td>{{ u.last_login_at?.slice(0, 16) || t('admin.users.lastLoginNever') }}</td>
            <td>{{ u.login_count || 0 }}</td>
            <td>
              <button class="btn-ghost btn-sm" @click="editUser(u)">Edit</button>
              <button class="btn-ghost btn-sm" @click="resetPw(u)">Reset PW</button>
              <button class="btn-ghost btn-sm" @click="toggleActive(u)">{{ u.is_active ? "Deactivate" : "Activate" }}</button>
              <button class="btn-ghost btn-sm" @click="killSessions(u)">Kill Sessions</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Audit Tab -->
    <div v-if="tab === 'audit'">
      <div class="filter-bar">
        <select v-model="auditAction" style="width: 150px">
          <option value="">All Actions</option>
          <option value="auth">Auth</option>
          <option value="events">Events</option>
          <option value="spaces">Spaces</option>
          <option value="assets">Assets</option>
        </select>
        <input v-model="auditUser" placeholder="User email..." style="width: 200px" />
        <button class="btn-ghost btn-sm" @click="exportAudit">Export Audit Log</button>
      </div>
      <div v-if="auditLog.length === 0" class="card" style="text-align: center; padding: 32px; margin-top: 16px">{{ t('admin.users.noAudit') }}</div>
      <div v-for="log in auditLog" :key="log.id" class="audit-entry">
        <span :class="['badge', auditBadge(log.action)]">{{ log.action }}</span>
        <div style="flex: 1">
          <strong>{{ log.user_email }}</strong> ({{ log.user_role }}) — {{ log.entity_type }} #{{ log.entity_id }}
          <div style="font-size: 11px; color: #999">{{ log.ip_address }} · {{ timeAgo(log.created_at) }}</div>
        </div>
      </div>
    </div>

    <!-- Active Sessions -->
    <div class="card" style="margin-top: 24px">
      <h3>Active Sessions ({{ sessions.length }})</h3>
      <table class="data-table">
        <thead>
          <tr>
            <th>User</th>
            <th>Role</th>
            <th>IP</th>
            <th>Last Seen</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in sessions" :key="s.id" :class="{ 'current-session': s.is_current }">
            <td>{{ s.user_name }} <span v-if="s.is_current" class="badge badge-available">current</span></td>
            <td>{{ s.user_role }}</td>
            <td>{{ s.ip_address }}</td>
            <td>{{ s.last_seen_at?.slice(0, 16) }}</td>
            <td><button class="btn-ghost btn-sm" @click="killSession(s.id)">Kill</button></td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Add User Modal -->
    <div v-if="showAddUser" class="modal-overlay" @click.self="showAddUser = false">
      <div class="modal-box">
        <h3>{{ t('admin.users.addUserModal') }}</h3>
        <form @submit.prevent="createUser">
          <div class="form-group"><label>Name</label><input v-model="newUser.name" required /></div>
          <div class="form-group"><label>Email</label><input v-model="newUser.email" required /></div>
          <div class="form-group"><label>Password</label><input v-model="newUser.password" type="password" required /></div>
          <div class="form-group">
            <label>Role</label
            ><select v-model="newUser.role">
              <option value="admin">Admin</option>
              <option value="event_manager">Event Manager</option>
              <option value="inventory_staff">Inventory Staff</option>
            </select>
          </div>
          <div class="form-actions"><button type="submit" class="btn-primary">{{ t('common.create') }}</button><button type="button" class="btn-ghost" @click="showAddUser = false">{{ t('common.cancel') }}</button></div>
        </form>
      </div>
    </div>

    <!-- Edit User Modal -->
    <div v-if="editingUser" class="modal-overlay" @click.self="editingUser = null">
      <div class="modal-box">
        <h3>{{ t('admin.users.editUserModal') }}</h3>
        <form @submit.prevent="saveEdit">
          <div class="form-group"><label>Name</label><input v-model="editingUser.name" /></div>
          <div class="form-group"><label>Email</label><input v-model="editingUser.email" /></div>
          <div class="form-group">
            <label>Role</label
            ><select v-model="editingUser.role">
              <option value="admin">Admin</option>
              <option value="event_manager">Event Manager</option>
              <option value="inventory_staff">Inventory Staff</option>
            </select>
          </div>
          <div class="form-actions"><button type="submit" class="btn-primary">Save</button><button type="button" class="btn-ghost" @click="editingUser = null">Cancel</button></div>
        </form>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import axios from "axios";
import { localizedAdminStatus } from "../utils/tracking";
import Breadcrumb from "../components/Breadcrumb.vue";

const { t } = useI18n();

const tab = ref("users");
const users = ref([]);
const auditLog = ref([]);
const sessions = ref([]);
const roleFilter = ref("");
const searchQuery = ref("");
const auditAction = ref("");
const auditUser = ref("");
const showAddUser = ref(false);
const editingUser = ref(null);
const newUser = reactive({ name: "", email: "", password: "", role: "event_manager" });

const filteredUsers = computed(() => {
  return users.value.filter((u) => {
    if (roleFilter.value && u.role !== roleFilter.value) return false;
    if (searchQuery.value && !u.name?.toLowerCase().includes(searchQuery.value.toLowerCase()) && !u.email?.toLowerCase().includes(searchQuery.value.toLowerCase())) return false;
    return true;
  });
});

function formatRole(r) {
  return t(`admin.roles.${r}`, r);
}
function roleBadge(r) {
  return r === "admin" ? "badge-high" : r === "event_manager" ? "badge-medium" : "badge-low";
}
function auditBadge(a) {
  if (a.includes("login") || a.includes("logout")) return "badge-low";
  if (a.includes("event")) return "badge-available";
  if (a.includes("asset") || a.includes("space")) return "badge-medium";
  return "badge-medium";
}
function timeAgo(t) {
  if (!t) return "";
  const d = (Date.now() - new Date(t)) / 1000;
  if (d < 60) return "just now";
  if (d < 3600) return Math.floor(d / 60) + "m ago";
  if (d < 86400) return Math.floor(d / 3600) + "h ago";
  return Math.floor(d / 86400) + "d ago";
}

async function fetchUsers() {
  const { data } = await axios.get("/api/admin/users");
  users.value = data;
}
async function fetchAudit() {
  const p = [];
  if (auditAction.value) p.push("action=" + auditAction.value);
  if (auditUser.value) p.push("user_email=" + auditUser.value);
  const { data } = await axios.get("/api/admin/audit-logs?" + p.join("&"));
  auditLog.value = data;
}
async function fetchSessions() {
  const { data } = await axios.get("/api/admin/sessions");
  sessions.value = data;
}

async function createUser() {
  await axios.post("/api/admin/users", { ...newUser });
  showAddUser.value = false;
  Object.assign(newUser, { name: "", email: "", password: "", role: "event_manager" });
  fetchUsers();
}
function editUser(u) {
  editingUser.value = { ...u };
}
async function saveEdit() {
  await axios.put("/api/admin/users/" + editingUser.value.id, { name: editingUser.value.name, email: editingUser.value.email, role: editingUser.value.role });
  editingUser.value = null;
  fetchUsers();
}
async function resetPw(u) {
  const pw = prompt("New password:");
  if (!pw) return;
  await axios.put("/api/admin/users/" + u.id + "/reset-password", { password: pw });
  alert("Password reset");
}
async function toggleActive(u) {
  if (u.is_active) await axios.put("/api/admin/users/" + u.id + "/deactivate");
  else await axios.put("/api/admin/users/" + u.id + "/activate");
  fetchUsers();
}
async function killSessions(u) {
  if (!confirm("Kill all sessions for " + u.name + "?")) return;
  await axios.delete("/api/admin/sessions/user/" + u.id);
  fetchSessions();
}
async function killSession(id) {
  await axios.delete("/api/admin/sessions/" + id);
  fetchSessions();
}
async function exportAudit() {
  const resp = await axios.get("/api/admin/audit-logs?limit=1000", { responseType: "blob" });
  const u = URL.createObjectURL(new Blob([resp.data]));
  const a = document.createElement("a");
  a.href = u;
  a.download = "audit-log.json";
  a.click();
}

onMounted(() => {
  fetchUsers();
  fetchAudit();
  fetchSessions();
});
</script>

<style scoped>
.filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}
.avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  font-weight: 700;
  font-size: 12px;
  margin-right: 8px;
  border: 2px solid #000;
  color: #fff;
  vertical-align: middle;
}
.avatar-admin {
  background: var(--color-brand);
}
.avatar-event_manager {
  background: #1f6feb;
}
.avatar-inventory_staff {
  background: #06d6a0;
  color: #000;
}
.audit-entry {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border-bottom: 2px solid #000;
  background: #fff;
  font-size: 13px;
}
.audit-entry:last-child {
  border-bottom: none;
}
.current-session {
  background: var(--color-brand-dim);
}
</style>
