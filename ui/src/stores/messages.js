import { reactive } from 'vue'
import { defineStore, acceptHMRUpdate } from 'pinia'
import { usePrescreenApiService } from '@/services/prescreen/index.js'


export const useMessagesStore = defineStore('MessagesStore', () => {
  const state = reactive({
    prescreenMessagesLoading: false,
    prescreenMessagesLoaded: false,
    prescreenMessages: [],
  })
  const service = usePrescreenApiService()

  async function fetchPrescreenMessages(force = false) {
    if (state.prescreenMessagesLoaded && !force) return state.prescreenMessages
    if (state.prescreenMessagesLoading) return
    state.prescreenMessagesLoading = true

    try {
      const resp = await service.getPrescreenMessages()
      state.prescreenMessagesLoaded = true
      state.prescreenMessages = resp ?? []
    } catch (error) {
      console.error('MessagesStore.fetchPrescreenMessages:', error)
      state.prescreenMessages = []
    } finally {
      state.prescreenMessagesLoading = false
    }

    return state.prescreenMessages
  }

  async function updateMessageStatus(id, status) {
    const row = state.prescreenMessages.find((m) => m.id === id)
    const prev = row ? row.status : undefined
    // optimistic update, roll back on failure
    if (row) row.status = status
    try {
      await service.updateStatus(id, status)
    } catch (error) {
      console.error('MessagesStore.updateMessageStatus:', error)
      if (row) row.status = prev
      throw error
    }
  }

  return { state, fetchPrescreenMessages, updateMessageStatus }
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useMessagesStore, import.meta.hot))
}
