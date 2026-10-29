import { useEffect, useRef, useState } from 'react'
import { invoke } from '@tauri-apps/api/core'
import { listen } from '@tauri-apps/api/event'
import { useStore, usePerm, serverLabel } from '../../app/store'

// 装机(烧录)页 —— 只在客户端壳里出现,网页版没有(浏览器里没有 adb)。
//
// 【不再单独登录一次】。进到这一页时人已经登录控制台了,再问一遍账号密码
// 纯属折腾 —— 直接用当前身份,顶上显示"要装进哪个账号",看一眼就知道对不对。
//
// 卡用【当前账号名下的那张】,它的名额决定能装几台 —— 这是"一张卡 = N 台设备"
// 的本意。装的时候自动取回明文烧进去,用户全程不碰那串 32 位十六进制。
//
// 类名统一带 fl- 前缀:这一页和控制台共用一张样式表,不加前缀会和
// .log / .actions / .opt 这些通用名字撞上。

/// 这台设备【现在】装成什么样。纯展示 —— 让人在装之前就知道
/// "这台是不是已经装过了、装的哪一版",而不是装完才发现白装一遍。
type Installed = { apk: boolean; apkVersion: string; kernel: boolean; kernelVersion: string; running: boolean }
type Device = {
  serial: string; state: string; model: string
  abi: string; kernelAbi: string
  /// 设备自己的序列号。adb 那个 serial 是【通道名】,同一台机器可以有两条通道
  /// (emulator-5554 和 127.0.0.1:5555)—— 去重看这个。
  hwSerial: string
  supported: boolean
}
type Probe = { ready: boolean; root: string; missing: string[]; abis: string[]; lanIp: string }
type Progress = { serial: string; step: number; total: number; text: string; level: 'info' | 'ok' | 'warn' | 'err' }
/// 一台设备这一轮装成什么样了。多台时全靠它把状态摊开给人看。
type Job = { serial: string; model: string; state: 'wait' | 'doing' | 'ok' | 'pending' | 'fail'; msg: string }
type Card = { id: string; label: string; status: string; maxDevices: number; usedSlots: number; hasSecret: boolean }

const UNLIMITED = 999
const isUnlimited = (n: number) => n <= 0 || n >= UNLIMITED
const freeSlots = (c: Card) => (isUnlimited(c.maxDevices) ? Infinity : c.maxDevices - c.usedSlots)

export function Flash() {
  const me = useStore((s) => s.me)
  const settings = useStore((s) => s.settings)
  const view = useStore((s) => s.view)
  const setView = useStore((s) => s.setView)
  const canIssue = usePerm('token:issue')

  const [probe, setProbe] = useState<Probe | null>(null)
  const [step, setStep] = useState(1)
  const [devices, setDevices] = useState<Device[]>([])
  // 【多选】。一次插好几台再一起装,比插一台点一次、装完拔掉换下一台省太多事 ——
  // 而批量正是这个产品的常态(几十台手机)。
  const [picked, setPicked] = useState<Set<string>>(new Set())
  const [installing, setInstalling] = useState(false)
  const [lines, setLines] = useState<Progress[]>([])
  const [jobs, setJobs] = useState<Job[]>([])
  const [usbBlocked, setUsbBlocked] = useState('')   // 卡在 USB 安装的那台的序列号
  const [scanning, setScanning] = useState(false)    // 手动刷新/重连 adb 进行中
  // 每台设备当前装成什么样。按 adb 通道名存。
  const [status, setStatus] = useState<Record<string, Installed>>({})
  const [err, setErr] = useState('')
  // 【用当前账号名下的卡,不是每台手机发一张】。
  //
  // 一张卡 = N 台设备的接入授权,这是卡本来的定义 —— 卖出去的就是那个 N。
  // 之前我做成"装一台发一张名额 1 的卡",结果是卡密列表按手机数量疯长,
  // 而"这张卡还能装几台"这件事彻底失去意义。
  const [cards, setCards] = useState<Card[] | null>(null)
  const [cardId, setCardId] = useState('')
  // 操作员看不到卡密页(没有 token:view),只能让管理员发一张给他粘进来
  const [pasted, setPasted] = useState('')
  // 只推内核(不装 App)。给没开「USB 安装(安全设置)」的手机用 ——
  // 装 App 那步会被 MIUI 拦,而内核的地址/卡密走命令行、和 App 无关,跳过照样连上。
  // 代价:没有 App 的开机自启/停止勾选/日志界面。
  const [kernelOnly, setKernelOnly] = useState(false)
  const logRef = useRef<HTMLDivElement>(null)
  // 上一轮见过哪些设备 —— 用来判断"这台是新插上来的"(新的默认勾上)
  const seen = useRef<Set<string>>(new Set())

  // 装到哪台服务器 = 控制台当前连的那台。两者【必须一致】——
  // 不一致的话手机会装进另一个地方,而设备页里死活看不到它。
  //
  // 【不能写 location.host 兜底】:客户端壳里那是 tauri.localhost(app 自己的来源),
  // 真烧进手机的话,手机会去连一个根本不存在的地址。serverLabel 走的是
  // 和 WebSocket 同一套推导,连的是哪儿、烧的就是哪儿。
  const server = serverLabel(settings)

  useEffect(() => {
    invoke<Probe>('flash_probe').then(setProbe).catch((e) => setErr(String(e)))
    const un = listen<Progress>('install:progress', (e) => setLines((l) => [...l, e.payload]))
    return () => { void un.then((f) => f()) }
  }, [])

  // 拉当前账号名下的卡。装完要重拉一次 —— 名额少了一个,界面得跟上。
  const loadCards = () =>
    fetch('/api/tokens')
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error(String(r.status)))))
      .then((d: Card[]) => {
        const usable = (d || []).filter((c) => c.status === 'active')
        setCards(usable)
        // 默认挑【明文取得回来、而且还有名额】的第一张。
        //
        // 【hasSecret 必须一起看】:加密存储上线之前发的卡从没存过明文,
        // 装机时取不回来。不在这里过滤的话,会默认选中一张取不出来的卡,
        // 然后【装到一半才报错】—— 而那时 APK 可能已经装上去了,收不回来。
        setCardId((prev) => {
          if (prev && usable.some((c) => c.id === prev)) return prev
          const ok = usable.filter((c) => c.hasSecret && freeSlots(c) > 0)
          return (ok[0] || usable.find((c) => c.hasSecret) || usable[0])?.id || ''
        })
      })
      .catch(() => setCards([]))   // 403 = 操作员看不到卡密页,走粘贴那条路

  useEffect(() => { void loadCards() }, [])

  useEffect(() => { logRef.current?.scrollTo(0, 1e6) }, [lines])

  // 插着的手机每 2 秒刷一次。让人"插上就看见",而不是先点一下刷新按钮才知道插没插好。
  //
  // 【切到别的页面就停】。这一页现在切走时只是隐藏、不卸载(见 App.tsx),
  // 不判可见性的话它会一直在后台调 adb —— 白耗,而且装机正忙时还去抢 adb。
  useEffect(() => {
    if (step !== 1 || view !== 'flash') return
    let alive = true
    const tick = () => invoke<Device[]>('flash_devices').then((d) => {
      if (!alive) return
      setDevices(d)
      // 新插上来的可安装设备【默认勾上】,拔掉的自动去掉 ——
      // 批量场景就是"一台台插",每插一台还要手点一下太笨。
      setPicked((prev) => {
        const alive = new Set(d.filter((x) => x.supported).map((x) => x.serial))
        const next = new Set([...prev].filter((s) => alive.has(s)))
        for (const s of alive) if (!seen.current.has(s)) next.add(s)
        seen.current = alive
        return next
      })
    }).catch(() => {})
    tick()
    const t = setInterval(tick, 2000)
    return () => { alive = false; clearInterval(t) }
  }, [step, view])

  // 设备的"已装成什么样"单独取一次。
  //
  // 【不放进每 2 秒的轮询】:查它要跑 dumpsys,几百毫秒起步,轮询里干这个
  // 等于持续占着 adb —— 而装机正忙时抢 adb 会拖慢推文件。
  useEffect(() => {
    for (const d of devices) {
      if (d.state !== 'device' || status[d.serial]) continue
      invoke<Installed>('flash_status', { serial: d.serial })
        .then((s) => setStatus((m) => ({ ...m, [d.serial]: s })))
        .catch(() => {})
    }
  }, [devices])

  // 手动刷新。deep=true 时先把 adb 重启一遍再扫模拟器端口(慢一点,但能救回来)。
  const refresh = async (deep = false) => {
    setScanning(true); setErr('')
    try {
      const d = await invoke<Device[]>(deep ? 'flash_rescan' : 'flash_devices')
      setDevices(d)
      const ok = new Set(d.filter((x) => x.supported).map((x) => x.serial))
      setPicked((prev) => {
        const next = new Set([...prev].filter((s) => ok.has(s)))
        for (const s of ok) if (!seen.current.has(s)) next.add(s)
        seen.current = ok
        return next
      })
      if (d.length === 0) {
        setErr(deep
          ? '还是没找到设备。手机确认打开了 USB 调试;模拟器请确认已经启动完(开机中连不上)。'
          : '没找到设备 —— 试试右边的「重连 adb」。')
      }
    } catch (e) { setErr(String(e)) } finally { setScanning(false) }
  }

  const patch = (serial: string, p: Partial<Job>) =>
    setJobs((js) => js.map((j) => (j.serial === serial ? { ...j, ...p } : j)))

  /// 装一批。
  ///
  /// 【串行,不并行】。adb 推 40MB 文件,几台一起抢 USB 带宽只会更慢;
  /// 更要紧的是一台失败不能拖累其他台 —— 串行 + 每台单独 try,
  /// 失败的那台标红继续下一台,最后汇总。
  const runBatch = async (serials: string[], retryAfterUsbInstall = false) => {
    setInstalling(true); setErr(''); setUsbBlocked('')
    setStep(2)

    // 卡密取一次就够,一批共用
    let token = pasted.trim()
    if (!token) {
      const r = await fetch('/api/tokens/reveal?id=' + encodeURIComponent(cardId))
      if (!r.ok) { setErr((await r.text()).trim() || `取卡密失败(${r.status})`); setInstalling(false); return }
      token = (await r.json()).token || ''
      if (!token) { setErr('服务端没有返回卡密'); setInstalling(false); return }
    }

    for (const serial of serials) {
      patch(serial, { state: 'doing', msg: '' })
      try {
        const out = await invoke<string>('flash_install', { serial, server, token, retryAfterUsbInstall, kernelOnly })
        patch(serial, {
          state: out === 'online' ? 'ok' : 'pending',
          msg: out === 'online' ? '已上线' : '装完了,还没看到它上线',
        })
      } catch (e) {
        const msg = String(e)
        if (msg.includes('USB_INSTALL_BLOCKED')) {
          // 这台要人去手机上开「USB 安装」。停在这儿等,别把后面的也白装一遍
          patch(serial, { state: 'fail', msg: '手机拦下了 USB 安装,需要在手机上打开开关' })
          setUsbBlocked(serial)
        } else {
          patch(serial, { state: 'fail', msg })
        }
      }
    }
    setInstalling(false)
    setStep(3)
    void loadCards()   // 名额少了几个,刷新显示
  }

  // 装机进行中的话,侧栏那一项要挂个数字 —— 切到别的页面也得知道它还在跑,
  // 否则人会以为停了,回头又点一次装同一台。
  useEffect(() => {
    useStore.setState({ flashing: installing ? jobs.filter((j) => j.state === 'wait' || j.state === 'doing').length : 0 })
  }, [installing, jobs])

  /// 装之前先问服务端"这几台归谁"。
  ///
  /// 【必须在推 agent 之前问】。设备一旦登记就绑死租户,别人的机器直接装的话,
  /// agent 连上来会被拒(EnsureDevice 的"别人的设备抢不走"),
  /// 而那时 APK 和内核已经推进手机了 —— 白装一遍还留下一堆东西。
  ///
  /// 问的是【设备自己的序列号】(hwSerial),因为 agent 注册时用的就是它,
  /// 不是 adb 的通道名。
  const claimAll = async (list: Device[]): Promise<boolean> => {
    const busy: { dev: Device; owner: string }[] = []
    for (const d of list) {
      const key = d.hwSerial || d.serial
      const r = await fetch('/api/devices/claim?id=' + encodeURIComponent(key))
      if (!r.ok) {
        setErr((await r.text()).trim() || `确认设备归属失败(${r.status})`)
        return false
      }
      const j = await r.json()
      if (j.reinstallRequired) {
        const restored = await fetch('/api/devices/claim?id=' + encodeURIComponent(key), { method: 'POST' })
        if (!restored.ok) { setErr((await restored.text()).trim() || '恢复安装资格失败'); return false }
      }
      if (!j.ok) busy.push({ dev: d, owner: '其他租户（平台管理范围）' })
    }
    if (!busy.length) return true

    const names = busy.map((b) => `  ${b.dev.model || b.dev.serial} —— 当前属于「${b.owner}」`).join('\n')
    if (!confirm(
      `下面 ${busy.length} 台已经登记在别人名下：\n\n${names}\n\n` +
      `继续会把它们【转到你名下】：原主人会立刻失去这些设备，他的卡名额同时释放。\n` +
      `这一步会记进操作日志。要继续吗？`
    )) return false

    for (const b of busy) {
      const key = b.dev.hwSerial || b.dev.serial
      const r = await fetch('/api/devices/claim?force=1&id=' + encodeURIComponent(key), { method: 'POST' })
      if (!r.ok) { setErr((await r.text()).trim() || '接管失败'); return false }
    }
    return true
  }

  const doInstall = async () => {
    const list = devices.filter((d) => picked.has(d.serial) && d.supported)
    setErr('')
    if (!(await claimAll(list))) return
    setLines([])
    setJobs(list.map((d) => ({ serial: d.serial, model: d.model || d.serial, state: 'wait', msg: '' })))
    void runBatch(list.map((d) => d.serial))
  }

  const card = cards?.find((c) => c.id === cardId)
  const n = devices.filter((d) => picked.has(d.serial) && d.supported).length
  // 【名额要按"选了几台"算,不是"还有没有位"】。
  // 选了 3 台但只剩 2 个位,前两台装上、第三台白装 —— 而 APK 已经进手机了,
  // 收不回来。宁可按钮点不动,也不要装到一半才失败。
  const notEnough = !!card && !pasted.trim() && freeSlots(card) < n
  const canFlash = n > 0 && (pasted.trim()
    ? true
    : !!card && card.hasSecret && !notEnough)

  // 这一批的进度汇总
  const okCount = jobs.filter((j) => j.state === 'ok' || j.state === 'pending').length
  const failCount = jobs.filter((j) => j.state === 'fail').length
  const done = jobs.filter((j) => j.state !== 'wait' && j.state !== 'doing').length
  const cur = jobs.find((j) => j.state === 'doing')?.serial || ''

  if (err && !probe) return <div className="fl-wrap"><p className="fl-err">{err}</p></div>
  if (!probe) return <div className="fl-wrap"><p className="fl-sub">正在检查安装包…</p></div>

  if (!probe.ready) {
    return (
      <div className="fl-wrap">
        <h1 className="fl-h1">安装包不完整</h1>
        <p className="fl-sub">缺了下面这些东西,装不了:</p>
        <ul className="fl-missing">{probe.missing.map((m, i) => <li key={i}>{m}</li>)}</ul>
        <p className="fl-hint">
          请把发给你的压缩包<b>整个解压</b>后再运行,不要只把这个程序拷出来。
          {probe.root && <><br />当前找的位置:<code>{probe.root}</code></>}
        </p>
      </div>
    )
  }

  return (
    <div className="fl-wrap">
      {/* 【顶上必须写清楚装进谁的账号】。踩过一次:手机装进了 A 账号、
          控制台登着 B 账号,两边都显示"成功",而设备死活不出现。 */}
      <div className="fl-who">
        <span>手机将装入</span>
        <b>{me?.username || me?.name || '(未登录)'}</b>
        {me?.roleName && <span className="fl-role">{me.roleName}</span>}
        <span className="fl-dim">·  服务端 {serverLabel(settings)}</span>
      </div>

      <Steps now={step} />

      {step === 1 && (
        <section>
          <div className="fl-head">
            <div>
              <h1 className="fl-h1">插上手机</h1>
              <p className="fl-sub">用数据线连到这台电脑。插上后这里会自动出现（每 2 秒自动刷新）。</p>
            </div>
            <div className="fl-headbtns">
              <button className="fl-btn" disabled={scanning} onClick={() => void refresh()}>
                {scanning ? '刷新中…' : '刷新'}
              </button>
              {/* 【比刷新更重的一档】。自动轮询和"刷新"都只是重新列一遍,
                  解决不了两种常见情况:adb server 被别的程序(模拟器自带的)踢掉了、
                  以及模拟器根本不走 USB —— 必须 connect 到它的端口才看得见。 */}
              <button className="fl-btn" disabled={scanning} onClick={() => void refresh(true)}>
                找不到？重连 adb
              </button>
            </div>
          </div>

          {devices.length === 0 && (
            <div className="fl-waiting">
              <div className="fl-spin" />
              <div>
                <b>正在等手机…</b>
                <ol>
                  <li>数据线插好（有些线只能充电,换一根试试）</li>
                  <li>手机上打开「USB 调试」:设置 → 关于本机 → 连点「版本号」7 次 → 返回 → 开发者选项 → USB 调试</li>
                </ol>
              </div>
            </div>
          )}

          {devices.filter((d) => d.supported).length > 1 && (
            <div className="fl-selall">
              <label className="fl-chk">
                <input
                  type="checkbox"
                  checked={n > 0 && n === devices.filter((d) => d.supported).length}
                  onChange={(e) => setPicked(e.target.checked
                    ? new Set(devices.filter((d) => d.supported).map((d) => d.serial))
                    : new Set())}
                />
                全选
              </label>
              <span className="fl-dim">已选 {n} 台</span>
            </div>
          )}

          {devices.map((d) => (
            <label
              key={d.serial}
              className={'fl-opt ' + (picked.has(d.serial) ? 'on' : '') + (d.supported ? '' : ' dis')}
              onClick={() => d.supported && setPicked((p) => {
                const n = new Set(p)
                n.has(d.serial) ? n.delete(d.serial) : n.add(d.serial)
                return n
              })}
            >
              <input type="checkbox" checked={picked.has(d.serial)} readOnly disabled={!d.supported} />
              <div>
                <b>{d.model || d.serial}</b><code>{d.serial}</code>
                {d.state === 'unauthorized' && (
                  <span className="fl-warn2">请看手机屏幕:弹出了「允许 USB 调试吗?」—— 勾「一律允许」再点「允许」</span>
                )}
                {d.state === 'offline' && <span className="fl-warn2">连接异常,请把数据线拔下来重新插一次</span>}
                {d.state === 'device' && !d.supported && (
                  <span className="fl-warn2">这个包里没有 {d.abi} 架构的内核,请找发给你的人要完整版</span>
                )}
                {/* 用的内核架构和设备主 ABI 不同时才写出来(x86_64 的机器用 x86 内核),
                    免得让人以为装错了东西 */}
                {d.supported && (
                  <span>
                    {d.abi}
                    {d.kernelAbi && d.kernelAbi !== d.abi ? `（用 ${d.kernelAbi} 内核）` : ''}
                    {' · 可以安装'}
                  </span>
                )}
                {/* 【装之前就告诉人这台的现状】。不然只能装完对着结果猜"刚才那台
                    是不是本来就装好了" —— 而重装一遍是几十秒 + 一次 APK 覆盖安装。 */}
                {d.supported && status[d.serial] && (
                  <span className="fl-inst">
                    {status[d.serial].apk || status[d.serial].kernel ? (
                      <>
                        <b className={status[d.serial].running ? 'ok' : 'warn'}>
                          {status[d.serial].running ? '● 已装且在运行' : '○ 已装，未运行'}
                        </b>
                        <span>App {status[d.serial].apk ? (status[d.serial].apkVersion || '已装') : '未装'}</span>
                        <span>
                          内核 {status[d.serial].kernel
                            ? (status[d.serial].kernelVersion || '已部署（未标版本）')
                            : '未部署'}
                        </span>
                      </>
                    ) : (
                      <b className="dim">○ 全新设备</b>
                    )}
                  </span>
                )}
              </div>
            </label>
          ))}

          {/* 【用哪张卡、还剩几个名额,必须摆在按钮旁边】。
              卡决定这台手机装进谁名下、以及"还能装几台" ——
              装完才发现名额早满了,那台手机就是白装的(装好了却连不上)。 */}
          {cards === null ? null : cards.length > 0 ? (
            <div className="fl-box">
              <div className="fl-cardpick">
                <span>用这张卡：</span>
                {cards.length === 1 ? (
                  <b>{cards[0].label || cards[0].id}</b>
                ) : (
                  <select className="fl-sel" value={cardId} onChange={(e) => setCardId(e.target.value)}>
                    {cards.map((c) => (
                      <option key={c.id} value={c.id} disabled={freeSlots(c) <= 0 || !c.hasSecret}>
                        {(c.label || c.id)
                          + (isUnlimited(c.maxDevices)
                            ? '（不限）'
                            : `（已用 ${c.usedSlots}/${c.maxDevices}${freeSlots(c) <= 0 ? '，已满' : ''}）`)
                          + (c.hasSecret ? '' : '（旧卡，取不到明文）')}
                      </option>
                    ))}
                  </select>
                )}
                {card && (isUnlimited(card.maxDevices)
                  ? <span className="fl-quota-ok">名额不限</span>
                  : freeSlots(card) > 0
                    ? <span className="fl-quota-ok">还能装 {freeSlots(card)} 台（已用 {card.usedSlots}/{card.maxDevices}）</span>
                    : <span className="fl-warn">名额已满（{card.usedSlots}/{card.maxDevices}）—— 装了也连不上</span>)}
              </div>
              {notEnough && (
                <p className="fl-warn">
                  选了 <b>{n}</b> 台，这张卡只剩 <b>{freeSlots(card!)}</b> 个名额 ——
                  少选几台，或到「卡密」页发一张名额更大的，或到「设备」页移除不用的手机腾名额。
                </p>
              )}
              {/* 老卡没存过明文,装机取不回来 —— 必须在这儿说清楚,
                  否则用户只看到一个点不动的按钮,不知道为什么。 */}
              {card && !card.hasSecret && (
                <p className="fl-warn">
                  这张卡是<b>加密存储上线之前发的</b>，服务端没存过它的明文，装机时取不回来。
                  到「卡密」页点它那行的<b>「重新生成」</b>换一张（旧的会自动吊销），或者发一张新卡。
                </p>
              )}
            </div>
          ) : canIssue ? (
            <div className="fl-box">
              <p className="fl-warn">这个账号名下<b>还没有卡</b>。</p>
              <p className="fl-hint">去「卡密」页发一张 —— 那张卡的名额就是你能装几台手机。</p>
              <div className="fl-actions">
                <button className="fl-btn" onClick={() => setView('tokens')}>去发卡</button>
              </div>
            </div>
          ) : (
            <div className="fl-box">
              <p className="fl-warn">
                你的角色（{me?.roleName || '非管理员'}）<b>看不到卡密</b>，请让管理员发一张粘在这里。
              </p>
              <input className="fl-inp" placeholder="粘贴管理员给你的卡密"
                value={pasted} onChange={(e) => setPasted(e.target.value)} />
            </div>
          )}

          {err && <p className="fl-err">{err}</p>}
          <label className="fl-chk" style={{ margin: '6px 2px', fontSize: 13 }}
            title="不安装 App,只推内核并拉起。适合没开「USB 安装(安全设置)」被拦装 App 的手机(尤其小米/红米)。内核的服务器地址和卡密走命令行、和 App 无关,跳过照样能连上。代价:没有 App 的开机自启/停止勾选/日志界面。">
            <input type="checkbox" checked={kernelOnly} onChange={(e) => setKernelOnly(e.target.checked)} />
            <span>只推送内核(不装 App)—— 手机没开「USB 安装」被拦时勾这个</span>
          </label>
          <div className="fl-actions">
            <button className="fl-btn primary" disabled={!canFlash} onClick={doInstall}>
              {n > 1 ? `开始安装（${n} 台）` : '开始安装'}{kernelOnly ? '·只推内核' : ''}
            </button>
          </div>
        </section>
      )}

      {(step === 2 || step === 3) && (
        <section>
          <h1 className="fl-h1">
            {step === 2
              ? `正在安装…（${done + 1}/${jobs.length} 台）`
              : okCount === jobs.length
                ? `全部装好了（${jobs.length} 台）`
                : `装完 ${jobs.length} 台：成功 ${okCount}，失败 ${failCount}`}
          </h1>

          {/* 【一台一行】。多台时把状态摊开,哪台成了、哪台卡住一眼看清 ——
              混在一条日志流里的话,出错了根本分不出是哪台。 */}
          <div className="fl-jobs">
            {jobs.map((j) => (
              <div key={j.serial} className={'fl-job ' + j.state}>
                <span className="fl-jdot" />
                <b>{j.model}</b>
                <code>{j.serial}</code>
                <span className="fl-jmsg">
                  {j.state === 'wait' ? '排队中'
                    : j.state === 'doing' ? (lines.filter((l) => l.serial === j.serial).slice(-1)[0]?.text || '开始…')
                    : j.msg}
                </span>
              </div>
            ))}
          </div>

          {/* 日志只显示当前这台的,不然多台混在一起没法看 */}
          <div className="fl-log" ref={logRef}>
            {lines.filter((l) => !cur || l.serial === cur).map((l, i) => (
              <div key={i} className={'fl-ln ' + l.level}>
                <span className="fl-stp">{l.step}/{l.total}</span>{l.text}
              </div>
            ))}
          </div>

          {usbBlocked && (
            <div className="fl-box">
              <p className="fl-warn">
                有一台（{jobs.find((j) => j.serial === usbBlocked)?.model || usbBlocked}）
                拦下了 USB 安装（小米/红米常见）。
              </p>
              <p>请在那台手机上打开:<b>设置 → 更多设置 → 开发者选项 → 「USB 安装」</b>，打开后重试。</p>
              <div className="fl-actions">
                <button className="fl-btn primary" onClick={() => void runBatch([usbBlocked], true)}>
                  我打开了，重试这一台
                </button>
              </div>
            </div>
          )}
          {err && <p className="fl-err">{err}</p>}

          {step === 3 && (
            <>
              <div className="fl-done">
                {okCount > 0 && <p>装好的可以拔线了，手机会自己保持连接。</p>}
                {failCount > 0 && (
                  <p className="fl-warn">失败的那几台看上面的原因，修好后可以只重装它们。</p>
                )}
                <p className="fl-hint">
                  <b>手机重启之后需要再插上电脑装一次。</b>
                  这是安卓的限制:没有 root 的手机不允许开机自动启动。
                </p>
              </div>
              <div className="fl-actions">
                {failCount > 0 && (
                  <button className="fl-btn" onClick={() => void runBatch(jobs.filter((j) => j.state === 'fail').map((j) => j.serial))}>
                    只重装失败的 {failCount} 台
                  </button>
                )}
                <button className="fl-btn" onClick={() => { setStep(1); setLines([]); setJobs([]) }}>再装一批</button>
                <button className="fl-btn primary" onClick={() => setView('devices')}>去设备页看看</button>
              </div>
            </>
          )}
        </section>
      )}
    </div>
  )
}

function Steps({ now }: { now: number }) {
  const names = ['插手机', '安装', '完成']
  return (
    <div className="fl-steps">
      {names.map((n, i) => (
        <div key={n} className={'fl-st ' + (now === i + 1 ? 'on' : now > i + 1 ? 'ok' : '')}>
          <i>{now > i + 1 ? '✓' : i + 1}</i>{n}
        </div>
      ))}
    </div>
  )
}
