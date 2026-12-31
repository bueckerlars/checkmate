import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'

const path = (name: string) => fileURLToPath(new URL(name, import.meta.url))

export default defineConfig({
  publicDir: false,
  resolve: { alias: { '@': path('./src') } },
  build: {
    emptyOutDir: false,
    lib: { entry: path('./sw/sw.ts'), formats: ['iife'], name: 'sw', fileName: () => 'sw.js' },
  },
})
