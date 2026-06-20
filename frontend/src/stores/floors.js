import { defineStore } from 'pinia'
import axios from 'axios'

export const useFloorStore = defineStore('floors', {
  state: () => ({ items: [], loading: false, error: null }),
  actions: {
    async fetchAll() {
      this.loading = true
      try {
        const { data } = await axios.get('/api/floors')
        this.items = Array.isArray(data?.data) ? data.data : Array.isArray(data) ? data : []
      } catch (e) { this.error = e.message }
      finally { this.loading = false }
    },
    async create(floor) {
      const { data } = await axios.post('/api/floors', floor)
      const created = data.data || data
      this.items.push(created)
      return created
    },
    async update(id, floor) {
      await axios.put(`/api/floors/${id}`, floor)
      await this.fetchAll()
    },
    async remove(id) {
      await axios.delete(`/api/floors/${id}`)
      this.items = this.items.filter(f => f.id !== id)
    },
    async uploadImage(id, file) {
      const fd = new FormData()
      fd.append('image', file)
      const { data } = await axios.post(`/api/floors/${id}/image`, fd, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      const url = data.data?.image_url || data.image_url
      const f = this.items.find(x => x.id === id)
      if (f) f.image_url = url
      return url
    },
  },
})
