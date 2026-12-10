import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

export default defineConfig({
  plugins: [react()],
  build: {
    outDir: path.resolve(__dirname, '../cmd/agov-cloud/dist'),
    emptyOutDir: true,
  },
  server: {
    port: 5178,
    proxy: {
      '/api': 'http://127.0.0.1:18820',
      '/ws': {
        target: 'ws://127.0.0.1:18820',
        ws: true,
      },
    },
  },
})
