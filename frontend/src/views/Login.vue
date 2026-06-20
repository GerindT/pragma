<template>
  <div class="login-root">
    <div class="login-card">
      <div class="login-brand">▲</div>
      <h1>{{ LOGO_MAIN }}</h1>
      <p class="login-sub">{{ t('auth.brandSub') }}</p>
      <form @submit.prevent="handleLogin">
        <div class="form-group"><label>{{ t('common.email') }}</label><input v-model="email" type="email" class="brut-input" required /></div>
        <div class="form-group"><label>{{ t('common.password') }}</label><input v-model="password" type="password" class="brut-input" required /></div>
        <div v-if="auth.error" class="login-error">{{ auth.error }}</div>
        <button type="submit" class="brut-btn-orange" style="width: 100%" :disabled="auth.isLoading">
          {{ auth.isLoading ? t('auth.signingIn') : t('auth.signIn') }}
        </button>
      </form>
      <p class="login-foot">{{ t('auth.noAccount') }} <router-link to="/register">{{ t('auth.register') }}</router-link></p>
    </div>
  </div>
</template>

<script setup>
import { ref } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useAuthStore } from "../stores/auth";
import { LOGO_MAIN } from "../constants/branding";

const { t } = useI18n();
const router = useRouter();
const auth = useAuthStore();
const email = ref("");
const password = ref("");

async function handleLogin() {
  try {
    await auth.login(email.value, password.value);
    if (auth.isStaff) router.push("/admin");
    else router.push("/customer");
  } catch {}
}
</script>

<style scoped>
.login-root {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-cream);
}
.login-card {
  background: var(--color-white);
  border: 2px solid var(--color-black);
  box-shadow: 8px 8px 0 var(--color-black);
  padding: 48px;
  width: 400px;
  text-align: center;
}
.login-brand {
  font-size: 48px;
  color: var(--color-orange);
  margin-bottom: 8px;
}
.login-card h1 {
  font-size: 32px;
  font-weight: 900;
  letter-spacing: 4px;
  margin-bottom: 4px;
}
.login-sub {
  font-size: var(--text-sm);
  color: var(--color-gray-500);
  margin-bottom: 32px;
  letter-spacing: 1px;
}
.login-error {
  background: #ff174411;
  border: 2px solid var(--color-red);
  color: var(--color-red);
  padding: 10px;
  font-size: var(--text-sm);
  font-weight: 600;
  margin-bottom: 12px;
}
.login-foot {
  margin-top: 16px;
  font-size: var(--text-sm);
}
.login-foot a {
  color: var(--color-orange);
  font-weight: 700;
}
</style>
