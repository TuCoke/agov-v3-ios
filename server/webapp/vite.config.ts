import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// 开发时:vite dev(:5173)把 /client(WS)/agent(WS)/mcp 反代到 Go 服务端 :9091。
// 生产时:npm run build → dist/ 由 Go 的 http.FileServer 托管。
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/client': { target: 'ws://127.0.0.1:9091', ws: true },
      '/agent': { target: 'ws://127.0.0.1:9091', ws: true },
      '/mcp': 'http://127.0.0.1:9091',
      '/api': 'http://127.0.0.1:9091',
    },
  },
  build: { outDir: 'dist', emptyOutDir: true },
})
