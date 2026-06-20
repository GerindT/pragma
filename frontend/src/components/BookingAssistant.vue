<template>
  <div class="booking-assistant">
    <button
      v-if="!open"
      class="assistant-fab"
      type="button"
      @click="open = true"
      :title="t('bookingAssistant.fabTitle')"
    >
      ✦
    </button>

    <Transition name="drawer">
      <div v-if="open" class="assistant-drawer">
        <div class="assistant-header">
          <div>
            <strong>{{ t('bookingAssistant.title') }}</strong>
            <span class="assistant-badge">{{ stageLabel }}</span>
          </div>
          <button type="button" class="assistant-close" @click="open = false">×</button>
        </div>

        <p class="assistant-disclaimer">{{ t('bookingAssistant.disclaimer') }}</p>

        <div ref="msgList" class="assistant-messages">
          <div v-for="(m, i) in messages" :key="i" :class="['assistant-msg', m.role]">
            {{ m.content }}
          </div>
          <div v-if="loading" class="assistant-msg assistant">{{ t('bookingAssistant.thinking') }}</div>
        </div>

        <div v-if="pendingActions.length" class="assistant-actions">
          <button
            v-for="(action, i) in pendingActions"
            :key="i"
            type="button"
            class="assistant-action-btn"
            @click="applyAction(action)"
          >
            {{ actionLabel(action) }}
          </button>
        </div>

        <div v-if="quickQuestions.length" class="assistant-chips">
          <button
            v-for="q in quickQuestions"
            :key="q"
            type="button"
            class="assistant-chip"
            :disabled="loading || rateLimitSeconds > 0"
            @click="send(q)"
          >
            {{ q }}
          </button>
        </div>

        <div class="assistant-input">
          <input
            v-model="input"
            :placeholder="t('bookingAssistant.placeholder')"
            :disabled="loading || rateLimitSeconds > 0"
            @keyup.enter="send()"
          />
          <button
            type="button"
            class="brut-btn-orange btn-sm"
            :disabled="loading || rateLimitSeconds > 0 || !input.trim()"
            @click="send()"
          >
            {{ t('bookingAssistant.send') }}
          </button>
        </div>
        <p v-if="rateLimitSeconds > 0" class="rate-limit-msg">
          {{ t('bookingAssistant.rateLimited', { seconds: rateLimitSeconds }) }}
        </p>
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import axios from 'axios'

const { t, locale } = useI18n()

const props = defineProps({
  bookingContext: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['apply-action'])

const open = ref(false)
const input = ref('')
const loading = ref(false)
const messages = ref([])
const pendingActions = ref([])
const msgList = ref(null)
const rateLimitSeconds = ref(0)
let rateLimitTimer = null

const stageLabel = computed(() => {
  const stage = props.bookingContext?.stage || ''
  const map = {
    floor: t('spaces.stepSpace'),
    plan: t('spaces.stepSpace'),
    bookSpace: t('spaces.stepSchedule'),
    book: t('spaces.stepApplication'),
    done: t('application.successTitle'),
  }
  return map[stage] || t('bookingAssistant.welcomeDefault')
})

const quickQuestions = computed(() => {
  const stage = props.bookingContext?.stage
  if (stage === 'floor' || stage === 'plan') {
    return [t('bookingAssistant.quickFindSpace')]
  }
  if (stage === 'bookSpace') {
    return [
      t('bookingAssistant.quickPickDates'),
      t('bookingAssistant.quickFindSlots'),
      t('bookingAssistant.quickLayout'),
    ]
  }
  if (stage === 'book') {
    return [t('bookingAssistant.quickFillForm')]
  }
  return [t('bookingAssistant.quickFindSpace')]
})

function welcomeForStage(stage) {
  const map = {
    floor: t('bookingAssistant.welcomeFloor'),
    plan: t('bookingAssistant.welcomePlan'),
    bookSpace: t('bookingAssistant.welcomeBookSpace'),
    book: t('bookingAssistant.welcomeBook'),
  }
  return map[stage] || t('bookingAssistant.welcomeDefault')
}

watch(
  () => props.bookingContext?.stage,
  (stage, prev) => {
    if (stage && stage !== prev && stage !== 'done') {
      messages.value = [{ role: 'assistant', content: welcomeForStage(stage) }]
      pendingActions.value = []
    }
  },
  { immediate: true },
)

function actionLabel(action) {
  switch (action.type) {
    case 'set_dates':
      return t('bookingAssistant.applyDates')
    case 'set_slots':
      return t('bookingAssistant.applySlots')
    case 'fill_form':
      return t('bookingAssistant.applyForm')
    case 'suggest_space':
      return t('bookingAssistant.applySpace')
    case 'suggest_layout':
      return t('bookingAssistant.applyLayout')
    default:
      return t('bookingAssistant.apply')
  }
}

function applyAction(action) {
  emit('apply-action', action)
  pendingActions.value = pendingActions.value.filter((a) => a !== action)
}

function startRateLimit(seconds) {
  rateLimitSeconds.value = seconds
  if (rateLimitTimer) clearInterval(rateLimitTimer)
  rateLimitTimer = setInterval(() => {
    rateLimitSeconds.value -= 1
    if (rateLimitSeconds.value <= 0) {
      rateLimitSeconds.value = 0
      clearInterval(rateLimitTimer)
      rateLimitTimer = null
    }
  }, 1000)
}

async function send(question) {
  const text = question || input.value.trim()
  if (!text || loading.value || rateLimitSeconds.value > 0) return

  messages.value.push({ role: 'user', content: text })
  input.value = ''
  loading.value = true
  pendingActions.value = []
  await nextTick()
  scrollDown()

  const history = messages.value
    .filter((m) => m.role === 'user' || m.role === 'assistant')
    .slice(0, -1)
    .slice(-10)
    .map((m) => ({ role: m.role, content: m.content }))

  try {
    const { data } = await axios.post('/api/ai/customer/chat', {
      message: text,
      history,
      context: {
        ...props.bookingContext,
        locale: locale.value,
      },
    })
    const payload = data.data || data
    messages.value.push({ role: 'assistant', content: payload.reply || t('bookingAssistant.unavailable') })
    pendingActions.value = Array.isArray(payload.actions) ? payload.actions : []
  } catch (e) {
    const retry = e.response?.data?.retry_after_seconds
    const serverMsg = e.response?.data?.error
    if (e.response?.status === 429 && retry) {
      startRateLimit(retry)
      messages.value.push({ role: 'assistant', content: t('bookingAssistant.rateLimited', { seconds: retry }) })
    } else if (e.response?.status === 503 && serverMsg) {
      messages.value.push({ role: 'assistant', content: serverMsg })
    } else if (serverMsg) {
      messages.value.push({ role: 'assistant', content: serverMsg })
    } else {
      messages.value.push({ role: 'assistant', content: t('bookingAssistant.unavailable') })
    }
  } finally {
    loading.value = false
    await nextTick()
    scrollDown()
  }
}

function scrollDown() {
  if (msgList.value) msgList.value.scrollTop = msgList.value.scrollHeight
}

onUnmounted(() => {
  if (rateLimitTimer) clearInterval(rateLimitTimer)
})
</script>

<style scoped>
.booking-assistant {
  position: relative;
  z-index: 900;
}
.assistant-fab {
  position: fixed;
  bottom: 24px;
  right: 24px;
  z-index: 901;
  width: 52px;
  height: 52px;
  border-radius: 50%;
  background: var(--color-orange, #ff6b35);
  color: #fff;
  border: 2px solid var(--color-black, #000);
  font-size: 20px;
  font-weight: 900;
  cursor: pointer;
  box-shadow: 4px 4px 0 var(--color-black, #000);
}
.assistant-fab:hover {
  box-shadow: 2px 2px 0 var(--color-black, #000);
  transform: translate(2px, 2px);
}
.assistant-drawer {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  width: min(400px, 100vw);
  z-index: 900;
  background: var(--color-surface, #fff);
  border-left: 2px solid var(--color-black, #000);
  box-shadow: -4px 0 0 var(--color-orange, #ff6b35);
  display: flex;
  flex-direction: column;
}
.assistant-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px;
  border-bottom: 1px solid #eee;
}
.assistant-badge {
  display: block;
  font-size: 11px;
  color: var(--color-gray-500, #888);
  margin-top: 2px;
}
.assistant-close {
  background: none;
  border: none;
  font-size: 24px;
  cursor: pointer;
  line-height: 1;
}
.assistant-disclaimer {
  margin: 0;
  padding: 8px 16px;
  font-size: 11px;
  background: #fff8e1;
  border-bottom: 1px solid #ffe082;
  color: #795548;
}
.assistant-messages {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.assistant-msg {
  padding: 10px 12px;
  border-radius: 8px;
  font-size: 13px;
  line-height: 1.5;
  max-width: 92%;
  white-space: pre-wrap;
}
.assistant-msg.user {
  align-self: flex-end;
  background: var(--color-orange, #ff6b35);
  color: #fff;
}
.assistant-msg.assistant {
  align-self: flex-start;
  background: #f5f5f5;
  border: 1px solid #e0e0e0;
}
.assistant-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding: 8px 16px;
  border-top: 1px solid #eee;
}
.assistant-action-btn {
  padding: 6px 12px;
  font-size: 12px;
  font-weight: 700;
  background: #fff;
  border: 2px solid var(--color-orange, #ff6b35);
  color: var(--color-orange, #ff6b35);
  cursor: pointer;
}
.assistant-action-btn:hover {
  background: var(--color-orange, #ff6b35);
  color: #fff;
}
.assistant-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding: 8px 16px;
}
.assistant-chip {
  padding: 5px 10px;
  font-size: 11px;
  background: #fff;
  border: 1px solid #ccc;
  border-radius: 16px;
  cursor: pointer;
}
.assistant-chip:hover:not(:disabled) {
  border-color: var(--color-orange, #ff6b35);
}
.assistant-chip:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.assistant-input {
  display: flex;
  gap: 8px;
  padding: 12px 16px;
  border-top: 1px solid #eee;
}
.assistant-input input {
  flex: 1;
  padding: 8px 10px;
  border: 2px solid #000;
  font-size: 13px;
}
.rate-limit-msg {
  margin: 0;
  padding: 0 16px 12px;
  font-size: 12px;
  color: #c62828;
}
.drawer-enter-active,
.drawer-leave-active {
  transition: transform 0.2s ease;
}
.drawer-enter-from,
.drawer-leave-to {
  transform: translateX(100%);
}
</style>
