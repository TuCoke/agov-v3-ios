import { useEffect, useRef, useState } from 'react'
import { Button, Drawer, Tabs } from '@mantine/core'
import { getCurrentWindow } from '@tauri-apps/api/window'
import { useMediaQuery } from '@mantine/hooks'
import { connMeta, inTauri, targets, TASK_META, taskOf, usePerm, useStore } from '../store'
import { useH264 } from '../useH264'
import { OpsPanel } from './OpsPanel'
import { FileManager } from './FileManager'
import { LogLine } from './LogLine'
import { VideoSettings } from './VideoSettings'
import { DeviceEdit } from './DeviceEdit'
import { DeviceRemove } from './DeviceRemove'
import { ChatPanel } from './ChatPanel'
import type { ChatMsg } from '../store'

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
// unlockOrientation 解除横屏锁定并退出全屏。
//
// 三处都要用它:画面转回竖屏、离开详情、以及将来的手动开关 —— 少调一处的后果是
// 页面卡在横屏,竖画面塞进横窗口,左右两条大黑边(正是我们要解决的问题的镜像)。
// 全程 try/catch + 可选链:orientation.lock/unlock 在 iOS Safari 不存在。
function unlockOrientation() {
  try { (screen.orientation as any)?.unlock?.() } catch { /* 不支持就算了 */ }
  if (document.fullscreenElement) void document.exitFullscreen?.()
}

// lastChatLine 取"AI 现在在干什么"的一句话,给手机端收起状态的那一行用。
//
// 从后往前找第一条有内容的:AI 气泡优先(带上第几步),没有就退到系统提示
// (失败/接管/完成)。找不到返回空串,让调用方显示引导文案。
function lastChatLine(list?: ChatMsg[]): string {
  if (!list?.length) return ''
  for (let i = list.length - 1; i >= 0; i--) {
    const m = list[i]
    if (m.role === 'ai') {
      const body = m.text || (m.acts || [])[0] || ''
      if (body) return (m.step ? `第 ${m.step} 步 · ` : '') + body
    }
    if (m.role === 'sys' && m.text) return m.text
    if (m.role === 'user' && m.text) return '已下发:' + m.text
  }
  return ''
}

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
  // 手机端的对话面板【在布局里占位】,不是抽屉。
  //
  // 【为什么不用抽屉】Mantine 的 Drawer 是 portal 到 body 的浮层,它把画面【盖住】——
  // 而人要的是"一边看画面、一边看 AI 走到哪一步"。浮层做不到这件事,
  // 只有让对话成为 .pstage 的一个 flex 子节点,画面(.pvideo 是 flex:1)才会
  // 自动让出空间,两者同屏。
  //
  // 两档:收起 = 一行"最新一步"(画面几乎满屏)/ 展开 = 46vh(上半画面、下半对话)。
  const [chatOpen, setChatOpen] = useState(false)
  const chats = useStore((s) => (s.openId ? s.chats[s.openId] : undefined))
  const brainSt = useStore((s) => (s.openId ? s.brainState[s.openId] : undefined))
  const [vidCfg, setVidCfg] = useState(false) // 连接设置弹窗(投屏码率)
  const [fileMgr, setFileMgr] = useState(false) // 双栏文件管理(走 adb,仅桌面客户端)
  const [pinned, setPinned] = useState(false) // 窗口置顶(Tauri always-on-top)
  const [edit, setEdit] = useState(false) // 档案弹窗(备注名/分组)
  const [removing, setRemoving] = useState(false) // 移除确认
  const canEdit = usePerm('device:edit')
  const canRemove = usePerm('device:remove')
  const stageRef = useRef<HTMLDivElement>(null)
  const screenRef = useRef<HTMLCanvasElement>(null)
  const yoloOverlayRef = useRef<HTMLCanvasElement>(null)
  const devLogRef = useRef<HTMLDivElement>(null)
  const mobLogRef = useRef<HTMLDivElement>(null)
  const pressing = useRef(false)
  const { feed, reset, hint, frame } = useH264(screenRef)
  const curAddr = useStore((s) => s.devices.find((x) => x.id === s.openId)?.addr)

  useEffect(() => {
    if (!openId) return
    reset()
    setVideoSink(feed)
    return () => setVideoSink(null)
  }, [openId, curAddr, feed, reset, setVideoSink])

  // 手机端:画面是横的、而窗口是竖的 → 把页面转横,让画面撑满。
  //
  // 为什么只能这么做:canvas 是 `width:auto; max-width:100%` 等比缩放,横画面在竖窗口里
  // 受【宽度】限制 —— 412 宽的窗口放 720×324 的画面,只能显示成 412×185,占容器高度两成,
  // 上下全是黑。改 max-height、隐藏底部键条、调 flex 都没用(瓶颈在宽不在高),
  // 唯一有效的是让容器本身变横:915×412 的窗口正好把这张画面撑满。
  //
  // 【不转画面、只转容器】是有意的:坐标链路(relXY → 归一化 → agent 按 CurrentSize 还原)
  // 现在是对的,桌面和手机都验证过横屏点击正常。转画面就得给坐标加逆变换,
  // 把一条已验证的链路重新变成未验证的,不值得。
  //
  // 判据是"画面横 && 窗口竖"而不是只看画面:桌面端窗口本来就宽,这条自然不成立,
  // 于是同一段代码在桌面上不会误触发,不用另外判断是不是移动端。
  const [rotateTip, setRotateTip] = useState('')
  useEffect(() => {
    if (!isMobile || !frame) return
    const videoLandscape = frame.w > frame.h
    const windowPortrait = window.innerHeight > window.innerWidth

    // 画面回到竖屏 → 必须【解锁】,不能只是不管。
    //
    // 锁了横屏之后,一旦设备转回竖屏(退出游戏/回桌面),页面还卡在横屏,
    // 竖画面塞进横窗口 —— 又变成左右两条大黑边,和当初要解决的问题镜像对称。
    // 之前这里只 return,就是这个 bug。
    if (!videoLandscape) {
      unlockOrientation()
      setRotateTip('')
      return
    }
    // 画面是横的、窗口也已经是横的(用户自己转了手机,或上一轮已锁好)→ 什么都不用做
    if (!windowPortrait) { setRotateTip(''); return }

    const stage = stageRef.current
    const lock = (screen.orientation as any)?.lock
    // orientation.lock 要求先进全屏(Chrome),而 iOS Safari 压根没实装它 ——
    // 所以这里必须能优雅失败:锁不上就退成一句提示,让人自己把手机横过来。
    Promise.resolve(stage?.requestFullscreen?.())
      .then(() => (lock ? lock.call(screen.orientation, 'landscape') : Promise.reject()))
      .then(() => setRotateTip(''))
      .catch(() => setRotateTip('横屏画面 · 把手机横过来看'))
  }, [isMobile, frame])

  // 离开详情时解锁并退出全屏,别把用户卡在横屏里。
  useEffect(() => () => { unlockOrientation() }, [])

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
  //
  // 收原生 TouchEvent 而不是 React.TouchEvent —— 这个 handler 由下面的 useEffect
  // 用 addEventListener 亲手绑,不走 React 的合成事件(原因见那里)。两者的
  // touches/changedTouches/preventDefault 接口一致,函数体不用变。
  const touchEv = (action: number, e: TouchEvent) => {
    e.preventDefault()
    const t = action === 1 ? e.changedTouches[0] : e.touches[0]
    if (!t) return
    const p = relXY(t.clientX, t.clientY); emit(action, p.x, p.y)
  }

  // 触摸事件必须【原生绑定】并显式 passive:false。
  //
  // React 把 onTouchStart/onTouchMove 注册成 passive listener(浏览器为滚动性能
  // 默认假设你不会拦默认行为),在里面调 preventDefault 是【无效】的,控制台会报
  //   Unable to preventDefault inside passive event listener invocation
  // —— 也就是那句"防页面滚动/缩放抢手势"的注释一直没有兑现:手指在画面上滑动时,
  // 浏览器会同时把它当成页面手势(滚动/缩放/下拉刷新),和设备控制打架。
  // CSS 的 touch-action:none 挡住了大部分,但那是另一层保险,不能替代这里。
  //
  // handler 走 ref:它依赖 relXY/emit/targets,每次渲染都是新函数;若直接进依赖数组
  // 会导致每渲染一次就解绑重绑一轮,手势中途换 listener 容易丢事件。
  const touchRef = useRef(touchEv)
  touchRef.current = touchEv
  useEffect(() => {
    const el = screenRef.current
    if (!el) return
    const opt: AddEventListenerOptions = { passive: false }
    const onStart = (e: TouchEvent) => touchRef.current(0, e)
    const onMove = (e: TouchEvent) => touchRef.current(2, e)
    const onEnd = (e: TouchEvent) => touchRef.current(1, e)
    el.addEventListener('touchstart', onStart, opt)
    el.addEventListener('touchmove', onMove, opt)
    el.addEventListener('touchend', onEnd, opt)
    el.addEventListener('touchcancel', onEnd, opt)
    return () => {
      el.removeEventListener('touchstart', onStart)
      el.removeEventListener('touchmove', onMove)
      el.removeEventListener('touchend', onEnd)
      el.removeEventListener('touchcancel', onEnd)
    }
    // isMobile 要进依赖:canvas 在手机端(.pstage)和桌面端(.pvideo)是两处渲染,
    // 切换时 screenRef 指向新的 DOM 节点,不重绑就会绑在已经卸载的那个上。
  }, [isMobile, openId])
  const sendKey = (k: number) => targets().forEach((id) => send({ type: 'cmd', deviceId: id, cmd: { cmd: 'key', key: k } }))

  // 窗口置顶:客户端壳里让这台的操控窗常在最前(盯一台时省得被别的窗口盖住)。
  const togglePin = () => {
    const next = !pinned
    setPinned(next)
    try { void getCurrentWindow().setAlwaysOnTop(next) } catch { /* 不在 Tauri 里就算了 */ }
  }
  // 上一台 / 下一台:在设备列表里循环切,不用退出详情再点另一台。
  const cycleDevice = (dir: number) => {
    if (!openId || devices.length < 2) return
    const i = devices.findIndex((x) => x.id === openId)
    if (i < 0) return
    const n = devices.length
    openDetail(devices[(((i + dir) % n) + n) % n].id)
  }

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
      // 触摸事件【不在这里绑】:React 的合成事件是 passive 的,preventDefault 不生效。
      // 见上面那个用 addEventListener(passive:false) 的 useEffect。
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
          {/* 设备从列表里消失了(掉线,或者被"切换连接方式"切到了另一个服务端)。
              【必须明说】否则画面就一直卡在"连接视频…",人会以为是投屏坏了 ——
              切换连接方式之后最常见的困惑就是这个。 */}
          {!d && (
            <div className="phint">
              这台设备当前不在本服务端(掉线,或已切到别的连接方式/服务端)—— 画面不可用
            </div>
          )}
          {d && hint && <div className="phint" dangerouslySetInnerHTML={{ __html: hint }} />}
          {/* 锁不上横屏时的兜底(iOS Safari 没实装 orientation.lock)。只在没有其它提示时显示,
              免得和"连接视频…"这类挤在一起。 */}
          {!hint && rotateTip && <div className="phint">{rotateTip}</div>}
        </div>

        {/* AI 对话:【在布局里占位】,收起时一行、展开时 46vh。
            画面(.pvideo 是 flex:1)会自动让出空间 —— 这才是"既看画面又看步骤"。
            用抽屉做不到:那是浮层,只会把画面盖住。 */}
        <div className={'pchat' + (chatOpen ? ' open' : '')}>
          <button className="pchat-bar" onClick={() => setChatOpen(!chatOpen)}>
            <span className={'gdot ' + (brainSt || 'idle')} />
            {/* 收起状态下这一行就是"AI 现在在干什么"—— 它是画面之外唯一需要一直看到的信息 */}
            <span className="pchat-last">{lastChatLine(chats) || '🧠 说一句话,让它自己在这台手机上做'}</span>
            <span className="pchat-caret">{chatOpen ? '收起 ▾' : '展开 ▴'}</span>
          </button>
          {chatOpen && openId && <ChatPanel deviceId={openId} />}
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
          {/* 【对话不在这个抽屉里】—— 它是上面那个占位面板。抽屉只放"看完就关"的东西:
              操控面板和原始日志。对话要和画面同屏,放进浮层就等于盖住画面。 */}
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
      {/* 桌面三栏:画面 | AI 会话 | 操控。
          【会话放中间、紧贴画面】人一边看画面一边跟它说话,这两样必须挨着;
          原来左边那一整栏「本机日志」被挤到会话下面的折叠条里 ——
          AI 的思考和动作现在都在会话里了,原始日志退回成"排查时才看"的东西。 */}
      <div className="detail" onClick={(e) => e.stopPropagation()}>
        <div className="screenwrap">
          <div className="bar">
            <span className="title">{d ? d.name || d.id : openId}</span>
            <span className="hint" dangerouslySetInnerHTML={{ __html: hint }} />
            {/* 连接设置:画面卡的时候第一件想干的事就是降码率,所以放在画面标题栏上,
                不藏进右侧操作面板 */}
            <Button size="xs" variant="default" onClick={() => setVidCfg(true)}>⚙ 连接设置</Button>
            {/* 文件管理 / 档案 / 移除 都挪到右侧竖排图标条(rail)里了,标题栏只留最高频的连接设置 + 关闭。 */}
            <Button size="xs" variant="default" onClick={() => openDetail(null)}>关闭</Button>
          </div>
          {vidCfg && openId && <VideoSettings deviceId={openId} onClose={() => setVidCfg(false)} />}
          {fileMgr && openId && <FileManager deviceId={openId} onClose={() => setFileMgr(false)} />}
          {edit && d && <DeviceEdit dev={d} onClose={() => setEdit(false)} />}
          {/* 移除成功就把详情一起关掉:这台设备已经不在列表里了,
              留着投屏窗口在那儿只会一直"连接中",看着像坏了。 */}
          {removing && d && (
            <DeviceRemove devs={[d]} onClose={() => setRemoving(false)} onDone={() => openDetail(null)} />
          )}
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
          {/* 同上:设备不在本服务端时把原因写出来,别让画面一直转"连接视频…" */}
          {!d && (
            <div className="form-warn" style={{ margin: '4px 0' }}>
              这台设备当前不在本服务端(掉线,或已切到别的连接方式/服务端)—— 画面不可用
            </div>
          )}
          <div className="screenstage">
            {canvasEl}
            <canvas id="yoloOverlay" ref={yoloOverlayRef} />
          </div>
        </div>

        {/* 操控图标条【紧贴设备画面右侧】(仿艾琳);对话挪到最右。
            原来那条又长又杂的宽面板收成 56px 图标 + 弹层。
            设备级动作(置顶/文件/上下台/档案移除)按权限传回调进去,没权限就不显示对应图标。 */}
        <OpsPanel
          variant="rail"
          screenRef={screenRef}
          yoloOverlayRef={yoloOverlayRef}
          pinned={pinned}
          onPinToggle={inTauri() ? togglePin : undefined}
          onOpenFiles={inTauri() ? () => setFileMgr(true) : undefined}
          onPrev={devices.length > 1 ? () => cycleDevice(-1) : undefined}
          onNext={devices.length > 1 ? () => cycleDevice(1) : undefined}
          onEdit={canEdit ? () => setEdit(true) : undefined}
          onRemove={canRemove ? () => setRemoving(true) : undefined}
        />

        {/* 右栏:任务卡 + AI 会话 + 折叠起来的本机日志(挪到最右,贴着窗口右边)。 */}
        <div className="midcol">
          {taskCard}
          {openId && <ChatPanel deviceId={openId} />}
          <div className="devlog">
            <div className="dlbar" onClick={() => toggleDevLog(!showDevLog)} style={{ cursor: 'pointer' }}>
              <span>📄 本机日志</span>
              <span className="dim" style={{ fontSize: 11 }}>{showDevLog ? '收起' : `展开(${devLogs.length})`}</span>
              <span className="spacer" />
            </div>
            {showDevLog && (
              <div className="devloglist" ref={devLogRef}>
                {devLogs.length === 0 && <div className="empty2">该设备暂无动作日志</div>}
                {devLogs.slice(-40).map((e, i) => (
                  <LogLine key={i} e={e} />
                ))}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
