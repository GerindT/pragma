<template>
  <div class="auth-page">
    <div class="auth-card anim-fade-up">
      <div class="auth-brand">
        <span class="logo-main">{{ LOGO_MAIN }}</span>
        <span class="logo-x">×</span>
        <span class="logo-sub">{{ LOGO_SUB }}</span>
      </div>

      <h2 class="auth-heading">{{ t('customer.createAccount') }}</h2>
      <p class="auth-sub">{{ t('customer.createAccountSub') }}</p>

      <form @submit.prevent="handleRegister">
        <div class="form-group">
          <label>{{ t('customer.fullName') }}</label>
          <input class="brut-input" v-model="form.name" required />
        </div>
        <div class="form-group">
          <label>{{ t('common.email') }}</label>
          <input class="brut-input" v-model="form.email" type="email" required />
        </div>
        <div class="auth-row">
          <div class="form-group">
            <label>{{ t('common.phone') }}</label>
            <input class="brut-input" v-model="form.phone" />
          </div>
          <div class="form-group">
            <label>{{ t('customer.companyOptional') }}</label>
            <input class="brut-input" v-model="form.company" />
          </div>
        </div>
        <div class="auth-row">
          <div class="form-group">
            <label>{{ t('common.password') }}</label>
            <input class="brut-input" v-model="form.password" type="password" required minlength="6" />
            <span class="field-hint">{{ t('customer.passwordHint') }}</span>
          </div>
          <div class="form-group">
            <label>{{ t('customer.confirmPassword') }}</label>
            <input class="brut-input" v-model="form.confirm" type="password" required />
          </div>
        </div>
        <div v-if="error" class="auth-error">{{ error }}</div>
        <button type="submit" class="brut-btn-orange auth-submit" :disabled="loading">
          {{ loading ? t('customer.creating') : t('customer.createAccount') }}
        </button>
      </form>

      <p class="auth-link">
        {{ t('customer.hasAccount') }}
        <router-link to="/login">{{ t('customer.signInLink') }}</router-link>
      </p>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import { LOGO_MAIN, LOGO_SUB } from '../constants/branding'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const form = reactive({ name:'', email:'', phone:'', company:'', password:'', confirm:'' })
const error = ref('')
const loading = ref(false)

async function handleRegister() {
  error.value = ''
  if (form.password !== form.confirm) {
    error.value = t('customer.passwordMismatch')
    return
  }
  if (form.password.length < 6) {
    error.value = t('customer.passwordTooShort')
    return
  }
  loading.value = true
  try {
    await auth.register({ name:form.name, email:form.email, phone:form.phone, company:form.company, password:form.password })
    router.push(route.query.redirect || '/customer')
  } catch (e) {
    error.value = e.response?.data?.error || t('customer.registerFailed')
  } finally {
    loading.value = false
  }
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
  box-shadow: 8px 8px 0 var(--color-black); padding: 40px; width: 100%; max-width: 480px;
}
.auth-brand { display: flex; align-items: baseline; gap: 6px; justify-content: center; margin-bottom: 24px; }
.auth-brand .logo-main { font-size: 22px; font-weight: 900; letter-spacing: -0.02em; }
.auth-brand .logo-x, .auth-brand .logo-sub { font-size: 20px; font-weight: 900; color: var(--color-orange); }
.auth-heading { font-size: 26px; font-weight: 800; text-align: center; }
.auth-sub { font-size: 14px; color: var(--color-gray-500); text-align: center; margin: 6px 0 24px; }
.auth-row { display: flex; gap: 12px; }
.auth-row .form-group { flex: 1; }
.form-group { margin-bottom: 16px; }
.form-group label { display: block; font-size: 11px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.5px; margin-bottom: 6px; }
.field-hint { display: block; font-size: 11px; color: var(--color-gray-500); margin-top: 4px; font-weight: 400; text-transform: none; letter-spacing: 0; }
.auth-error { background: #FF17440f; border: 2px solid var(--color-red); color: var(--color-red); padding: 10px; font-size: 13px; font-weight: 600; margin-bottom: 12px; }
.auth-submit { width: 100%; margin-top: 4px; }
.auth-link { text-align: center; margin-top: 14px; font-size: 13px; color: var(--color-gray-500); }
.auth-link a { color: var(--color-orange); font-weight: 700; }
</style>
