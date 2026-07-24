import { createRouter, createWebHistory } from 'vue-router'
import routes from './routes'

export default function useRouter({ app, pinia }) {
  const router = createRouter({
    scrollBehavior: () => ({ left: 0, top: 0 }),
    history: createWebHistory(),
    routes,
  })

  router.beforeEach(async (to) => {
    const title = to.meta.title
    if (title) {
      document.title = title
    } else {
      document.title = `ProfitPerLoad`
    }
  })

  app.use(router)

  return router
}
