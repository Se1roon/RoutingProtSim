import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Address of the Go backend during development (see backend/cmd/server).
const BACKEND_URL = 'http://localhost:8080'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    // Forward API calls to the Go server so the frontend can use relative URLs
    // (same origin as in production, no CORS needed).
    proxy: {
      '/api': BACKEND_URL,
    },
  },
})
