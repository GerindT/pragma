<template>
  <TransitionGroup name="toast" tag="div" class="toast-container">
    <div v-for="toast in toasts" :key="toast.id" :class="['toast', 'toast-' + toast.type]">
      <span class="toast-icon">{{ toast.type === "error" ? "⚠" : toast.type === "info" ? "ℹ" : "✓" }}</span>
      <span class="toast-msg">{{ toast.message }}</span>
      <button class="toast-close" @click="dismiss(toast.id)">×</button>
    </div>
  </TransitionGroup>
</template>

<script setup>
import { ref } from "vue";

const toasts = ref([]);
let nextId = 0;

function show(message, type = "info") {
  const id = ++nextId;
  toasts.value.push({ id, message, type });
  setTimeout(() => dismiss(id), 5000);
}

function dismiss(id) {
  toasts.value = toasts.value.filter((t) => t.id !== id);
}

defineExpose({ show });
</script>

<style scoped>
.toast-container {
  position: fixed;
  top: 16px;
  right: 16px;
  z-index: 9999;
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-width: 380px;
}
.toast {
  display: flex;
  align-items: center;
  gap: 10px;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  padding: 12px 16px;
  font-size: 13px;
  font-weight: 600;
  animation: slideIn 0.3s ease;
}
.toast-info {
  border-left: 4px solid var(--color-brand);
}
.toast-error {
  border-left: 4px solid #ff3b3b;
}
.toast-success {
  border-left: 4px solid #06d6a0;
}
.toast-icon {
  font-size: 16px;
}
.toast-msg {
  flex: 1;
}
.toast-close {
  background: none;
  border: none;
  font-size: 18px;
  cursor: pointer;
  color: var(--color-muted);
  padding: 0 4px;
}
.toast-close:hover {
  color: var(--color-text);
}

.toast-enter-active {
  animation: slideIn 0.3s ease;
}
.toast-leave-active {
  animation: slideIn 0.3s ease reverse;
}
@keyframes slideIn {
  from {
    transform: translateX(100%);
    opacity: 0;
  }
  to {
    transform: translateX(0);
    opacity: 1;
  }
}
</style>
