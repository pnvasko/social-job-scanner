// VITE_KRATOS_URL

const endpoints = {
  app: 'VITE_APP_URL',
}

let appUrl = import.meta.env[endpoints.app]

const useApiEndpoint = () => ({
  [endpoints.app]: appUrl ?? '/api/v1/',
})

export { endpoints, useApiEndpoint }
