import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig(() => {
  return {
    base: '/',
    server: {
      host: '127.0.0.1',
      port: 8080,
      strictPort: true,
      proxy: {
        '/api': {
          target: 'http://127.0.0.1:9092',
        },
      },
    },
    plugins: [vue()],
    css: {
      preprocessorOptions: {
        scss: {
          // Design tokens available in every <style lang="scss"> block.
          additionalData: `@use "@/styles/tokens.scss" as *;\n`,
        },
      },
    },
    resolve: {
      extensions: ['.js', '.ts', '.vue'],
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
    },
  }
})
