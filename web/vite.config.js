import textFloor from '../shared/textFloor.mjs'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

const pagesBase = process.env.PAGES_BASE || ''
const base = pagesBase
  ? `${pagesBase.endsWith('/') ? pagesBase : `${pagesBase}/`}app/`
  : '/app/'

export default defineConfig({
  base,
  build: {
    outDir: 'dist-app',
    emptyOutDir: true,
  },
  plugins: [vue()],
  css: { postcss: { plugins: [textFloor()] } },
  server: {
    proxy: {
      '/v1': {
        target: 'http://127.0.0.1:8787',
        changeOrigin: true,
      },
    },
  },
})
