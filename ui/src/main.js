import { createApp } from 'vue'
import useRouter from '@/router'
import usePinia from '@/stores'
import './style.css'
import './styles/base.scss'

import App from './App.vue'

const app = createApp(App)

;(async () => {
  const pinia = await usePinia({ app })
  await useRouter({ app, pinia })

  app.mount('#app')
})()
