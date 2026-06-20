import { createApp } from 'vue'
import { createPinia } from 'pinia'
import axios from 'axios'
import router from './router'
import App from './App.vue'
import { useAuthStore } from './stores/auth'
import { useLocaleStore } from './stores/locale'
import { i18n } from './plugins/i18n'
import './styles/public-design-system.css'
import './styles/animations.css'
import './styles/responsive.css'

const app = createApp(App)
const pinia = createPinia()
app.use(pinia)
app.use(i18n)

const localeStore = useLocaleStore()
localeStore.init()

// Axios interceptor — single token for all users
axios.interceptors.request.use(config => {
  const token = localStorage.getItem('pyramid_token')
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

axios.interceptors.response.use(
  response => response,
  error => {
    if (error.response?.status === 401) {
      const auth = useAuthStore()
      auth.logout()
      if (window.location.pathname.startsWith('/admin')) router.push('/login')
    }
    return Promise.reject(error)
  }
)

app.use(router)
app.mount('#app')
