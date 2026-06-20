<template>
  <nav class="breadcrumb">
    <span v-for="(crumb, i) in crumbs" :key="i" class="crumb-item">
      <router-link v-if="crumb.to && i < crumbs.length-1" :to="crumb.to">{{ crumb.label }}</router-link>
      <span v-else class="crumb-last">{{ crumb.label }}</span>
      <span v-if="i < crumbs.length-1" class="crumb-sep">›</span>
    </span>
  </nav>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()

const ADMIN_SECTIONS = {
  events: { label: 'Event Requests', to: '/admin/events' },
  spaces: { label: 'Spaces', to: '/admin/spaces' },
  inventory: { label: 'Inventory', to: '/admin/inventory' },
}

const crumbs = computed(() => {
  const seg = route.path.split('/').filter(Boolean)

  if (seg[0] === 'admin') {
    const parts = [{ label: 'Home', to: '/admin' }]
    if (seg.length === 1) {
      parts.push({ label: 'Dashboard' })
      return parts
    }

    const section = ADMIN_SECTIONS[seg[1]]
    if (section) parts.push(section)

    if (seg[1] === 'events' && seg[2]) parts.push({ label: 'Event Detail' })
    else if (seg[1] === 'spaces' && seg[2] === 'floorplan') parts.push({ label: 'Floor Plan' })
    else if (seg[1] === 'spaces' && seg[2]) parts.push({ label: 'Space Detail' })

    return parts
  }

  const parts = [{ label: 'Home', to: '/' }]
  if (route.path === '/') return parts

  if (seg[0] === 'customer') parts.push({ label: 'My Events' })
  else if (seg[0] === 'login') parts.push({ label: 'Login' })
  else if (seg[0] === 'spaces' || seg[0] === 'book') parts.push({ label: 'Book a Space' })
  else if (seg[0] === 'track') parts.push({ label: 'Track Request' })
  else parts.push({ label: seg[0] })

  return parts
})
</script>

<style scoped>
.breadcrumb {
  padding: 0 0 20px 0; font-size: 13px; color: var(--color-muted); display: flex; align-items: center; gap: 4px;
}
.crumb-item a { color: var(--color-brand); text-decoration: none; font-weight: 600; }
.crumb-item a:hover { text-decoration: underline; }
.crumb-last { color: var(--color-text); font-weight: 700; }
.crumb-sep { margin: 0 4px; color: var(--color-muted); }
</style>
