import { useEffect, useRef, useState } from 'react'
import { Button, Drawer, Tabs } from '@mantine/core'
import { useMediaQuery } from '@mantine/hooks'
import { connMeta, targets, TASK_META, taskOf, useStore } from '../store'
import { useH264 } from '../useH264'
import { OpsPanel } from './OpsPanel'
import { LogLine } from './LogLine'

// 设备详情浮层。
//
// 两套布局,不是同一套的响应式缩放:
//   桌面 —— 三栏横排(日志 | 画面 | 操控面板),沿用原样。
//   手机 —— 云手机式「全屏播放器」:画面占满视口,页面完全不滚,
//           常用键做成底部固定键条,其余操作收进底部抽屉,设备信息做成叠在画面上的 HUD。
//
// 手机这套的依据(不是拍脑袋):
//   · 阿里云无影云手机 Web SDK 的 uiConfig 里只有 toolbar(悬浮球)/rotateDegree/exitCheck/debugPanel ——
//     成熟云手机产品在手机上根本没有「按钮区」这个东西,操作一律走浮层,视频永远占满容器。
//   · ws-scrcpy issue #21:手机浏览器上让页面能滚,滚动手势就会和设备控制打架。
//     所以这里 100dvh 锁死 + overscroll-behavior:none,页面一格都不滚。
export function DeviceDetail() {
  const openId = useStore((s) => s.openId)
  const devices = useStore((s) => s.devices)
  const devLogs = useStore((s) => s.devLogs)
  const openDetail = useStore((s) => s.openDetail)
  const setVideoSink = useStore((s) => s.setVideoSink)
  const send = useStore((s) => s.send)
  const isMobile = useMediaQuery('(max-width: 720px)') ?? false
  const jobs = useStore((s) => s.jobs)

  const [showDevLog, setShowDevLog] = useState<boolean>(() => localStorage.getItem('autogov.showdevlog') === '1')
  const toggleDevLog = (v: boolean) => {
    setShowDevLog(v)
    try {
      localStorage.setItem('autogov.showdevlog', v ? '1' : '0')
    } catch {
      /* ignore */
    }
  }
  const [sheet, setSheet] = useState(false) // 手机端底部抽屉(操控/日志)
  const stageRef = useRef<HTMLDivElement>(null)
  const screenRef = useRef<HTMLCanvasElement>(null)
  const yoloOverlayRef = useRef<HTMLCanvasElement>(null)
  const devLogRef = useRef<HTMLDivElement>(null)
  const mobLogRef = useRef<HTMLDivElement>(null)
  const pressing = useRef(false)
  const { feed, reset, hint } = useH264(screenRef)
  const curAddr = useStore((s) => s.devices.find((x) => x.id === s.openId)?.addr)

  useEffect(() => {
    if (!openId) return
    reset()
    setVideoSink(feed)
    return () => setVideoSink(null)
  }, [openId, curAddr, feed, reset, setVideoSink])

  useEffect(() => {
    if (!showDevLog) return
    const el = devLogRef.current
    if (el) el.scrollTop = el.scrollHeight
  }, [devLogs, showDevLog])

  // 抽屉里的日志页跟随滚到底
  useEffect(() => {
    const el = mobLogRef.current
    if (el) el.scrollTop = el.scrollHeight
  }, [devLogs, sheet])

  // 关掉详情时顺手收起抽屉,免得下次打开另一台设备时抽屉还开着
  useEffect(() => {
    if (!openId) setSheet(false)
  }, [openId])

  // 这里曾试过用 Fullscreen API 压制浏览器/系统的边缘手势,已撤掉:
  // Mantine 的 Drawer 是 portal 到 body 的,而全屏只渲染 .pstage 及其子树 ——
  // 一进全屏,底部抽屉就跑到全屏视图之外,点「⋯」毫无反应,操控面板整个废掉。
  // 手势问题另想办法(见下方 .pnav 的紧凑化:把空间还给画面),
  // 真要根治得靠原生壳的 systemGestureExclusionRects,网页调不到。

  // 老浏览器的滚动兜底。
  //
  // CSS 的 overscroll-behavior 要 Safari 16 才支持(2022 年才有),iOS 15 及以下
  // 完全无效 —— 在画面周围的黑边上滑动会把整页拽动、触发下拉刷新。
  // 画布自己已经 preventDefault 了,这里给整个舞台再兜一层。
  // 必须用原生监听并显式 passive:false:touchmove 在多数浏览器默认是 passive 的,
  // passive 监听里调 preventDefault 无效(还会报警告)。
  useEffect(() => {
    const el = stageRef.current
    if (!el || !isMobile) return
    const block = (e: TouchEvent) => e.preventDefault()
    el.addEventListener('touchmove', block, { passive: false })
    return () => el.removeEventListener('touchmove', block)
  }, [isMobile, openId])

  if (!openId) return null
  const d = devices.find((x) => x.id === openId)

  // canvas 的内在尺寸由解码器设成设备真实分辨率(useH264 里 canvas.width = f.displayWidth),
  // CSS 只做等比缩放,所以 canvas 的显示矩形 === 画面矩形,用 getBoundingClientRect 折算即准确。
  const relXY = (cx: number, cy: number) => {
    const r = screenRef.current!.getBoundingClientRect()
    return {
      x: Math.min(1, Math.max(0, (cx - r.left) / r.width)),
      y: Math.min(1, Math.max(0, (cy - r.top) / r.height)),
    }
  }
  const emit = (action: number, x: number, y: number) => {
    targets().forEach((id) => send({ type: 'cmd', deviceId: id, cmd: { cmd: 'touch', x, y, action } }))
  }
  const mouse = (action: number, e: React.MouseEvent) => { const p = relXY(e.clientX, e.clientY); emit(action, p.x, p.y) }
  // 触摸(手机端):同一套 touch 命令。action=1(抬起)取 changedTouches;preventDefault 防页面滚动/缩放抢手势。
  const touchEv = (action: number, e: React.TouchEvent) => {
    e.preventDefault()
    const t = action === 1 ? e.changedTouches[0] : e.touches[0]
    if (!t) return
    const p = relXY(t.clientX, t.clientY); emit(action, p.x, p.y)
  }
  const sendKey = (k: number) => targets().forEach((id) => send({ type: 'cmd', deviceId: id, cmd: { cmd: 'key', key: k } }))

  // 这台设备当前的任务。放在详情里是因为:失败要看原因、要重跑,都在这儿做最顺手。
  // 注意「人一碰画面任务就暂停」是服务端做的(见 router 的人工接管判定),
  // 这里只负责展示和重跑。
  const hit = taskOf(jobs, openId)
  const taskCard = hit && (
    <div className="tcard">
      <div className="tcrow">
        <span className={'tflag ' + TASK_META[hit.task.state].cls} style={{ position: 'static' }}>
          {TASK_META[hit.task.state].label}
        </span>
        <b>{hit.job.flow}</b>
        {!!hit.task.steps && <span className="dim">{hit.task.step || 0}/{hit.task.steps} 步</span>}
        {hit.task.tries > 1 && <span className="dim">已重试</span>}
        {hit.task.content && <span className="dim">内容:{hit.task.content}</span>}
        <span className="spacer" />
        {(hit.task.state === 'fail' || hit.task.state === 'paused') && (
          <Button
            size="compact-xs"
            onClick={() => send({ type: 'task_retry', jobId: hit.job.id, deviceId: openId })}
          >
            重跑这台
          </Button>
        )}
      </div>
      {hit.task.err && <div className="tcerr">{hit.task.err}</div>}
    </div>
  )

  const canvasEl = (
    <canvas
      id="screen"
      ref={screenRef}
      width={300}
      height={640}
      onMouseDown={(e) => { pressing.current = true; mouse(0, e) }}
      onMouseMove={(e) => { if (pressing.current) mouse(2, e) }}
      onTouchStart={(e) => touchEv(0, e)}
      onTouchMove={(e) => touchEv(2, e)}
      onTouchEnd={(e) => touchEv(1, e)}
      onTouchCancel={(e) => touchEv(1, e)}
    />
  )

  // ===================== 手机端:全屏播放器 =====================
  if (isMobile) {
    return (
      <div className="pstage" ref={stageRef}>
        {/* HUD:叠在画面上,不占布局。整条 pointer-events:none,
            只有里面的控件收事件 —— 否则设备顶部状态栏那一条就点不到了。 */}
        <div className="phud">
          <span className="pname">{d ? d.name || d.id : openId}</span>
          {d && <span className={'cbadge ' + connMeta(d.conn).cls}>{connMeta(d.conn).label}</span>}
          {d && <span className="pbat">🔋{d.battery ? d.battery + '%' : '--'}</span>}
          {d && <span className="pdim">{d.w}×{d.h}</span>}
          <span className="spacer" />
          <button className="pico" onClick={() => openDetail(null)} aria-label="关闭">✕</button>
        </div>

        <div className="pvideo">
          <div className="pfit">
            {canvasEl}
            <canvas id="yoloOverlay" ref={yoloOverlayRef} />
          </div>
          {hint && <div className="phint" dangerouslySetInnerHTML={{ __html: hint }} />}
        </div>

        {/* 底部固定虚拟键条:返回/主页/多任务是最高频的三个,不该藏在抽屉里 */}
        <nav className="pnav">
          <button onClick={() => sendKey(4)} aria-label="返回">◁</button>
          <button onClick={() => sendKey(3)} aria-label="主页">○</button>
          <button onClick={() => sendKey(187)} aria-label="多任务">▢</button>
          <button className="pmore" onClick={() => setSheet(true)} aria-label="更多操作">⋯</button>
        </nav>

        <Drawer
          opened={sheet}
          onClose={() => setSheet(false)}
          position="bottom"
          size="85%"
          title={d ? d.name || d.id : openId}
          zIndex={70}
          overlayProps={{ opacity: 0.35 }}
          styles={{ body: { padding: 8, height: 'calc(100% - 60px)', overflowY: 'auto' } }}
        >
          <Tabs defaultValue="ops" keepMounted={false}>
            <Tabs.List grow>
              <Tabs.Tab value="ops">🎛 操控</Tabs.Tab>
              <Tabs.Tab value="log">📄 日志</Tabs.Tab>
            </Tabs.List>
            <Tabs.Panel value="ops" pt={8}>
              {taskCard}
              <OpsPanel screenRef={screenRef} yoloOverlayRef={yoloOverlayRef} isMobile />
            </Tabs.Panel>
            <Tabs.Panel value="log" pt={8}>
              <div className="devloglist" ref={mobLogRef} style={{ maxHeight: '60vh' }}>
                {devLogs.length === 0 && <div className="empty2">该设备暂无动作日志</div>}
                {devLogs.slice(-80).map((e, i) => (
                  <LogLine key={i} e={e} />
                ))}
              </div>
            </Tabs.Panel>
          </Tabs>
        </Drawer>
      </div>
    )
  }

  // ===================== 桌面:三栏 =====================
  return (
    <div
      className="overlay"
      onMouseUp={(e) => {
        if (pressing.current) { pressing.current = false; mouse(1, e) }
      }}
    >
      <div className="detail" onClick={(e) => e.stopPropagation()}>
        <div className="devlog">
          <div className="dlbar">
            <span>📄 本机日志</span>
            <label className="chk" style={{ marginLeft: 8 }}>
              <input type="checkbox" checked={showDevLog} onChange={(e) => toggleDevLog(e.target.checked)} />
              显示
            </label>
            <span className="spacer" />
          </div>
          {showDevLog && (
            <div className="devloglist" ref={devLogRef}>
              {devLogs.length === 0 && <div className="empty2">该设备暂无动作日志</div>}
              {devLogs.slice(-15).map((e, i) => (
                <LogLine key={i} e={e} />
              ))}
            </div>
          )}
        </div>

        <div className="screenwrap">
          <div className="bar">
            <span className="title">{d ? d.name || d.id : openId}</span>
            <span className="hint" dangerouslySetInnerHTML={{ __html: hint }} />
            <Button size="xs" variant="default" onClick={() => openDetail(null)}>关闭</Button>
          </div>
          {d && (
            <div className="devinfo">
              <span className={'cbadge ' + connMeta(d.conn).cls} title={connMeta(d.conn).title}>🔌 {connMeta(d.conn).label}</span>
              {d.addr && <span className="kv">地址 <span className="ip">{d.addr}</span></span>}
              <span className="kv">🔋 <b>{d.battery ? d.battery + '%' : '--'}</b></span>
              <span className="kv">📐 <b>{d.w}×{d.h}</b></span>
              {d.model && <span className="kv">📱 <b>{d.model}</b></span>}
              {d.androidVer && <span className="kv">Android <b>{d.androidVer}</b></span>}
              {d.fgApp && <span className="kv">前台 <b>{d.fgApp}</b></span>}
              <span className="kv">ID <span className="ip">{d.id}</span></span>
            </div>
          )}
          <div className="screenstage">
            {canvasEl}
            <canvas id="yoloOverlay" ref={yoloOverlayRef} />
          </div>
        </div>

        <div>
          {taskCard}
          <OpsPanel screenRef={screenRef} yoloOverlayRef={yoloOverlayRef} isMobile={isMobile} />
        </div>
      </div>
    </div>
  )
}
