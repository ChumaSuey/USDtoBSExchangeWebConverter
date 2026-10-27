import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  build: {
    // Compiles assets directly into the Go static folder.
    outDir: '../public',
    emptyOutDir: true,
  },
  server: {
    proxy: {
      // Proxies API calls to the Go backend during local dev.
      '/api': 'http://localhost:8080',
    },
  },
  test: {
    environment: 'node',
    include: ['src/**/*.test.{js,jsx}'],
  },
})
