import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// 开发时:vite dev(:5173)把 /client(WS)/agent(WS)/mcp 反代到 Go 服务端 :9091。
// 生产时:npm run build → ../web/,由 Go 的 http.FileServer 直接托管(main.go 的 -web 默认 ./web)。
//
// 这里必须和 Go 那边的目录【对齐】。原先输出到 dist/、而 Go 读 web/,
// 结果是构建了也不生效:浏览器一直拿着几天前手工拷进 web/ 的旧产物,
// 新写的页面(素材库)根本没进去,还因为旧前端配新后端报了个
// 「Cannot read properties of null」的白屏。构建产物的落点不能靠人工搬运。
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
    outDir: '../../server/web',
    // 清空重建:hash 变了旧 assets 不会自动删,攒着迟早分不清哪个在用。
    // 非 Vite 产物(index.legacy.html / uptest.html)已挪进 public/,
    // 构建时会被原样带出来,不会被这一下清掉。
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
