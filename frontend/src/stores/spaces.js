import { defineStore } from 'pinia'
import axios from 'axios'

export const useSpaceStore = defineStore('spaces', {
  state: () => ({ items: [], loading: false, error: null }),
  actions: {
    async fetchAll() {
      this.loading = true
      try {
        const { data } = await axios.get('/api/spaces')
        this.items = Array.isArray(data?.data) ? data.data : Array.isArray(data) ? data : []
      } catch (e) { this.error = e.message }
      finally { this.loading = false }
    },
    async create(space) { const { data } = await axios.post('/api/spaces', space); const created = data.data || data; this.items.unshift(created); return created },
    async update(id, space) { await axios.put(`/api/spaces/${id}`, space); await this.fetchAll() },
    async remove(id) { await axios.delete(`/api/spaces/${id}`); this.items = this.items.filter(s => s.id !== id) },
    async getOne(id) { const { data } = await axios.get(`/api/spaces/${id}`); return data.data || data },
    async saveSlots(id, slots) { await axios.put(`/api/spaces/${id}/slots`, { slots }) },
    async uploadImage(id, file) {
      const fd = new FormData(); fd.append('image', file)
      const { data } = await axios.post(`/api/spaces/${id}/images`, fd, { headers: { 'Content-Type': 'multipart/form-data' } })
      return data.data
    },
    async uploadDocument(id, file) {
      const fd = new FormData(); fd.append('file', file)
      const { data } = await axios.post(`/api/spaces/${id}/documents`, fd, { headers: { 'Content-Type': 'multipart/form-data' } })
      return data.data
    }
  }
})
