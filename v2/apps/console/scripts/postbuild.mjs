// vite 构建后处理：把 web/index.html 复制一份到 web/console/index.html。
//
// 【为什么需要这一步】
// 服务端把 /console/ 交给 http.FileServer，它会解析成 <web>/console/index.html。
// 而 vite 的产物只落在 <web> 根目录（base='/'，为了让 Tauri 客户端也能直接用根 index.html）。
// 少了这一份，线上 /console/ 就是 404 —— 2026-11-13 部署时真的踩到了，
// 当时是手工在服务器上补的；手工补的东西下次发版必然丢，所以挪到这里。
//
// 【为什么不用 shell 的 cp】
// 项目在 Windows/macOS/Linux 上都会构建，cp/mkdir 的参数和行为不一致；
// 这里用 Node 原生 fs，三端一致，也不需要额外依赖。

import { copyFileSync, existsSync, mkdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
// apps/console/scripts -> apps/console -> apps -> v2 -> v2/server/web
const webDir = join(here, '..', '..', '..', 'server', 'web')
const from = join(webDir, 'index.html')
const toDir = join(webDir, 'console')
const to = join(toDir, 'index.html')

if (!existsSync(from)) {
  console.error('[postbuild] 找不到 ' + from + '，先跑 vite build')
  process.exit(1)
}

mkdirSync(toDir, { recursive: true })
copyFileSync(from, to)
console.log('[postbuild] 已生成 web/console/index.html（服务端 /console/ 的入口）')
