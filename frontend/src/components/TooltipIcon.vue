<template>
  <span class="tooltip-wrap">
    <span class="tooltip-icon" @mouseenter="show=true" @mouseleave="show=false">?</span>
    <Transition name="tip">
      <span v-if="show" class="tooltip-box">{{ text }}</span>
    </Transition>
  </span>
</template>

<script setup>
import { ref } from 'vue'
defineProps({ text: String })
const show = ref(false)
</script>

<style scoped>
.tooltip-wrap { position: relative; display: inline-flex; margin-left: 4px; }
.tooltip-icon {
  display: inline-flex; align-items: center; justify-content: center;
  width: 16px; height: 16px; border-radius: 50%;
  background: var(--color-bg); color: #fff; font-size: 10px; font-weight: 700;
  cursor: help; border: 1px solid var(--color-border); flex-shrink: 0;
}
.tooltip-box {
  position: absolute; bottom: 100%; left: 50%; transform: translateX(-50%);
  background: var(--color-bg); color: #fff; border: 2px solid var(--color-brand);
  padding: 6px 12px; font-size: 12px; white-space: nowrap; z-index: 50;
  margin-bottom: 6px; font-weight: 500; box-shadow: 2px 2px 0 var(--color-brand);
}
.tooltip-box::after {
  content: ''; position: absolute; top: 100%; left: 50%; transform: translateX(-50%);
  border: 6px solid transparent; border-top-color: var(--color-brand);
}
.tip-enter-active { animation: tipIn 0.15s ease; }
.tip-leave-active { animation: tipIn 0.15s ease reverse; }
@keyframes tipIn { from { opacity: 0; transform: translateX(-50%) translateY(4px); } }
</style>
