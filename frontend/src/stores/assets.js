import { defineStore } from 'pinia'
import axios from 'axios'

export const useAssetStore = defineStore('assets', {
  state: () => ({ items: [], loading: false, error: null }),
  actions: {
    async fetchAll() {
      this.loading = true
      try {
        const { data } = await axios.get('/api/assets')
        this.items = Array.isArray(data?.data) ? data.data : Array.isArray(data) ? data : []
      } catch (e) { this.error = e.message }
      finally { this.loading = false }
    },
    async create(asset) { const { data } = await axios.post('/api/assets', asset); this.items.unshift(data.data || data); return data },
    async update(id, asset) { await axios.put(`/api/assets/${id}`, asset); await this.fetchAll() },
    async remove(id) { await axios.delete(`/api/assets/${id}`); this.items = this.items.filter(a => a.id !== id) }
  }
})
