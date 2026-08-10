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
      // 素材图片由服务端提供。不代理的话 vite 会把它当前端路由做 SPA fallback,
      // 回一个 200 的 index.html —— 浏览器拿 HTML 当图片解析,表现就是「图裂了」,
      // 而状态码还是 200,看不出哪儿错。
      '/materials': 'http://127.0.0.1:9091',
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    // 显式指定目标,别用默认值。
    //
    // Vite 默认 target 是 'modules'(≈ Chrome 87 / Safari 14 / Firefox 78),
    // 在那之前的浏览器拿到产物会直接语法报错 —— 白屏,连错误提示都看不到。
    // 控制台要在各种手机上打开(包括旧安卓自带浏览器),这里放宽到 ES2019。
    //
    // 注意 target 只降级**语法**,不补 API。真要支持更老的机器得上
    // @vitejs/plugin-legacy(会额外产出一份 legacy bundle,体积翻倍),
    // 目前没上 —— 等真遇到跑不起来的机器再说。
    target: ['es2019', 'chrome70', 'safari12', 'firefox68', 'edge79'],
  },
})
