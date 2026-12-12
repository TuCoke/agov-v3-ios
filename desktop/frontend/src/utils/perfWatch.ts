// 前端卡顿/可见性自诊断（轻量、默认常驻）：
// - 主线程卡顿检测：仅在页面可见时统计（隐藏时浏览器会把定时器节流到 1 分钟，
//   否则会误报"卡顿 60 秒"，这类误报之前严重干扰了断线排查）
// - 长任务检测（PerformanceObserver > 500ms）
// - 窗口可见性变化上报（hidden/visible）：用于和隧道回收、断线时间线对齐
// 所有事件都 POST 到后端 /api/debug/client-stall，最终出现在主日志里。
let installed = false
let lastVisibility = ''

function report(kind: string, ms: number) {
  try {
    void fetch('/api/debug/client-stall', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ kind, ms }),
    })
  } catch {
    // ignore
  }
}

export function installPerfWatch() {
  if (installed) return
  installed = true

  // 窗口可见性变化：切到其他软件/最小化/恢复 都记录，用于对齐"隧道空闲回收/重建"时间线。
  lastVisibility = document.visibilityState
  document.addEventListener('visibilitychange', () => {
    const state = document.visibilityState
    if (state === lastVisibility) return
    lastVisibility = state
    // ms 字段用 0，仅记录事件；kind 区分 hidden/visible
    report(state === 'hidden' ? 'window-hidden' : 'window-visible', 0)
  })

  // 主线程卡顿检测：定时器漂移 > 3s 视为一次卡死（只在页面可见时判定，避免后台节流误报）
  let last = performance.now()
  window.setInterval(() => {
    const now = performance.now()
    const gap = now - last
    last = now
    if (gap > 3000 && document.visibilityState === 'visible') {
      report('main-thread-stall', Math.round(gap))
    }
  }, 1000)

  // 长任务检测（Chrome/Edge 支持 longtask；不支持时静默跳过）
  try {
    const obs = new PerformanceObserver((list) => {
      for (const entry of list.getEntries()) {
        const ms = Math.round(entry.duration)
        if (ms > 500) report('long-task', ms)
      }
    })
    obs.observe({ entryTypes: ['longtask'] })
  } catch {
    // ignore
  }
}
