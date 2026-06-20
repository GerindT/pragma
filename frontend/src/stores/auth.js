import { defineStore } from 'pinia'
import axios from 'axios'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('pyramid_token') || null,
    user: JSON.parse(localStorage.getItem('pyramid_user') || 'null'),
    isLoading: false,
    error: null,
  }),
  getters: {
    isLoggedIn: (state) => !!state.token,
    isAdmin: (state) => state.user?.role === 'admin',
    isStaff: (state) => ['admin','event_manager','inventory_staff'].includes(state.user?.role),
    isCustomer: (state) => state.user?.role === 'customer',
    canManageEvents: (state) => ['admin','event_manager'].includes(state.user?.role),
    canManageInventory: (state) => ['admin','inventory_staff'].includes(state.user?.role),
  },
  actions: {
    async login(email, password) {
      this.isLoading = true; this.error = null
      try {
        const { data } = await axios.post('/api/auth/login', { email, password })
        const payload = data.data || data
        this.token = payload.token
        this.user = payload.user
        localStorage.setItem('pyramid_token', payload.token)
        localStorage.setItem('pyramid_user', JSON.stringify(payload.user))
      } catch (e) {
        this.error = e.response?.data?.error || 'Login failed'
        throw e
      } finally { this.isLoading = false }
    },
    async register(form) {
      this.isLoading = true; this.error = null
      try {
        const { data } = await axios.post('/api/auth/register', form)
        const payload = data.data || data
        this.token = payload.token
        this.user = payload.user
        localStorage.setItem('pyramid_token', payload.token)
        localStorage.setItem('pyramid_user', JSON.stringify(payload.user))
      } catch (e) {
        this.error = e.response?.data?.error || 'Registration failed'
        throw e
      } finally { this.isLoading = false }
    },
    async fetchMe() {
      if (!this.token) return false
      try {
        const { data } = await axios.get('/api/auth/me')
        this.user = { ...this.user, ...(data.data || data) }
        localStorage.setItem('pyramid_user', JSON.stringify(this.user))
        return true
      } catch { this.logout(); return false }
    },
    logout() {
      this.token = null; this.user = null; this.error = null
      localStorage.removeItem('pyramid_token')
      localStorage.removeItem('pyramid_user')
    }
  }
})
