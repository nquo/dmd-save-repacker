import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath } from 'node:url'

export default defineConfig({
  plugins: [vue()],
  server: {
    fs: {
      allow: [
        fileURLToPath(new URL('.', import.meta.url)),
        fileURLToPath(new URL('../doc/Affixes.md', import.meta.url)),
      ],
    },
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
