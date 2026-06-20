import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

import Login from '../views/Login.vue'
import Dashboard from '../views/Dashboard.vue'
import EventRequests from '../views/EventRequests.vue'
import Spaces from '../views/Spaces.vue'
import Floors from '../views/Floors.vue'
import FloorEditor from '../views/FloorEditor.vue'
import Inventory from '../views/Inventory.vue'
import FloorPlan from '../views/FloorPlan.vue'
import EventDetail from '../views/EventDetail.vue'
import Landing from '../views/Landing.vue'
import SpacesBook from '../views/SpacesBook.vue'
import CustomerRegister from '../views/CustomerRegister.vue'
import CustomerDashboard from '../views/CustomerDashboard.vue'
import PublicTrack from '../views/PublicTrack.vue'

const routes = [
  // ══ PUBLIC (no auth) ══
  { path: '/',                   name: 'Landing',          component: Landing,          meta: { public: true } },
  { path: '/login',              name: 'Login',            component: Login,            meta: { public: true } },
  { path: '/register',           name: 'Register',         component: CustomerRegister, meta: { public: true } },
  { path: '/spaces',             name: 'SpacesBook',       component: SpacesBook,       meta: { public: true } },
  { path: '/book',               name: 'BookingWizard',    component: SpacesBook,       meta: { public: true } },
  { path: '/track',              name: 'Track',            component: PublicTrack,      meta: { public: true } },
  { path: '/track/:ref',         name: 'PublicTrack',      component: PublicTrack,      meta: { public: true } },

  // ══ CUSTOMER (logged in) ══
  { path: '/customer',           name: 'CustomerDashboard', component: CustomerDashboard },

  // ══ ADMIN (staff only) ══
  { path: '/admin',              name: 'Dashboard',        component: Dashboard },
  { path: '/admin/events',       name: 'EventRequests',    component: EventRequests },
  { path: '/admin/events/:id',   name: 'EventDetail',      component: EventDetail },
  { path: '/admin/spaces',       name: 'Spaces',           component: Spaces },
  { path: '/admin/spaces/:id/floorplan', name: 'FloorPlan', component: FloorPlan },
  { path: '/admin/floors',       name: 'Floors',           component: Floors },
  { path: '/admin/floors/:id/editor', name: 'FloorEditor', component: FloorEditor },
  { path: '/admin/inventory',    name: 'Inventory',        component: Inventory },
]

const router = createRouter({ history: createWebHistory(), routes })

router.beforeEach((to, from, next) => {
  const auth = useAuthStore()
  if (to.meta.public) return next()
  if (!auth.isLoggedIn) return next('/login')
  if (to.path.startsWith('/admin') && !auth.isStaff) return next('/customer')
  next()
})

export default router
