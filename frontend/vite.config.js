import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react()],
  build: {
    // Tells Vite to compile assets directly into Go's public folder
    outDir: '../public',
    emptyOutDir: true, 
  },
  server: {
    proxy: {
      // Proxies API calls to your Go backend during local dev
      '/api': 'http://localhost:8080',
    },
  },
})