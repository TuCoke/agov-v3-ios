import React from 'react'
import ReactDOM from 'react-dom/client'
import { MantineProvider, createTheme } from '@mantine/core'
import '@mantine/core/styles.css'
import { App } from './App'
import '../shared/styles.css' // 自定义样式在 Mantine 之后引入,需要时可覆盖

// 白屏兜底:页面挂了至少要能看见原因。
//
// 控制台要在各种手机浏览器上开(很多连开发者工具都没有),一旦 JS 抛错就是一片全黑,
// 什么线索都没有 —— 排查只能靠猜。这里把错误直接画到页面上。
function showFatal(msg: string) {
  const el = document.getElementById('root')
  if (!el || el.childElementCount > 0) return // 已经渲染出东西了就别盖掉
  el.innerHTML =
    '<div style="padding:16px;color:#fca5a5;font:13px/1.7 system-ui,monospace;white-space:pre-wrap;word-break:break-all">' +
    '<b style="color:#e6e9ef">页面加载失败</b>\n\n' +
    msg.replace(/[<>&]/g, (c) => ({ '<': '&lt;', '>': '&gt;', '&': '&amp;' })[c] as string) +
    '\n\n请把这段截图发给开发者。</div>'
}
window.addEventListener('error', (e) => {
  showFatal(`${e.message}\n${e.filename || ''}${e.lineno ? ':' + e.lineno : ''}`)
})
window.addEventListener('unhandledrejection', (e) => {
  showFatal('未处理的 Promise 拒绝: ' + String((e as PromiseRejectionEvent).reason))
})

// 暗色主题,主色绿。
//
// 【必须和 styles.css 的 --accent 同色】。两边各一套色的话,Mantine 的按钮/输入框
// 和我们手写的那些控件会一个绿一个蓝,同一屏里像两个产品拼起来的。
const theme = createTheme({ primaryColor: 'green' })

try {
  ReactDOM.createRoot(document.getElementById('root')!).render(
    <React.StrictMode>
      <MantineProvider defaultColorScheme="dark" theme={theme}>
        <App />
      </MantineProvider>
    </React.StrictMode>,
  )
} catch (err) {
  showFatal(String(err instanceof Error ? err.stack || err.message : err))
}
