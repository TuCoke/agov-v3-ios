import { useEffect, useState } from 'react'
import { invoke } from '@tauri-apps/api/core'
import { useStore, inTauri, serverLabel, IS_LOCAL } from '../../app/store'

// 进入主界面前的一道门:先确认身份,再放行。
//
// 三种进法,对应三类人:
//   登录   —— 正常用户。用户名密码,忘了能重置,是【唯一能找回的身份】
//   注册   —— 新用户。要邀请码(地址栏 ?code=xxx 会自动填)
//   Token  —— 设备/调试。卡是授权凭证,不是身份;丢了就是丢了
//
// 为什么不是"直接进主界面,连不上再说":身份不对时,主界面会渲染出一整套
// 空列表 + 一堆 401 —— 用户看到的是"系统坏了",而不是"我没登录"。
//
// 匿名(服务端宽松模式下不带任何凭证也放行)【一律挡在门外】——
// 那个后门是给 agent/调试用的,不该让人在浏览器里稀里糊涂地以匿名身份进来,
// 他会看到一个不属于任何人的空界面,还以为系统坏了。

type Me = {
  tenant: string
  name: string
  anonymous: boolean
  expiresAt?: number
  username?: string
  loggedIn?: boolean
  maxDevices?: number
  usedSlots?: number
}
type Quota = { used: number; total: number; remaining: number; hours: number }
type Mode = 'login' | 'register' | 'token'

export function TokenGate({ children }: { children: React.ReactNode }) {
  const settings = useStore((s) => s.settings)
  const setSettings = useStore((s) => s.setSettings)
  const reconnect = useStore((s) => s.reconnect)

  // 地址栏带了邀请码就直接落到注册页 —— 发链接拉人的场景:
  // 对方点开就是注册表单,码已经填好了,不用再解释"把这串填到哪里"。
  const urlCode = typeof window !== 'undefined'
    ? new URLSearchParams(window.location.search).get('code') || ''
    : ''

  const [me, setMe] = useState<Me | null>(null)
  const [checking, setChecking] = useState(true)
  const [mode, setMode] = useState<Mode>(urlCode ? 'register' : 'login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [code, setCode] = useState(urlCode)
  const [input, setInput] = useState(settings.token || '')
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const [quota, setQuota] = useState<Quota | null>(null)
  const [now, setNow] = useState(() => Math.floor(Date.now() / 1000))

  // 查当前身份。【必须问服务端】—— 登录态在 cookie 里,前端看不见,
  // 不能像以前那样靠"本地有没有存 token"来判断(那时只有卡这一条路)。
  const check = async () => {
    setChecking(true)
    try {
      const r = await fetch('/api/me')
      if (!r.ok) {
        setMe(null)
        if (r.status === 401 && (settings.token || '').trim()) {
          setErr('Token 已失效(试用到期或被吊销),请重新输入')
        }
        return
      }
      const m: Me = await r.json()
      // 【本地自用版:匿名就是正常身份,直接放行】。本地服务端故意不设 AUTOGO_STRICT
      //(空 token 落到首个租户),单机单租户,登录纯属多余。只有在线/网页版才把匿名挡在门外
      // (见文件头:那时匿名进来是一个不属于任何人的空租户,像坏了)。
      if (m.anonymous && !IS_LOCAL) {
        setMe(null)
        return
      }
      setMe(m)
      setErr('')
      // 【身份一确认就把菜单和权限点拉回来】。
      //
      // loadIdentity 原来只在 App 挂载那一次跑,而那时人还没登录 ——
      // /api/me 是 401,menus 被设成空数组。之后这里登录成功只更新了 TokenGate
      // 自己的局部 state 把门打开,store 里的 menus 依然是空的,
      // 于是【进去之后侧栏一项菜单都没有】。换账号时同理:菜单还停在上一个人的。
      await useStore.getState().loadIdentity()
    } catch (e) {
      setMe(null) // 服务端没起来也走这条:让用户看到明确的失败,而不是空界面
      // 本地版:服务端是 exe 自带的,启动要一两秒(自解压 + 拉起),头几次 /api/me 连不上是正常的 ——
      // 别报"检查服务端地址"吓人,显示"正在启动"并由下面的重试 effect 自动接上。
      if (IS_LOCAL) {
        setErr('正在启动本地服务端…')
      } else {
        // 【这里必须说话】。之前这条分支只是静默 setMe(null),于是出现过
        // "登录明明成功了,却停在登录页、也没有任何提示" —— 因为登录走的是
        // 另一条通道(客户端在 Rust 里发),而随后这次 /api/me 连不上。
        // 一个不出声的失败,比一个报错难查十倍。
        setErr(`连不上 ${serverLabel(useStore.getState().settings)} —— 检查服务端地址(${String(e)})`)
      }
    } finally {
      setChecking(false)
    }
  }

  useEffect(() => {
    void check()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [settings.token])

  // 本地版:exe 自带的服务端启动要一两秒,头几次 /api/me 连不上很正常。
  // 没认到身份时每秒重试一次 —— 服务端一起来就自动进,用户不用点任何东西。
  // (在线版不做:那边"连不上"就是要提示用户检查地址,不该无限空转。)
  useEffect(() => {
    if (!IS_LOCAL || me || checking) return
    const t = setTimeout(() => void check(), 1000)
    return () => clearTimeout(t)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [me, checking])

  // 站在门口时才去问试用名额:进了主界面还每次查纯属浪费。
  useEffect(() => {
    if (checking || me || mode !== 'token') return
    let alive = true
    fetch('/api/trial')
      .then((r) => (r.ok ? r.json() : null))
      .then((q) => { if (alive && q) setQuota(q) })
      .catch(() => {})
    return () => { alive = false }
  }, [checking, me, mode])

  // 试用倒计时。30 秒一跳 —— 秒级刷新对"还剩 42 分钟"毫无意义,
  // 却会让整棵子树每秒重渲染一次。到期后自动回门页。
  const expiresAt = me?.expiresAt || 0
  useEffect(() => {
    if (!expiresAt) return
    const t = setInterval(() => {
      const n = Math.floor(Date.now() / 1000)
      setNow(n)
      if (n >= expiresAt) void check()
    }, 30000)
    return () => clearInterval(t)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [expiresAt])

  // 登录 / 注册走同一个提交流程:两者只差一个 url 和一个邀请码字段。
  const submitAccount = async (kind: 'login' | 'register') => {
    if (!username.trim() || !password) return
    setBusy(true)
    setErr('')
    try {
      // 【客户端壳里登录要绕到 Rust 去发】。
      //
      // 网页版靠 cookie 记住登录态;而客户端的页面跑在 tauri://localhost,
      // 访问服务端属于跨站 —— 跨站 cookie 必须 SameSite=None + Secure,
      // 明文 http 的局域网部署根本存不住它。于是在 Rust 里登录,
      // 把会话 id 取回来当 token 用(服务端 authTenant 认这条路)。
      if (inTauri() && kind === 'login') {
        const r = await invoke<{ ok: boolean; session: string; message: string }>('flash_login', {
          server: settings.serverUrl || '127.0.0.1:9091',
          username: username.trim(),
          password,
        })
        if (!r.ok || !r.session) {
          setErr(r.message || '登录失败')
          return
        }
        setSettings({ token: r.session })
        setPassword('')
        await check()
        reconnect()
        return
      }
      const body: Record<string, string> = { username: username.trim(), password }
      if (kind === 'register') body['inviteCode'] = code.trim()
      const r = await fetch(`/api/${kind}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
      })
      if (!r.ok) {
        const t = (await r.text()).trim()
        setErr(t || (kind === 'login' ? '用户名或密码不对' : '注册失败'))
        return
      }
      // 服务端已经种下会话 cookie,这里只需要重新问一次"我是谁"。
      // 顺便把本地残留的旧 token 清掉 —— 留着的话下次刷新会拿它去认,
      // 而它可能属于另一个账号,于是又变成"看不到自己设备"那种迷案。
      setSettings({ token: '' })
      setPassword('')
      await check()
      reconnect() // WS 要用新身份重连,否则设备列表还是空的
    } catch {
      setErr('连不上服务端,检查地址或网络')
    } finally {
      setBusy(false)
    }
  }

  const submitToken = async () => {
    const tok = input.trim()
    if (!tok) return
    setBusy(true)
    setErr('')
    try {
      // 先拿这个 token 试一次,通过了再存 —— 存了再验的话,填错会把原来能用的顶掉,
      // 用户就卡在门外了(旧 token 已被覆盖,新的又不对)。
      const r = await fetch('/api/me', { headers: { Authorization: `Bearer ${tok}` } })
      if (!r.ok) {
        setErr(r.status === 401 ? 'Token 无效或已被吊销' : `服务端返回 ${r.status}`)
        return
      }
      setSettings({ token: tok })
      setMe(await r.json())
      reconnect()
    } catch {
      setErr('连不上服务端,检查地址或网络')
    } finally {
      setBusy(false)
    }
  }

  const takeTrial = async () => {
    if (!username.trim()) { setErr('先填个用户名,体验时用它标识你自己'); return }
    setBusy(true)
    setErr('')
    try {
      const r = await fetch('/api/trial', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: username.trim() }),
      })
      if (!r.ok) {
        setErr(r.status === 429 ? '今日试用名额已发完,明天再来' : `领取失败(${r.status})`)
        return
      }
      const d = await r.json()
      setInput(d.token)
      setSettings({ token: d.token })
      reconnect()
    } catch {
      setErr('连不上服务端,检查地址或网络')
    } finally {
      setBusy(false)
    }
  }

  if (checking) {
    return <div className="gate"><div className="gate-box"><p className="hint">正在确认身份…</p></div></div>
  }

  // 本地自用版:永远不显示登录/注册/Token 那一套 —— 匿名就是身份(见 check)。
  // 服务端由 exe 自带,还没起来时就显示"正在启动",由重试 effect 自动接上,进主界面。
  if (!me && IS_LOCAL) {
    return (
      <div className="gate">
        <div className="gate-box">
          <p className="hint">正在启动本地服务端…</p>
          {err && err !== '正在启动本地服务端…' && <p className="gate-err">{err}</p>}
        </div>
      </div>
    )
  }

  if (!me) {
    return (
      <div className="gate">
        <div className="gate-box">
          {/* 【客户端壳必须在这里能改服务端地址】。网页版是被服务端托管的,
              打开就在对的地方;而客户端是个独立程序,不告诉它连哪儿就只能连本机。
              设置对话框在门【后面】,没登录根本进不去 —— 不放这儿就成了死结。 */}
          {inTauri() && (
            <div className="gate-srv">
              <label>服务端</label>
              <input
                className="search"
                value={settings.serverUrl || ''}
                onChange={(e) => setSettings({ serverUrl: e.target.value.trim() })}
                placeholder="192.168.1.3:9091   或   frpc.api-y.cn"
              />
            </div>
          )}
          {mode === 'token' ? (
            <>
              <h2>用 Token 进入</h2>
              <p className="hint">
                Token 是设备接入凭证,决定你能看到哪些设备与素材。
                它<b>不是账号</b> —— 丢了没法找回,只能重新发一张。
              </p>
              <input
                className="search" autoFocus value={input}
                onChange={(e) => setInput(e.target.value)}
                onKeyDown={(e) => { if (e.key === 'Enter') void submitToken() }}
                placeholder="粘贴 Token 后回车"
              />
              {err && <p className="gate-err">{err}</p>}
              <div className="gate-actions">
                <button className="btn primary" disabled={busy || !input.trim()} onClick={() => void submitToken()}>
                  {busy ? '请稍候…' : '进入'}
                </button>
              </div>
              {quota && (
                <div className="gate-trial">
                  <p className="hint">没有 Token?填个用户名,直接免费体验 {quota.hours} 小时:</p>
                  <input
                    className="search" value={username}
                    onChange={(e) => setUsername(e.target.value)}
                    onKeyDown={(e) => { if (e.key === 'Enter') void takeTrial() }}
                    placeholder="用户名(体验用,标识你自己)"
                  />
                  <div className="gate-actions">
                    <button
                      className="btn"
                      disabled={busy || quota.remaining <= 0 || !username.trim()}
                      onClick={() => void takeTrial()}
                    >
                      {busy ? '请稍候…' : `免费试用 ${quota.hours} 小时`}
                    </button>
                    <span className="gate-quota">
                      {quota.remaining > 0 ? `今日还剩 ${quota.remaining}/${quota.total} 个名额` : '今日名额已发完'}
                    </span>
                  </div>
                </div>
              )}
            </>
          ) : (
            <>
              <h2>{mode === 'login' ? '登录' : '注册账号'}</h2>
              {mode === 'register' && (
                <p className="hint">注册需要邀请码,向管理员索取。设备额度由 Token 决定,注册后可在设置里查看。</p>
              )}
              <input
                className="search" autoFocus value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="用户名"
              />
              <input
                className="search" type="password" value={password}
                onChange={(e) => setPassword(e.target.value)}
                onKeyDown={(e) => { if (e.key === 'Enter' && mode === 'login') void submitAccount('login') }}
                placeholder="密码"
              />
              {mode === 'register' && (
                <input
                  className="search" value={code}
                  onChange={(e) => setCode(e.target.value)}
                  onKeyDown={(e) => { if (e.key === 'Enter') void submitAccount('register') }}
                  placeholder="邀请码"
                />
              )}
              {err && <p className="gate-err">{err}</p>}
              <div className="gate-actions">
                <button
                  className="btn primary"
                  disabled={busy || !username.trim() || !password}
                  onClick={() => void submitAccount(mode === 'login' ? 'login' : 'register')}
                >
                  {busy ? '请稍候…' : mode === 'login' ? '登录' : '注册并进入'}
                </button>
              </div>
            </>
          )}

          <div className="gate-switch">
            {mode !== 'login' && <button className="linkbtn" onClick={() => { setMode('login'); setErr('') }}>已有账号,去登录</button>}
            {mode !== 'register' && <button className="linkbtn" onClick={() => { setMode('register'); setErr('') }}>注册新账号</button>}
            {mode !== 'token' && <button className="linkbtn" onClick={() => { setMode('token'); setErr('') }}>用 Token 进入</button>}
          </div>
        </div>
      </div>
    )
  }

  return (
    <>
      {/* 试用倒计时。放在顶部常驻:剩 10 分钟时人才好决定"要不要现在就去要个正式账号",
          等被踢出去再说就晚了 —— 手上的操作已经断在半路。 */}
      {expiresAt > 0 && (
        <div className="gate-warn">
          试用中 · 剩余 {Math.max(0, Math.ceil((expiresAt - now) / 60))} 分钟(到期后需重新领取或换正式账号)
        </div>
      )}
      {children}
    </>
  )
}
