<template>
  <div v-if="open" class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-box task-modal">
      <header class="modal-header">
        <h3>{{ t('admin.tasks.taskDetail') }}</h3>
        <button type="button" class="btn-ghost btn-sm" @click="$emit('close')">✕</button>
      </header>

      <div v-if="loading" class="loading">{{ t('common.loading') }}</div>
      <template v-else-if="task">
        <form class="task-form" @submit.prevent="save">
          <div class="form-group">
            <label>{{ t('common.name') }}</label>
            <input v-model="form.title" required />
          </div>
          <div class="form-group">
            <label>{{ t('admin.tasks.description') }}</label>
            <textarea v-model="form.description" rows="2" />
          </div>
          <div class="form-row">
            <div class="form-group">
              <label>{{ t('admin.tasks.assignee') }}</label>
              <select v-model="form.assigned_to">
                <option value="">{{ t('admin.eventDetail.unassigned') }}</option>
                <option value="manager@pyramid.al">{{ t('admin.roles.event_manager') }}</option>
                <option value="staff@pyramid.al">{{ t('admin.roles.inventory_staff') }}</option>
              </select>
            </div>
            <div class="form-group">
              <label>{{ t('admin.tasks.dueDate') }}</label>
              <input v-model="form.due_date" type="date" />
            </div>
          </div>
          <div class="form-actions">
            <button type="submit" class="btn-primary btn-sm" :disabled="saving">{{ t('common.save') }}</button>
            <button type="button" class="btn-ghost btn-sm" @click="confirmDelete">{{ t('common.delete') }}</button>
          </div>
        </form>

        <section class="section">
          <h4>{{ t('admin.tasks.comments') }}</h4>
          <div v-for="c in task.comments || []" :key="c.id" class="comment">
            <div class="comment-head">
              <span class="log-avatar">{{ avatar(c.user_email) }}</span>
              <strong>{{ c.user_email }}</strong>
              <span class="muted">{{ formatTime(c.created_at) }}</span>
            </div>
            <p>{{ c.body }}</p>
          </div>
          <p v-if="!(task.comments || []).length" class="empty">{{ t('admin.tasks.noComments') }}</p>
          <form class="comment-form" @submit.prevent="postComment">
            <textarea v-model="commentBody" rows="2" :placeholder="t('admin.tasks.commentPlaceholder')" required />
            <button type="submit" class="btn-primary btn-sm" :disabled="posting">{{ t('admin.tasks.addComment') }}</button>
          </form>
        </section>

        <section class="section">
          <h4>{{ t('admin.tasks.attachments') }}</h4>
          <div v-for="a in task.attachments || []" :key="a.id" class="attachment">
            <a v-if="isImage(a)" :href="a.url" target="_blank" rel="noopener">
              <img :src="a.url" :alt="a.name" class="thumb" />
            </a>
            <a v-else :href="a.url" target="_blank" rel="noopener">{{ a.name }}</a>
            <span class="muted">{{ a.uploaded_by }} · {{ formatTime(a.created_at) }}</span>
          </div>
          <p v-if="!(task.attachments || []).length" class="empty">{{ t('admin.tasks.noAttachments') }}</p>
          <label class="upload-btn btn-ghost btn-sm">
            {{ uploading ? t('common.uploading') : t('admin.tasks.uploadFile') }}
            <input type="file" hidden accept=".pdf,.png,.jpg,.jpeg,.webp,.gif,.doc,.docx,.xls,.xlsx,.txt" @change="onFile" />
          </label>
        </section>

        <section class="section">
          <h4>{{ t('admin.tasks.activity') }}</h4>
          <div v-for="entry in task.activity || []" :key="entry.id" class="log-entry">
            <span class="log-avatar">{{ avatar(entry.user_email) }}</span>
            <div>
              <div class="log-action">{{ formatActivity(entry) }}</div>
              <div class="log-time">{{ formatTime(entry.created_at) }}</div>
            </div>
          </div>
          <p v-if="!(task.activity || []).length" class="empty">{{ t('admin.tasks.noActivity') }}</p>
        </section>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTaskStore } from '../../stores/tasks.js'
import { localizedAdminStatus } from '../../utils/tracking.js'

const props = defineProps({
  open: { type: Boolean, default: false },
  taskId: { type: Number, default: null },
  eventId: { type: Number, required: true },
})

const emit = defineEmits(['close', 'updated', 'deleted'])

const { t } = useI18n()
const taskStore = useTaskStore()

const task = ref(null)
const loading = ref(false)
const saving = ref(false)
const posting = ref(false)
const uploading = ref(false)
const commentBody = ref('')
const form = ref({ title: '', description: '', assigned_to: '', due_date: '' })

watch(
  () => [props.open, props.taskId],
  async ([open, id]) => {
    if (!open || !id) {
      task.value = null
      return
    }
    loading.value = true
    try {
      task.value = await taskStore.fetchDetail(id)
      form.value = {
        title: task.value.title || '',
        description: task.value.description || '',
        assigned_to: task.value.assigned_to || '',
        due_date: task.value.due_date ? task.value.due_date.slice(0, 10) : '',
      }
    } finally {
      loading.value = false
    }
  },
  { immediate: true }
)

async function save() {
  if (!task.value) return
  saving.value = true
  try {
    await taskStore.update(task.value.id, {
      title: form.value.title,
      description: form.value.description,
      assigned_to: form.value.assigned_to,
      due_date: form.value.due_date ? new Date(form.value.due_date).toISOString() : null,
    })
    task.value = await taskStore.fetchDetail(task.value.id)
    emit('updated')
  } finally {
    saving.value = false
  }
}

async function postComment() {
  if (!task.value || !commentBody.value.trim()) return
  posting.value = true
  try {
    await taskStore.addComment(task.value.id, commentBody.value.trim())
    task.value = await taskStore.fetchDetail(task.value.id)
    commentBody.value = ''
    emit('updated')
  } finally {
    posting.value = false
  }
}

async function onFile(e) {
  const file = e.target.files?.[0]
  e.target.value = ''
  if (!file || !task.value) return
  uploading.value = true
  try {
    await taskStore.uploadAttachment(task.value.id, file)
    task.value = await taskStore.fetchDetail(task.value.id)
    emit('updated')
  } finally {
    uploading.value = false
  }
}

async function confirmDelete() {
  if (!task.value || !confirm(t('admin.tasks.deleteConfirm'))) return
  await taskStore.remove(task.value.id, props.eventId)
  emit('deleted')
  emit('close')
}

function avatar(email) {
  return String(email || '?')[0].toUpperCase()
}

function formatTime(ts) {
  return ts ? new Date(ts).toLocaleString() : ''
}

function isImage(a) {
  const mime = (a.mime_type || '').toLowerCase()
  if (mime.startsWith('image/')) return true
  return /\.(png|jpe?g|webp|gif)$/i.test(a.url || a.name || '')
}

function formatActivity(entry) {
  let details = {}
  try {
    details = typeof entry.details === 'string' ? JSON.parse(entry.details || '{}') : entry.details || {}
  } catch {
    details = {}
  }
  const user = entry.user_email || '—'
  switch (entry.action) {
    case 'created':
      return t('admin.tasks.activityCreated', { user, source: details.source || 'manual' })
    case 'status_changed':
      return t('admin.tasks.activityStatus', {
        user,
        from: localizedAdminStatus(t, details.from || '—'),
        to: localizedAdminStatus(t, details.to || '—'),
      })
    case 'updated':
      return t('admin.tasks.activityUpdated', { user })
    case 'comment_added':
      return t('admin.tasks.activityComment', { user })
    case 'attachment_added':
      return t('admin.tasks.activityAttachment', { user, filename: details.filename || 'file' })
    default:
      return `${user}: ${entry.action}`
  }
}
</script>

<style scoped>
.task-modal { max-width: 560px; width: 100%; max-height: 90vh; overflow-y: auto; }
.modal-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; }
.modal-header h3 { margin: 0; font-size: 16px; }
.form-row { display: flex; gap: 12px; }
.form-row .form-group { flex: 1; }
.form-actions { display: flex; gap: 8px; margin-bottom: 16px; }
.section { border-top: 1px solid var(--color-border); padding-top: 14px; margin-top: 14px; }
.section h4 { font-size: 13px; margin: 0 0 10px; }
.comment, .attachment { margin-bottom: 10px; font-size: 12px; }
.comment-head { display: flex; gap: 8px; align-items: center; margin-bottom: 4px; }
.comment p { margin: 0; white-space: pre-wrap; }
.comment-form { display: flex; flex-direction: column; gap: 8px; margin-top: 10px; }
.comment-form textarea { width: 100%; box-sizing: border-box; }
.attachment { display: flex; flex-direction: column; gap: 4px; }
.thumb { max-width: 120px; max-height: 80px; object-fit: cover; border: 1px solid var(--color-border); }
.upload-btn { display: inline-block; margin-top: 8px; cursor: pointer; }
.log-entry { display: flex; gap: 10px; padding: 6px 0; border-bottom: 1px solid var(--color-border); font-size: 12px; }
.log-avatar {
  width: 26px; height: 26px; background: var(--color-bg); color: #fff;
  display: flex; align-items: center; justify-content: center;
  font-size: 11px; font-weight: 700; flex-shrink: 0; border: 1px solid var(--color-border);
}
.log-action { font-weight: 600; }
.log-time { color: var(--color-muted); font-size: 11px; }
.muted { color: var(--color-muted); font-size: 11px; }
.empty { font-size: 12px; color: var(--color-muted); }
.loading { padding: 20px; text-align: center; color: var(--color-muted); }
</style>
