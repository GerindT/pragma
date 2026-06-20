<template>
  <div>
    <button v-if="!open" class="chat-fab" @click="open = true" :title="t('chat.fabTitle')">?</button>

    <Transition name="drawer">
      <div v-if="open" class="chat-drawer">
        <div class="chat-header">
          <div>
            <strong>{{ t('chat.title') }}</strong>
            <span class="chat-context-badge">{{ pageContext }}</span>
          </div>
          <button class="chat-close" @click="open = false">×</button>
        </div>

        <div class="chat-messages" ref="msgList">
          <div v-for="(m, i) in messages" :key="i" :class="['chat-msg', m.role]">
            {{ m.content }}
          </div>
          <div v-if="loading" class="chat-msg assistant" style="opacity: 0.5">{{ t('chat.thinking') }}</div>
        </div>

        <div class="chat-chips" v-if="quickQuestions.length">
          <button v-for="q in quickQuestions" :key="q" class="chat-chip" @click="send(q)">{{ q }}</button>
        </div>

        <div class="chat-input">
          <input v-model="input" @keyup.enter="send()" :placeholder="t('chat.placeholder')" />
          <button class="btn-primary btn-sm" @click="send()" :disabled="loading || !input.trim()">{{ t('chat.send') }}</button>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { ref, nextTick } from "vue";
import { useI18n } from "vue-i18n";
import axios from "axios";

const { t } = useI18n();

const props = defineProps({
  pageContext: { type: String, default: "Dashboard" },
  quickQuestions: { type: Array, default: () => [] },
});

const open = ref(false);
const input = ref("");
const loading = ref(false);
const messages = ref([]);
const msgList = ref(null);

async function send(question) {
  const text = question || input.value.trim();
  if (!text) return;
  messages.value.push({ role: "user", content: text });
  input.value = "";
  loading.value = true;
  await nextTick();
  scrollDown();

  try {
    const { data } = await axios.post("/api/ai/chat", {
      message: text,
      context: props.pageContext,
    });
    messages.value.push({ role: "assistant", content: (data.data || data).reply || t("chat.unavailable") });
  } catch (e) {
    const retry = e.response?.data?.retry_after_seconds;
    const serverMsg = e.response?.data?.error;
    if (e.response?.status === 429 && retry) {
      messages.value.push({ role: "assistant", content: t("chat.rateLimited", { seconds: retry }) });
    } else if (serverMsg) {
      messages.value.push({ role: "assistant", content: serverMsg });
    } else {
      messages.value.push({ role: "assistant", content: t("chat.unavailable") });
    }
  } finally {
    loading.value = false;
    await nextTick();
    scrollDown();
  }
}

function scrollDown() {
  if (msgList.value) msgList.value.scrollTop = msgList.value.scrollHeight;
}
</script>

<style scoped>
.chat-fab {
  position: fixed;
  bottom: 24px;
  right: 24px;
  z-index: 1000;
  width: 52px;
  height: 52px;
  border-radius: 50%;
  background: var(--color-brand);
  color: #fff;
  border: 1px solid var(--color-header);
  font-size: 22px;
  font-weight: 900;
  cursor: pointer;
  box-shadow: 4px 4px 0 var(--color-brand);
}
.chat-fab:hover {
  box-shadow: 2px 2px 0 var(--color-brand);
  transform: translate(2px, 2px);
}

.chat-drawer {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  width: 400px;
  z-index: 999;
  background: var(--color-surface);
  border-left: 1px solid var(--color-header);
  box-shadow: -4px 0 0 var(--color-brand);
  display: flex;
  flex-direction: column;
}
.chat-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  background: var(--color-bg);
  color: #fff;
}
.chat-header strong {
  font-size: 16px;
}
.chat-context-badge {
  display: inline-block;
  margin-left: 8px;
  background: var(--color-brand);
  color: #fff;
  padding: 2px 10px;
  font-size: 11px;
  font-weight: 700;
}
.chat-close {
  background: none;
  border: 2px solid #444;
  color: var(--color-muted);
  width: 28px;
  height: 28px;
  font-size: 16px;
  cursor: pointer;
}
.chat-close:hover {
  border-color: var(--color-brand);
  color: var(--color-brand);
}

.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.chat-msg {
  max-width: 85%;
  padding: 10px 14px;
  font-size: 13px;
  line-height: 1.5;
  border: 1px solid var(--color-header);
  box-shadow: 2px 2px 0 var(--color-brand);
}
.chat-msg.user {
  align-self: flex-end;
  background: var(--color-bg);
  color: #fff;
}
.chat-msg.assistant {
  align-self: flex-start;
  background: var(--color-surface);
}

.chat-chips {
  padding: 8px 16px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  border-top: 1px solid var(--color-header);
}
.chat-chip {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  padding: 4px 12px;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
  font-family: "Inter", sans-serif;
}
.chat-chip:hover {
  background: var(--color-brand-dim);
}

.chat-input {
  display: flex;
  gap: 8px;
  padding: 12px 16px;
  border-top: 1px solid var(--color-header);
}
.chat-input input {
  flex: 1;
}

.drawer-enter-active {
  animation: slideDrawer 0.3s ease;
}
.drawer-leave-active {
  animation: slideDrawer 0.3s ease reverse;
}
@keyframes slideDrawer {
  from {
    transform: translateX(100%);
  }
  to {
    transform: translateX(0);
  }
}
</style>
