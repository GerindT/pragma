import { defineStore } from 'pinia'
import axios from 'axios'

export const useEventStore = defineStore('events', {
  state: () => ({ items: [], loading: false, error: null }),
  actions: {
    async fetchAll() {
      this.loading = true
      this.error = null
      try {
        const { data } = await axios.get('/api/events')
        this.items = Array.isArray(data?.data) ? data.data : Array.isArray(data) ? data : []
      } catch (e) {
        this.error = e.response?.data?.error || e.message
        this.items = []
      } finally {
        this.loading = false
      }
    },
    async fetchOne(id, force = false) {
      const numId = Number(id)
      if (!force) {
        const cached = this.items.find((e) => e.id === numId)
        if (cached?.slots !== undefined) return cached
      }

      this.error = null
      try {
        const { data } = await axios.get(`/api/events/${numId}`)
        const event = data.data || data
        const idx = this.items.findIndex((e) => e.id === numId)
        if (idx >= 0) this.items[idx] = event
        else this.items.push(event)
        return event
      } catch (e) {
        this.error = e.response?.data?.error || e.message
        return null
      }
    },
    async create(event) {
      const { data } = await axios.post('/api/events', event)
      const created = data.data || data
      this.items.unshift(created)
      return created
    },
    async update(id, event) {
      const { data } = await axios.put(`/api/events/${id}`, event)
      const updated = data.data
      if (updated && typeof updated === 'object' && updated.id) {
        const idx = this.items.findIndex((e) => e.id === Number(id))
        if (idx >= 0) this.items[idx] = updated
      } else {
        await this.fetchOne(id, true)
      }
    },
    async sendQuote(id) {
      const { data } = await axios.post(`/api/events/${id}/send-quote`)
      const event = data.data
      if (event) {
        const idx = this.items.findIndex((e) => e.id === Number(id))
        if (idx >= 0) this.items[idx] = event
      }
      return data
    },
    async recalculateQuote(id) {
      const { data } = await axios.post(`/api/events/${id}/quote/recalculate`)
      const event = data.data
      if (event) {
        const idx = this.items.findIndex((e) => e.id === Number(id))
        if (idx >= 0) this.items[idx] = event
      }
      return data
    },
    async remove(id) {
      await axios.delete(`/api/events/${id}`)
      this.items = this.items.filter((e) => e.id !== id)
    },
    async fetchMaterialsSummary(id) {
      const { data } = await axios.get(`/api/events/${id}/assets/summary`)
      return data?.data ?? null
    },
    async proposeMaterials(id) {
      const { data } = await axios.post(`/api/events/${id}/assets/propose`)
      return data?.data ?? null
    },
    async approveMaterials(id, assetIds = []) {
      const { data } = await axios.post(`/api/events/${id}/assets/approve`, { asset_ids: assetIds })
      return data?.data ?? null
    },
    async rejectMaterials(id, assetIds, reason = '') {
      const { data } = await axios.post(`/api/events/${id}/assets/reject`, { asset_ids: assetIds, reason })
      return data?.data ?? null
    },
  },
})
