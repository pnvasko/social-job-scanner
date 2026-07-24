import { AbstractApiService } from '@/services/abstract/index.js'
import axios from 'axios'
import qs from 'qs'

const URL = '/prescreen'

class PrescreenApiService extends AbstractApiService {
  constructor(options = {}) {
    super(options)
  }

  msgValidate(data) {
    return true
  }

  async getPrescreenMessages() {
    const { data, success, error } = await this.apiWrapper(this.api.get(`${URL}`), this.msgValidate)
    if (!success) {
      console.info(`todo.PrescreenApiService.getPrescreenMessages error: ${error}`)
      throw new Error('error get data from api service')
    }
    return data
  }

  async updateStatus(id, status) {
    const { data, success, error } = await this.apiWrapper(
      this.api.patch(`${URL}/${id}/status`, { status }),
      () => true
    )
    if (!success) {
      console.info(`todo.PrescreenApiService.updateStatus error: ${error}`)
      throw new Error('error update status')
    }
    return data
  }
}

function usePrescreenApiService() {
  const instanceOptions = {
    baseURL: `${import.meta.env.VITE_APP_URL}`,
    withCredentials: true,
  }
  const api = axios.create(instanceOptions)
  return new PrescreenApiService({ api })
}

export { PrescreenApiService, usePrescreenApiService }
