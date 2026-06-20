<template>
  <div class="auth-page">
    <div class="auth-card anim-fade-up">
      <div class="auth-brand">
        <span class="logo-main">{{ LOGO_MAIN }}</span>
        <span class="logo-x">×</span>
        <span class="logo-sub">{{ LOGO_SUB }}</span>
      </div>

      <h2 class="auth-heading">{{ t('customer.welcomeBack') }}</h2>
      <p class="auth-sub">{{ t('customer.signInTrack') }}</p>

      <form @submit.prevent="handleLogin">
        <div class="form-group">
          <label>{{ t('common.email') }}</label>
          <input class="brut-input" v-model="email" type="email" placeholder="you@example.com" required />
        </div>
        <div class="form-group">
          <label>{{ t('common.password') }}</label>
          <input class="brut-input" v-model="password" type="password" placeholder="••••••••" required />
        </div>
        <div v-if="error" class="auth-error">{{ error }}</div>
        <button type="submit" class="brut-btn-orange auth-submit" :disabled="loading">
          {{ loading ? t('customer.signingIn') : t('auth.signIn') }}
        </button>
      </form>

      <p class="auth-link"><a href="#" @click.prevent="forgotPw">{{ t('customer.forgotPassword') }}</a></p>
      <p class="auth-link">
        {{ t('customer.noAccount') }}
        <router-link :to="{ name: 'CustomerRegister', query: $route.query }">{{ t('auth.register') }}</router-link>
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import { LOGO_MAIN, LOGO_SUB, CONTACT_EMAIL } from '../constants/branding'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleLogin() {
  error.value = ''
  loading.value = true
  try {
    await auth.login(email.value, password.value)
    router.push(route.query.redirect || '/track')
  } catch (e) {
    error.value = e.response?.data?.error || t('customer.loginFailed')
  } finally {
    loading.value = false
  }
}

function forgotPw() {
  alert(t('customer.forgotPasswordMsg', { email: CONTACT_EMAIL }))
}
</script>

<style scoped>
.auth-page {
  min-height: calc(100vh - 64px);
  display: flex; align-items: center; justify-content: center;
  padding: 48px 16px; background: var(--color-cream);
}
.auth-card {
  background: var(--color-white); border: 2px solid var(--color-black);
  box-shadow: 8px 8px 0 var(--color-black); padding: 40px; width: 100%; max-width: 440px;
}
.auth-brand { display: flex; align-items: baseline; gap: 6px; justify-content: center; margin-bottom: 24px; }
.auth-brand .logo-main { font-size: 22px; font-weight: 900; letter-spacing: -0.02em; }
.auth-brand .logo-x, .auth-brand .logo-sub { font-size: 20px; font-weight: 900; color: var(--color-orange); }
.auth-heading { font-size: 26px; font-weight: 800; text-align: center; }
.auth-sub { font-size: 14px; color: var(--color-gray-500); text-align: center; margin: 6px 0 24px; }
.form-group { margin-bottom: 16px; }
.form-group label { display: block; font-size: 11px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.5px; margin-bottom: 6px; }
.auth-error { background: #FF17440f; border: 2px solid var(--color-red); color: var(--color-red); padding: 10px; font-size: 13px; font-weight: 600; margin-bottom: 12px; }
.auth-submit { width: 100%; margin-top: 4px; }
.auth-link { text-align: center; margin-top: 14px; font-size: 13px; color: var(--color-gray-500); }
.auth-link a { color: var(--color-orange); font-weight: 700; }
</style>
