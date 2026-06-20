<template>
  <div class="card section-gap task-board-wrap">
    <div class="panel-header-row">
      <h3>{{ t('admin.eventDetail.tasks') }}</h3>
      <div class="header-actions">
        <button
          v-if="!tasks.length"
          class="btn-primary btn-sm"
          :disabled="generating"
          @click="generateTasks"
        >
          {{ t('admin.eventDetail.generateChecklist') }}
        </button>
        <button class="btn-primary btn-sm" @click="openCreate">{{ t('admin.tasks.addTask') }}</button>
      </div>
    </div>

    <div class="progress-bar-wrap">
      <div class="progress-fill" :style="{ width: taskPercent + '%' }" />
      <span class="progress-text">{{ t('admin.eventDetail.tasksDone', { done: taskDone, total: taskTotal, percent: taskPercent }) }}</span>
    </div>

    <div v-if="!tasks.length && !loading" class="empty-state">
      <p>{{ t('admin.tasks.emptyBoard') }}</p>
    </div>

    <div v-else class="kanban-board">
      <div
        v-for="col in columns"
        :key="col.id"
        class="kanban-col"
        @dragover.prevent
        @drop="onDrop($event, col.id)"
      >
        <div class="kanban-col-header">
          <strong>{{ col.label }}</strong>
          <span class="kanban-count">{{ tasksInCol(col.id).length }}</span>
        </div>
        <div v-if="!tasksInCol(col.id).length" class="kanban-empty">
          <p>{{ t('admin.tasks.columnEmpty') }}</p>
        </div>
        <TaskCard
          v-for="tk in tasksInCol(col.id)"
          :key="tk.id"
          :task="tk"
          @dragstart="onDragStart($event, tk)"
          @open="openTask(tk)"
        />
      </div>
    </div>

    <div v-if="showCreate" class="modal-overlay" @click.self="showCreate = false">
      <div class="modal-box">
        <h3>{{ t('admin.tasks.newTask') }}</h3>
        <form @submit.prevent="handleCreate">
          <div class="form-group">
            <label>{{ t('common.name') }}</label>
            <input v-model="createForm.title" required />
          </div>
          <div class="form-group">
            <label>{{ t('admin.tasks.description') }}</label>
            <textarea v-model="createForm.description" rows="2" />
          </div>
          <div class="form-group">
            <label>{{ t('admin.tasks.assignee') }}</label>
            <select v-model="createForm.assigned_to">
              <option value="">{{ t('admin.eventDetail.unassigned') }}</option>
              <option value="manager@pyramid.al">{{ t('admin.roles.event_manager') }}</option>
              <option value="staff@pyramid.al">{{ t('admin.roles.inventory_staff') }}</option>
            </select>
          </div>
          <div class="form-group">
            <label>{{ t('admin.tasks.dueDate') }}</label>
            <input v-model="createForm.due_date" type="date" />
          </div>
          <div style="display: flex; gap: 8px; justify-content: flex-end">
            <button type="button" class="btn-ghost" @click="showCreate = false">{{ t('common.cancel') }}</button>
            <button type="submit" class="btn-primary" :disabled="creating">{{ t('common.create') }}</button>
          </div>
        </form>
      </div>
    </div>

    <TaskDetailModal
      :open="!!selectedTaskId"
      :task-id="selectedTaskId"
      :event-id="eventId"
      @close="selectedTaskId = null"
      @updated="refresh"
      @deleted="refresh"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTaskStore } from '../../stores/tasks.js'
import { localizedAdminStatus } from '../../utils/tracking.js'
import TaskCard from './TaskCard.vue'
import TaskDetailModal from './TaskDetailModal.vue'

const props = defineProps({
  eventId: { type: Number, required: true },
})

const { t } = useI18n()
const taskStore = useTaskStore()

const loading = ref(false)
const generating = ref(false)
const creating = ref(false)
const showCreate = ref(false)
const selectedTaskId = ref(null)
const draggedTask = ref(null)
const createForm = ref({ title: '', description: '', assigned_to: '', due_date: '' })

const columns = computed(() => [
  { id: 'pending', label: localizedAdminStatus(t, 'pending') },
  { id: 'in_progress', label: localizedAdminStatus(t, 'in_progress') },
  { id: 'done', label: localizedAdminStatus(t, 'done') },
])

const tasks = computed(() => taskStore.forEvent(props.eventId))
const taskTotal = computed(() => tasks.value.length)
const taskDone = computed(() => tasks.value.filter((tk) => tk.status === 'done').length)
const taskPercent = computed(() => (taskTotal.value ? Math.round((taskDone.value / taskTotal.value) * 100) : 0))

function normalizeStatus(status) {
  if (status === 'todo') return 'pending'
  return status
}

function tasksInCol(colId) {
  return tasks.value.filter((tk) => normalizeStatus(tk.status) === colId)
}

function onDragStart(e, task) {
  draggedTask.value = task
  e.dataTransfer.effectAllowed = 'move'
}

async function onDrop(e, colId) {
  e.preventDefault()
  const task = draggedTask.value
  draggedTask.value = null
  if (!task || normalizeStatus(task.status) === colId) return
  await taskStore.updateStatus(task.id, colId)
}

function openTask(task) {
  selectedTaskId.value = task.id
}

function openCreate() {
  createForm.value = { title: '', description: '', assigned_to: '', due_date: '' }
  showCreate.value = true
}

async function handleCreate() {
  creating.value = true
  try {
    await taskStore.createForEvent(props.eventId, {
      title: createForm.value.title,
      description: createForm.value.description,
      assigned_to: createForm.value.assigned_to,
      due_date: createForm.value.due_date ? new Date(createForm.value.due_date).toISOString() : null,
    })
    showCreate.value = false
  } catch (e) {
    alert(e.response?.data?.error || e.message)
  } finally {
    creating.value = false
  }
}

async function generateTasks() {
  generating.value = true
  try {
    await taskStore.generateForEvent(props.eventId)
  } catch (e) {
    alert(e.response?.data?.error || e.message)
  } finally {
    generating.value = false
  }
}

async function refresh() {
  await taskStore.fetchByEvent(props.eventId)
}

onMounted(() => {
  loading.value = true
  taskStore.fetchByEvent(props.eventId).finally(() => {
    loading.value = false
  })
})
</script>

<style scoped>
.task-board-wrap.card {
  padding: 16px;
  border: 1px solid var(--color-header);
  background: var(--color-surface);
}
.panel-header-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
.panel-header-row h3 { margin: 0; font-size: 15px; font-weight: 800; }
.header-actions { display: flex; gap: 8px; flex-wrap: wrap; }
.progress-bar-wrap {
  position: relative;
  height: 22px;
  background: var(--color-bg);
  border: 1px solid var(--color-border);
  margin-bottom: 16px;
  overflow: hidden;
}
.progress-fill {
  position: absolute;
  left: 0; top: 0; bottom: 0;
  background: var(--color-brand);
  transition: width 0.2s;
}
.progress-text {
  position: relative;
  z-index: 1;
  font-size: 11px;
  font-weight: 700;
  line-height: 22px;
  padding-left: 8px;
}
.kanban-board {
  display: flex;
  gap: 16px;
  overflow-x: auto;
  padding-bottom: 8px;
}
.kanban-col {
  flex: 1;
  min-width: 220px;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.kanban-col-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--color-header);
}
.kanban-count {
  background: var(--color-bg);
  color: #fff;
  font-size: 11px;
  font-weight: 700;
  padding: 2px 8px;
}
.kanban-empty {
  text-align: center;
  padding: 16px 8px;
  color: var(--color-muted);
  font-size: 12px;
}
.empty-state {
  text-align: center;
  padding: 24px;
  color: var(--color-muted);
  font-size: 13px;
}
</style>
