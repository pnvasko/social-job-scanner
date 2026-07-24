import { reactive } from 'vue'
import { defineStore, acceptHMRUpdate } from 'pinia'
import { useChannelsApiService } from '@/services/channels/index.js'

export const useChannelsStore = defineStore('ChannelsStore', () => {
  const state = reactive({
    loadingChannels: false,
    loadedChannels: false,
    channelsLoading: false,
    channelsLoaded: false,
    channels: [],
  })
  const service = useChannelsApiService()

  async function fetchChannels(force = false) {
    if (state.channelsLoaded && !force) return state.channels
    if (state.channelsLoading) return
    state.channelsLoading = true

    try {
      const resp = await service.getChannels()
      state.channelsLoaded = true
      state.channels = resp ?? []
    } catch (error) {
      console.error('ChannelsStore.fetchChannels:', error)
      state.channels = []
    } finally {
      state.channelsLoading = false
    }

    return state.channels
  }

  async function uploadChannels(channels = []) {
    console.log('channels: ', channels)
    state.loadingChannels = true
    try {
      const resp = await service.uploadChannels(channels)
      console.log('uploadChannels.resp:', resp)
      state.loadedChannels = true
    } catch (error) {
      console.error('ChannelsStore.uploadChannels:', error)
      state.channels = []
    } finally {
      state.loadingChannels = false
    }
  }

  return { state, fetchChannels, uploadChannels }
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useChannelsStore, import.meta.hot))
}
