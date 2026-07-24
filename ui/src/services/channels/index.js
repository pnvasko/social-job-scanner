import { AbstractApiService } from '@/services/abstract/index.js'
import axios from 'axios'
import qs from 'qs'

const URL = '/channels'

class ChannelsApiService extends AbstractApiService {
  constructor(options = {}) {
    super(options)
  }

  channelsValidate(data) {
    return true
  }

  async getChannels() {
    const { data, success, error } = await this.apiWrapper(this.api.get(`${URL}`), this.channelsValidate)
    if (!success) {
      console.info(`todo.ChannelsApiService.getChannels error: ${error}`)
      throw new Error('error get data from api service')
    }
    return data
  }

  async uploadChannels(channels) {
    const { data, success, error } = await this.apiWrapper(this.api.put(`${URL}`, { channels }), this.channelsValidate)
    if (!success) {
      console.info(`todo.ChannelsApiService.uploadChannels error: ${error}`)
      throw new Error('error get data from api service')
    }
    return data
  }
}

function useChannelsApiService() {
  const instanceOptions = {
    baseURL: `${import.meta.env.VITE_APP_URL}`,
    withCredentials: true,
  }
  const api = axios.create(instanceOptions)
  return new ChannelsApiService({ api })
}

export { ChannelsApiService, useChannelsApiService }
