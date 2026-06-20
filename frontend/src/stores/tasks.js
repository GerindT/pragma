import { defineStore } from 'pinia'
import axios from 'axios'

export const useTaskStore = defineStore('tasks', {
  state: () => ({
    byEvent: {},
    detail: null,
    loading: false,
    error: null,
  }),
  getters: {
    forEvent: (state) => (eventId) => state.byEvent[eventId] || [],
  },
  actions: {
    async fetchByEvent(eventId) {
      this.loading = true
      this.error = null
      try {
        const { data } = await axios.get(`/api/events/${eventId}/tasks`)
        const items = Array.isArray(data?.data) ? data.data : []
        this.byEvent[eventId] = items
        return items
      } catch (e) {
        this.error = e.message
        throw e
      } finally {
        this.loading = false
      }
    },
    async fetchDetail(taskId) {
      const { data } = await axios.get(`/api/tasks/${taskId}`)
      this.detail = data?.data || data
      return this.detail
    },
    async createForEvent(eventId, task) {
      const { data } = await axios.post(`/api/events/${eventId}/tasks`, task)
      const created = data?.data || data
      if (!this.byEvent[eventId]) this.byEvent[eventId] = []
      this.byEvent[eventId].push(created)
      return created
    },
    async update(taskId, payload) {
      await axios.put(`/api/tasks/${taskId}`, payload)
      await this.refreshTaskInLists(taskId)
    },
    async updateStatus(taskId, status) {
      const { data } = await axios.patch(`/api/tasks/${taskId}/status`, { status })
      const updated = data?.data || data
      this.patchTaskInLists(updated)
      if (this.detail?.id === taskId) {
        this.detail = { ...this.detail, ...updated }
      }
      return updated
    },
    async remove(taskId, eventId) {
      await axios.delete(`/api/tasks/${taskId}`)
      if (this.byEvent[eventId]) {
        this.byEvent[eventId] = this.byEvent[eventId].filter((t) => t.id !== taskId)
      }
      if (this.detail?.id === taskId) this.detail = null
    },
    async addComment(taskId, body) {
      const { data } = await axios.post(`/api/tasks/${taskId}/comments`, { body })
      const comment = data?.data || data
      if (this.detail?.id === taskId) {
        this.detail.comments = [...(this.detail.comments || []), comment]
        await this.fetchDetail(taskId)
      }
      await this.refreshTaskInLists(taskId)
      return comment
    },
    async uploadAttachment(taskId, file) {
      const form = new FormData()
      form.append('file', file)
      const { data } = await axios.post(`/api/tasks/${taskId}/attachments`, form, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      const att = data?.data || data
      if (this.detail?.id === taskId) {
        await this.fetchDetail(taskId)
      }
      await this.refreshTaskInLists(taskId)
      return att
    },
    async generateForEvent(eventId) {
      const { data } = await axios.post(`/api/events/${eventId}/generate-tasks`)
      const items = Array.isArray(data?.data) ? data.data : []
      this.byEvent[eventId] = items
      return items
    },
    patchTaskInLists(task) {
      if (!task?.id || !task?.event_id) return
      const list = this.byEvent[task.event_id]
      if (!list) return
      const idx = list.findIndex((t) => t.id === task.id)
      if (idx >= 0) list[idx] = { ...list[idx], ...task }
    },
    async refreshTaskInLists(taskId) {
      const detail = await this.fetchDetail(taskId)
      this.patchTaskInLists(detail)
      if (detail.event_id) {
        const list = this.byEvent[detail.event_id]
        if (list) {
          const idx = list.findIndex((t) => t.id === taskId)
          if (idx >= 0) {
            list[idx] = {
              ...list[idx],
              comment_count: detail.comments?.length ?? list[idx].comment_count,
              attachment_count: detail.attachments?.length ?? list[idx].attachment_count,
            }
          }
        }
      }
    },
    setEventTasks(eventId, tasks) {
      this.byEvent[eventId] = tasks
    },
  },
})
