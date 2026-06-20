<template>
  <div class="lang-switch" role="group" :aria-label="t('common.language')">
    <button
      type="button"
      class="lang-btn"
      :class="{ active: localeStore.locale === 'sq' }"
      @click="localeStore.setLocale('sq')"
    >SQ</button>
    <span class="lang-sep">|</span>
    <button
      type="button"
      class="lang-btn"
      :class="{ active: localeStore.locale === 'en' }"
      @click="localeStore.setLocale('en')"
    >EN</button>
  </div>
</template>

<script setup>
import { useI18n } from 'vue-i18n'
import { useLocaleStore } from '../stores/locale'

const { t } = useI18n()
const localeStore = useLocaleStore()
</script>

<style scoped>
.lang-switch {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 700;
}
.lang-btn {
  background: none;
  border: none;
  padding: 4px 6px;
  cursor: pointer;
  font-family: inherit;
  font-weight: 700;
  color: inherit;
  opacity: 0.5;
}
.lang-btn.active {
  opacity: 1;
  color: var(--color-orange, #ff6b35);
}
.lang-btn:hover {
  opacity: 1;
}
.lang-sep {
  opacity: 0.35;
  font-weight: 400;
}
</style>
