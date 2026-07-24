import { createPinia } from 'pinia'
import { createPersistedState } from 'pinia-plugin-persistedstate'

export default async function usePinia({ app }) {
  const pinia = createPinia()
  pinia.use(
    createPersistedState({
      key: (id) => `__ppl_persisted__${id}`,
      storage: localStorage,
    })
  )

  app.use(pinia)

  return pinia
}
