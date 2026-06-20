<template>
  <article
    class="kanban-card task-card"
    :class="{ overdue: overdue }"
    draggable="true"
    @dragstart="$emit('dragstart', $event)"
    @click="$emit('open', task)"
  >
    <div class="card-top">
      <strong>{{ task.title }}</strong>
      <span v-if="overdue" class="overdue-badge">{{ t('admin.tasks.overdue') }}</span>
    </div>
    <p v-if="task.description" class="task-desc">{{ task.description }}</p>
    <div class="card-meta">
      <span v-if="task.assigned_to" class="badge badge-low">{{ roleLabel(task.assigned_to) }}</span>
      <span v-if="task.due_date">{{ task.due_date.slice(0, 10) }}</span>
    </div>
    <div v-if="task.comment_count || task.attachment_count" class="task-counts">
      <span v-if="task.comment_count">💬 {{ task.comment_count }}</span>
      <span v-if="task.attachment_count">📎 {{ task.attachment_count }}</span>
    </div>
  </article>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps({
  task: { type: Object, required: true },
})

defineEmits(['dragstart', 'open'])

const { t } = useI18n()

const overdue = computed(() =>
  props.task.status !== 'done' && props.task.due_date && new Date(props.task.due_date) < new Date()
)

function roleLabel(email) {
  if (email === 'staff@pyramid.al' || email === 'inventory_staff') return t('admin.roles.inventory_staff')
  if (email === 'manager@pyramid.al' || email === 'event_manager') return t('admin.roles.event_manager')
  return email || '—'
}
</script>

<style scoped>
.kanban-card {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 3px 3px 0 var(--color-brand);
  padding: 12px;
  cursor: grab;
  transition: box-shadow 0.1s;
}
.kanban-card:active { cursor: grabbing; }
.kanban-card:hover { box-shadow: 1px 1px 0 #000; }
.card-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
  gap: 8px;
}
.card-top strong { font-size: 13px; }
.task-card { margin-bottom: 0; }
.task-desc {
  font-size: 11px;
  color: var(--color-muted);
  margin: 4px 0 6px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.card-meta {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
  font-size: 11px;
  color: #666;
}
.task-counts {
  display: flex;
  gap: 10px;
  margin-top: 8px;
  font-size: 11px;
  color: var(--color-muted);
}
.overdue-badge {
  font-size: 10px;
  font-weight: 700;
  color: #b00020;
  text-transform: uppercase;
}
.task-card.overdue { border-color: #b00020; }
</style>
