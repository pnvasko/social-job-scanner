import { inject } from 'vue'
import { isFunction, isPromise, isStringNotEmpty } from '@/components/utils/is'
import { apiInstanceKey } from '@/components/utils/symbols'

export class ApiError extends Error {
	constructor(message, err) {
		super(message)
		this.name = 'ApiError'
		this.originalError = err
		this.errors = err.response?.data?.errors
	}
}

export class ApiValidationError extends Error {
	constructor(message) {
		super(message)
		this.name = 'ApiValidationError'
	}
}

const AUTH_REDIRECT = import.meta.env.VITE_APP_BOARD_AUTH_LOGIN_URL

export default class AbstractApiService {
	constructor(options = {}) {
		this.api = options.api || inject(apiInstanceKey)
		this.api.interceptors.response.use(
			response => response,
			error => {
				// console.log('error.api.service: ', error, error.response?.status)
				const status = error.response?.status
				if (status === 401 || status === 403) {
					const currentUrl = window.location.href
					const routeto = btoa(currentUrl)
					window.location.href = `${AUTH_REDIRECT}?routeto=${routeto}`
				}
				return Promise.reject(error)
			},
		)
	}

	async validationWrapper(callback) {
		return isPromise(callback) ? await callback : callback
	}

	async apiWrapper(callback, validation) {
		try {
			const resp = await callback
			const { data } = resp
			const isDataValid = isFunction(validation) ? await this.validationWrapper(validation(data)) : true
			if (isDataValid) {
				return { success: true, data }
			}
			return { success: false, error: new ApiValidationError('error.validation') }
		} catch (err) {
			if (err.response?.data) {
				const message = isStringNotEmpty(err.response.data)
					? err.response.data
					: isStringNotEmpty(err.response.data?.error_message)
						? err.response.data?.error_message
						: isStringNotEmpty(err.response.data?.error)
							? err.response.data.error
							: 'error.api.service'
				return { success: false, error: new ApiError(message, err) }
			}

			return { success: false, error: new ApiError('error.api.service', err) }
		}
	}
}
