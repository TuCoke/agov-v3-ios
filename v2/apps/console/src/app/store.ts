import { create } from 'zustand'
import type { Conn, DeviceInfo, LogEntry, Settings } from '../shared/types'

const SETTINGS_KEY = 'autogov.settings'
function loadSettings(): Settings {
  try {
    return { frpcUrl: '', token: '', serverUrl: '', ...JSON.parse(localStorage.getItem(SETTINGS_KEY) || '{}') }
  } catch {
    return { frpcUrl: '', token: '', serverUrl: '' }
  }
}

// ---- token 自动注入(前端这一侧的"中间件")----
//
// 拦截 window.fetch,给我们自己的接口自动带上 token。这样【新增接口无需任何改动】,
// 也不会出现"某个 fetch 忘了带 token 所以 401"这种问题 —— 靠人记得在每处加,
// 迟早会漏一个,而漏在鉴权上就是要么白屏、要么越权。
//
// 和后端是对称的:后端 withAuth 一处校验、11 个路由自动生效;这里一处注入、
// 所有接口自动生效。WS 那边走 ?token=(见下面的 connect),它只能用 query。
//
// 【只拦我们自己的路径】—— 第三方请求(将来接地图/统计 SDK)原样放行,
// 绝不能把 token 漏给外部域名。这是安全要求,不是洁癖。
//
// 注意这是 monkey-patch 全局对象:看组件代码时会觉得"明明写的是裸 fetch,
// token 哪来的?" —— 答案就在这里。改动前先读完这段注释。
if (typeof window !== 'undefined' && !(window as any).__autogovFetchPatched) {
  const rawFetch = window.fetch.bind(window)
  ;(window as any).__autogovFetchPatched = true
  window.fetch = (input: RequestInfo | URL, init?: RequestInit) => {
    const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url
    const mine = /^\/(api|materials)\//.test(url) || url.startsWith(location.origin + '/api')
    if (mine) {
      const st = loadSettings()   // 每次现读:设置里改完立刻生效,不用刷新
      // 【客户端壳里要把相对路径补成绝对地址】。网页版是被 Go server 托管的,
      // "/api/xxx" 天然打到自己身上;而 Tauri 里 origin 是 tauri://localhost,
      // 后面根本没有服务端 —— 不补的话 30 个接口全部落空,而且是静默失败。
      // 补在这一处,所有接口自动生效,不用去改那 30 个调用点。
      const base = httpBase(st)
      if (base && url.startsWith('/')) input = base + url
      // 网页版这里是 cookie 会话(浏览器自动带,同源);
      // 客户端壳里存的是【会话 id 当 token 用】—— 跨站 cookie 在明文 http 上
      // 存不住(SameSite=None 要配 Secure),所以改走 Authorization 头。
      // 服务端两条都认(见 authTenant)。
      if (st.token) {
        init = { ...init, headers: { ...(init?.headers || {}), Authorization: `Bearer ${st.token}` } }
      }
    }
    return rawFetch(input as any, init)
  }
}

// 是否本地自用版(离线单机包)。打包时烧进来(build-portable.ps1 -Local 设 VITE_LOCAL=1)。
// 【只有本地版为 true】:在线包不设这个变量 → false,登录门等一切照旧。
// 本地版据此:匿名身份直接放行(不弹登录)、服务端自启期间自动重试(见 TokenGate)。
export const IS_LOCAL = ((import.meta as any).env?.VITE_LOCAL === '1')

// 是否运行在 Tauri 壳里(桌面/手机客户端);浏览器里则为 false。
export function inTauri(): boolean {
  if (typeof window === 'undefined') return false
  // Tauri v2 安卓 webview 未必注入 __TAURI__/__TAURI_INTERNALS__(或时机晚),
  // 但 host 恒为 tauri.localhost —— 用它兜底判定。
  return '__TAURI_INTERNALS__' in window || '__TAURI__' in window || location.hostname === 'tauri.localhost'
}

// serverBase 算出要连的 WS 基址:
//  - 设置里填了 serverUrl → 用它(允许 "ip:port" / "ws://.." / "wss://..");
//  - 否则 Tauri 客户端 → 默认连本机 sidecar 127.0.0.1:9091;
//  - 否则浏览器(被 Go server 托管的页面)→ 当前 host(行为不变)。
function serverBase(settings: Settings): string {
  const cfg = (settings.serverUrl || '').trim().replace(/\/+$/, '')
  if (cfg) {
    if (/^wss?:\/\//i.test(cfg)) return cfg
    // 【不能按当前页面的协议推】。客户端壳里 location.protocol 恒为 http:
    // (页面来自 tauri://localhost),于是填了公网域名会推出 ws://xxx ——
    // 而公网在 https 后面,请求直接失败。现象极隐蔽:Rust 那边登录是成功的
    // (它用的是下面这套规则),前端却连不上,看起来就是"登录了但没跳转"。
    //
    // 规则和 Rust 侧的 net::endpoints 保持一致,改一边必须改另一边:
    //   带端口 -> 局域网,明文  ws://host:port
    //   不带端口 -> 公网域名,加密 wss://domain
    return cfg.includes(':') ? `ws://${cfg}` : `wss://${cfg}`
  }
  // 客户端【没配过】的时候连哪儿。
  //
  // 【打包时烧进去】(VITE_DEFAULT_SERVER)。发给客户的包必须一打开就指向
  // 你的服务器 —— 否则他双击之后连的是自己电脑上的 127.0.0.1,那儿什么都没有,
  // 而他根本不知道该往那个框里填什么。这是"直接双击使用"成立的前提。
  //
  // 没烧的话(本地开发)退回 127.0.0.1:9091:开发机上服务端就在本地,
  // 而手机版配合 adb reverse tcp:9091 也正好走这个地址。
  if (inTauri()) return defaultServer()
  return `${wsProto}://${location.host}`
}

// 打包时烧进去的默认服务端。裸域名按 wss 推、带端口按 ws 推,
// 规则和上面配置过的那条完全一致(改一处必须改另一处)。
function defaultServer(): string {
  const baked = ((import.meta as any).env?.VITE_DEFAULT_SERVER || '').trim().replace(/\/+$/, '')
  if (!baked) return 'ws://127.0.0.1:9091'
  if (/^wss?:\/\//i.test(baked)) return baked
  return baked.includes(':') ? `ws://${baked}` : `wss://${baked}`
}

// httpBase 是 serverBase 的 http 版:客户端壳里给相对路径补的前缀。
//
// 网页版返回空串 —— 那时相对路径本来就对,补了反而多此一举(还会在
// 反向代理/子路径部署下出错)。
export function httpBase(settings: Settings): string {
  if (!inTauri()) return ''
  return serverBase(settings).replace(/^ws:/, 'http:').replace(/^wss:/, 'https:')
}

/// 当前连的服务端(给界面显示用)。网页版就是当前 host。
export function serverLabel(settings: Settings): string {
  const b = httpBase(settings)
  return b ? b.replace(/^https?:\/\//, '') : location.host
}

// 全局状态 + WebSocket 连接。WS 单例在模块作用域,消息回来后 set() 进 store。
// 二进制帧: [type:1][idLen:1][deviceId][payload];type 0x00=视频 0x01=缩略图。

const wsProto = location.protocol === 'https:' ? 'wss' : 'ws'
const LOG_MAX = 800

let ws: WebSocket | null = null
let bytesAcc = 0
let lastBytes = 0
let videoSink: ((d: Uint8Array) => void) | null = null

// 'flash' 是【客户端壳独有】的装机页 —— 服务端的菜单表里没有它,
// 因为网页版根本做不了(浏览器里没有 adb)。它由 Sidebar 在 inTauri() 时补上。
export type View =
  | 'devices' | 'scripts' | 'content' | 'tasks' | 'results'
  | 'members'    // 团队里的人:共享你名下的设备和卡
  | 'customers'  // 独立客户:自己的设备和卡,和你互不可见
  | 'tokens' | 'models' | 'audit' | 'flash'
  | 'ops'        // 运营看板：菜单只对平台管理员下发（后端 menuDefs）

// LLMModel 一条模型配置。【永远不含完整 API Key】——服务端只给尾四位。
export type LLMModel = {
  id: string
  name: string
  baseUrl: string
  model: string
  note?: string
  keyTail?: string
  hasKey: boolean
  isDefault: boolean
  /// shared = 平台配的公共模型:所有租户都能【用】,但只有平台管理员能改。
  shared: boolean
  createdAt: number
  updatedAt: number
}

// Menu 是后端按角色算好的可见菜单。
//
// 【前端不自己判断该不该显示】—— 判断散成两套(前端一套、后端一套)迟早会不一致,
// 而不一致的表现是"菜单点得进去、里面全是 403",用户会以为系统坏了。
export type Menu = { key: View; label: string; icon: string }

// Me 是当前身份。perms 给按钮显隐用。
//
// 注意 perms 只是【体验】:前端拿它决定按钮显示还是灰掉,
// 真正拦住人的是服务端那三个执行点。前端少判一处只是多显示个按钮(点了 403),
// 后端少判一处才是越权。
export type Me = {
  tenant: string
  name: string
  anonymous: boolean
  role?: string
  roleName?: string
  perms?: string[]
  scope?: string
  username?: string
  loggedIn?: boolean
  /// maxDevices/usedSlots 说的是【我进来用的这张卡】,只有带卡进来的
  /// (安装器、设备)才有 —— 登录进来的人没带卡,这两个字段是空的。
  maxDevices?: number
  usedSlots?: number
  /// tenantMax/tenantUsed/issuedSlots 说的是【这个账号总共】,一律都有。
  /// tenantMax 是上级卖给他的总数(999 = 不限),他自己没有任何接口能改;
  /// issuedSlots 是已发出去的卡占掉的名额 —— "还能发几台"= tenantMax - issuedSlots。
  tenantMax?: number
  tenantUsed?: number
  issuedSlots?: number
  expiresAt?: number
  /// 服务端当前配置的大模型名(llm.env)。空串 = 没配,AI 执行用不了。
  /// 给会话面板当标题用 —— 不在前端写死,免得换了模型界面还显示旧的。
  model?: string
}

// ---- AI 会话(设备详情右侧的对话面板)----
//
// 【为什么会话是"解析日志"解析出来的,而不是另开一条协议】
// brain 的每一步早就以设备日志的形式推到前端了(见 router 的 logStep):
//   🧠 MCP 执行开始(周期模式): "指令"
//   🧠[step] 第 3 步
//   🧠[decide] tap {"x":0.5,"y":0.62} — 我看到浏览器图标,点它
//   🧠[act] tap → 已点击
//   🧠[err] 执行失败: …   🧠[takeover] 需要人工接管: …   🧠[done] 任务判定完成: …
// 也就是说做成对话【不需要动服务端】,只是把已有的流按语义聚一下。
// 顺带一个白拿的好处:另一个人在别的浏览器里发起的任务,这边也看得见 ——
// 如果走"本地回显"那条路,反而只有发起者自己能看到。
export type ChatRole = 'user' | 'ai' | 'sys'
export type ChatMsg = {
  role: ChatRole
  text: string      // 用户指令 / AI 这一步的思考 / 系统提示
  acts?: string[]   // 这一步的动作和结果,渲染成 ▸ 行
  step?: number     // 第几步(AI 气泡)
  kind?: string     // err | takeover | done | warn | stop …(系统气泡的颜色据此定)
  at: string        // 服务端给的时间串(LogEntry.time),直接显示,不再自己格式化
}

// ---- 会话的持久化 ----
//
// 【为什么必须自己存,而不是每次从服务端日志快照重建】
// 最初的做法是"连上来就把日志快照过一遍解析器",白拿了"刷新后对话还在"。
// 但它有个致命的副作用:点了「清空会话」再刷新,对话又从日志里长回来了 ——
// 用户明确表达过的意图(清掉)被一个实现细节推翻,这比没有清空按钮更糟。
// 所以改成:会话【存本地】,清空就是真清空;日志快照不再参与重建。
//
// 丢了什么:第一次打开控制台时,看不到之前跑过的任务(那时本地还没有记录)。
// 这个损失是可接受的 —— 服务端的原始流仍然在详情里的「本机日志」折叠条里看得到,
// 而且"别人在另一个浏览器发起的任务这边也看得见"这条没丢:它靠的是实时广播,不是快照。
const CHAT_KEY = 'autogov.chat.'
// 存盘时每台只留最近这些条:localStorage 总共约 5MB,而设备可能有几十台。
// 内存里留 CHAT_MAX(看历史用),落盘少一些够了。
const CHAT_SAVE = 120

// 当前选的模型。存本地是有意的:它是"我现在想试哪个",属于个人临时偏好。
// 存服务端的话就成了团队共享设置 —— 同事在那头切一下,你这边的任务跟着换模型,
// 而两边都不会意识到发生了什么。
const MODEL_KEY = 'autogov.model'

function loadChats(): Record<string, ChatMsg[]> {
  const out: Record<string, ChatMsg[]> = {}
  try {
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i)
      if (!k || !k.startsWith(CHAT_KEY)) continue
      const v = JSON.parse(localStorage.getItem(k) || '[]')
      if (Array.isArray(v)) out[k.slice(CHAT_KEY.length)] = v
    }
  } catch {
    /* 存坏了就当没有,不能让它把整个应用起不来 */
  }
  return out
}

function saveChat(deviceId: string, list: ChatMsg[]) {
  try {
    if (!list.length) localStorage.removeItem(CHAT_KEY + deviceId)
    else localStorage.setItem(CHAT_KEY + deviceId, JSON.stringify(list.slice(-CHAT_SAVE)))
  } catch {
    /* 配额满了就不存 —— 对话少一份历史,总比整个界面崩了好 */
  }
}

// 每台设备保留的会话条数上限。
//
// 【不能靠 devLogs 聚合,必须自己存一份】devLogs 和全局 logs 共用一个 800 条的
// 环形缓冲,而 devLogs 在切换设备时会被直接清空(见 openDetail)——
// 一个跑几十步的任务,早期的思考会被后面的日志挤掉,切出去再切回来更是整段消失。
// 会话必须自己按设备 id 维护。
const CHAT_MAX = 300

// brainLine 把一行 🧠 日志拆成 (kind, body)。不是 🧠 开头的返回 null。
//
// 两种形态(都来自服务端,见 router/clientcmds.go):
//   有 kind:  🧠[decide] tap {...} — 思考
//   没 kind:  🧠 MCP 执行开始: "指令"   /   🧠 收到停止指令   /   🧠 <收尾结论>
function brainLine(msg: string): { kind: string; body: string } | null {
  if (!msg.startsWith('🧠')) return null
  const rest = msg.slice('🧠'.length)
  const m = /^\[([a-z]+)\]\s*/i.exec(rest)
  if (m) return { kind: m[1].toLowerCase(), body: rest.slice(m[0].length) }
  return { kind: '', body: rest.trim() }
}

// pushChat 把一行 🧠 日志并进会话。
//
// 【为什么 decide 要合进上一条 step 气泡,而不是各自一条】
// 一"步"在模型那边是一个整体:先想(reason)、再做(动作)。拆成两条气泡读起来
// 就像它自言自语两次。所以 step 开一个新气泡,紧跟的 decide 往里填思考和动作,
// act(执行结果)再往同一个气泡的动作行后面追加。
//
// 【没有 step 也要能显示】periodic 模式和异常路径下可能先来 decide ——
// 这时就地开一个新气泡,别把消息丢掉。
export function pushChat(list: ChatMsg[], msg: string, at: string): ChatMsg[] | null {
  const p = brainLine(msg)
  if (!p) return null
  const out = list.slice()
  const last = out[out.length - 1]
  const cap = (a: ChatMsg[]) => (a.length > CHAT_MAX ? a.slice(a.length - CHAT_MAX) : a)

  switch (p.kind) {
    case 'step': {
      const n = parseInt((/(\d+)/.exec(p.body) || [])[1] || '0', 10)
      out.push({ role: 'ai', text: '', step: n, acts: [], at })
      return cap(out)
    }
    case 'decide': {
      // "tool {json} — 思考文本";分隔符是带空格的破折号(服务端拼的)
      const i = p.body.indexOf(' — ')
      const act = (i >= 0 ? p.body.slice(0, i) : p.body).trim()
      const why = i >= 0 ? p.body.slice(i + 3).trim() : ''
      if (last && last.role === 'ai' && !last.text && (last.acts || []).length === 0) {
        out[out.length - 1] = { ...last, text: why, acts: [act] }
      } else {
        out.push({ role: 'ai', text: why, acts: [act], at })
      }
      return cap(out)
    }
    case 'act': {
      // 动作的执行结果,挂在同一个气泡里(缩进一级显示)
      if (last && last.role === 'ai') {
        out[out.length - 1] = { ...last, acts: [...(last.acts || []), '→ ' + p.body] }
        return out
      }
      out.push({ role: 'sys', text: p.body, at })
      return cap(out)
    }
    case '': {
      // 执行开始 → 用户气泡。指令被服务端用 %q 引起来了,取引号里的内容。
      const q = /:\s*"([\s\S]*)"\s*$/.exec(p.body)
      if (/执行开始/.test(p.body) && q) {
        out.push({ role: 'user', text: q[1], kind: /周期/.test(p.body) ? 'periodic' : '', at })
        return cap(out)
      }
      out.push({ role: 'sys', text: p.body, kind: 'info', at })
      return cap(out)
    }
    default:
      // err / warn / takeover / done / pause / resume …
      out.push({ role: 'sys', text: p.body, kind: p.kind, at })
      return cap(out)
  }
}

// 任务(编排)状态 —— 服务端 type=tasks 推送。
// 没有单独的任务页:任务就长在设备页上,每台设备卡片直接显示它当前在跑什么。
export type TaskState = 'pending' | 'running' | 'ok' | 'fail' | 'paused'
export interface DevTask {
  deviceId: string
  name: string
  state: TaskState
  content: string
  tries: number
  err?: string
  step?: number
  steps?: number
}
export interface Job {
  id: string
  flow: string
  varName: string
  created: number
  state: 'running' | 'done' | 'stopped'
  tasks: DevTask[]
}

interface Store {
	resultRunId: string
	setResultRunId: (id: string) => void
  conn: Conn
  view: View
  // 素材库当前选中的平台;null = 全部平台。素材本身平台无关,这只是筛选维度。
  matPlatform: string | null
  devices: DeviceInfo[]
  selected: Set<string>
  filter: string
  /// 在线状态筛选(AI员工页那排「全部 / 在线 / 离线」)
  status: DevStatus
  /// 在线优先排序:离线的沉底 —— 几十台里人要操作的永远是在线那几台
  onlineFirst: boolean
  logs: LogEntry[]
  devLogs: LogEntry[] // 当前打开设备的本机日志
  /// AI 会话,按设备 id 分开存(设备详情右侧的对话面板)。
  /// 【全设备都收】,不只当前打开的那台 —— 切回去要能看到它这一路干了什么。
  chats: Record<string, ChatMsg[]>
  /// 哪些设备的 AI 任务在跑(只存非 idle 的:running / paused)。
  ///
  /// 【必须放在 store 里,不能各组件自己 useState】外层的群发面板要显示
  /// "3 台执行中",设备详情的会话要显示自己那台的状态 —— 两处各存一份的话,
  /// 迟早出现一边写着"执行中"、另一边写着"空闲",而用户不知道该信哪个。
  brainState: Record<string, 'running' | 'paused'>
  thumbs: Record<string, string> // id -> objectURL
  traffic: string
  openId: string | null
  syncKM: boolean // 键鼠同步:操控当前设备时,同步给所有已选设备
  settings: Settings
  settingsOpen: boolean
  kernelOpen: boolean // 内核更新面板
  shellOpen: boolean  // 远程执行面板
  jobs: Job[] // 任务编排快照(新→旧)
  // 装机进行中还剩几台。侧栏据此挂个数字 —— 切走了也知道它还在跑。
  flashing: number
  me: Me | null // 当前身份(含权限点),null = 还没问过服务端
  menus: Menu[] // 后端按角色算好的可见菜单
  models: LLMModel[] // 可用模型(自己配的 + 平台公共的)
  /// modelId 这一次对话用哪个模型。'' = 用默认。
  /// 【存本地而不是存服务端】:它是"我现在想试哪个",属于个人临时偏好,
  /// 存服务端会变成团队共享的设置 —— 同事在那头切一下,你这边的任务跟着换模型。
  modelId: string
  modelsCanEdit: boolean  // 有没有改模型配置的权限(决定「模型」页显不显示编辑按钮)
  modelsCanShare: boolean // 是不是平台管理员(能建公共模型)

  setView: (v: View) => void
  loadIdentity: () => Promise<void>
  loadModels: () => Promise<void>
  setModelId: (id: string) => void
  setMatPlatform: (p: string | null) => void
  connect: () => void
  reconnect: () => void
  setSyncKM: (v: boolean) => void
  setSettings: (s: Partial<Settings>) => void
  setKernelOpen: (v: boolean) => void
  setShellOpen: (v: boolean) => void
  setSettingsOpen: (v: boolean) => void
  send: (o: unknown) => void
  setFilter: (s: string) => void
  setStatus: (s: DevStatus) => void
  setOnlineFirst: (v: boolean) => void
  toggleSel: (id: string, on: boolean) => void
  selectAll: (on: boolean) => void
  clearLogs: () => void
  clearChat: (deviceId: string) => void
  /// 往某台设备的会话里追加一条【本地系统消息】(不经服务端)。
  /// 素材派发走的是 ▶ 回放 日志(非 🧠 行,进不了会话解析),所以派发下发/失败
  /// 要在这里就地补一条,给对话面板一个即时回执 —— 详细进度仍看「本机日志」。
  noteChat: (deviceId: string, text: string, kind?: string) => void
  /// 下发一条 AI 指令到若干台设备。返回真正发出去的台数。
  /// 【发完立刻本地标成 running】—— 不等服务端那条 brain_state 回来:
  /// 群发 10 台时回执是一条条来的,界面会闪成"有的在跑有的没跑",看着像漏发了。
  runBrain: (deviceIds: string[], instruction: string, periodic: boolean) => number
  openDetail: (id: string | null) => void
  setVideoSink: (fn: ((d: Uint8Array) => void) | null) => void
  /// 投屏方式:auto=按安全上下文自动(能 WebRTC 就 WebRTC,否则 WS)/ webrtc / ws。
  videoMode: VideoMode
  setVideoMode: (m: VideoMode) => void
}

/// 投屏方式。auto 会在 DeviceDetail / openDetail 里按能力落成 webrtc/ws。
export type VideoMode = 'auto' | 'webrtc' | 'ws'

// effectiveVideoMode 把设置落成实际用哪条:非安全上下文一律 ws(WebRTC 的 RTCPeerConnection 不可用)。
export function effectiveVideoMode(mode: VideoMode, features?: string[]): 'webrtc' | 'ws' {
  // 远程 iOS 联调端只发布已验证的 WS 视频，不能按浏览器安全上下文猜测 WebRTC 能力。
  if (features?.some((f) => f === 'ios_frp_local_v1' || f === 'ios_native_agent_v1')) return 'ws'
  if (mode === 'ws') return 'ws'
  const cap =
    typeof RTCPeerConnection !== 'undefined' &&
    (typeof window === 'undefined' || window.isSecureContext)
  return cap ? 'webrtc' : 'ws'
}

function pushLog(arr: LogEntry[], e: LogEntry): LogEntry[] {
  const a = arr.concat(e)
  return a.length > LOG_MAX ? a.slice(a.length - LOG_MAX) : a
}

// intoChat 一条日志过一遍会话解析:是 🧠 行就并进对应设备的会话,否则原样返回。
//
// 【放在 store 的日志入口而不是组件里】会话要在【所有设备】上持续攒着,
// 而组件只有打开某台设备时才挂载 —— 挂在组件上的话,没打开的设备等于没记录,
// 切过去只能看到一片空白(而它可能正在跑任务)。
function intoChat(chats: Record<string, ChatMsg[]>, e: LogEntry): Record<string, ChatMsg[]> {
  if (!e?.deviceId || !e.text) return chats
  const next = pushChat(chats[e.deviceId] || [], e.text, e.time)
  if (!next) return chats // 不是 🧠 行
  saveChat(e.deviceId, next) // 落盘:刷新后还在,而"清空"也能真的清掉(见 CHAT_KEY 注释)
  return { ...chats, [e.deviceId]: next }
}

export const useStore = create<Store>((set, get) => ({
	resultRunId: '',
	setResultRunId: (id) => set({ resultRunId: id, view: 'results' }),
  conn: 'connecting',
  view: 'devices',
  matPlatform: null,
  devices: [],
  selected: new Set(),
  filter: '',
  status: 'all',
  onlineFirst: true, // 默认开:进来第一眼就该是能干活的那几台
  videoMode: (() => {
    // 用户在设置里选过的永远优先(存本地);没选过才看打包烧进来的默认值。
    // 【VITE_DEFAULT_VIDEOMODE 只有本地包会烧成 'ws'】(见 build-portable.ps1 的 -Local):
    // 本地 127 走 WS 的 GOP 缓存链路最省最稳,不必过 WebRTC 的 SFU/ICE。
    // 在线包不设这个变量 → 回落 'auto'(安全上下文里落成 WebRTC),行为不变。
    const saved = typeof localStorage !== 'undefined' ? localStorage.getItem('autogov.videomode') : null
    const baked = ((import.meta as any).env?.VITE_DEFAULT_VIDEOMODE || '').trim()
    const v = saved || baked || 'auto'
    return v === 'webrtc' || v === 'ws' ? (v as VideoMode) : 'auto'
  })(),
  logs: [],
  devLogs: [],
  chats: loadChats(), // 从 localStorage 恢复(每台一条 key)
  brainState: {},
  thumbs: {},
  traffic: '0.0 KB/s',
  openId: null,
  syncKM: false,
  settings: loadSettings(),
  settingsOpen: false,
  kernelOpen: false,
  shellOpen: false,
  jobs: [],
  flashing: 0,
  me: null,
  menus: [],
  models: [],
  modelId: localStorage.getItem(MODEL_KEY) || '',
  modelsCanEdit: false,
  modelsCanShare: false,

  setView: (v) => set({ view: v }),

  // 拉可用模型。进来一次、在模型页保存后再拉一次就够 —— 它不像设备那样会自己变。
  loadModels: async () => {
    try {
      const r = await fetch('/api/models')
      if (!r.ok) return // 没权限看(403)不是错误:那个角色本来就不该有模型选择器
      const j = await r.json()
      const models: LLMModel[] = j.items || []
      set({ models, modelsCanEdit: !!j.canEdit, modelsCanShare: !!j.canShare })
      // 选中的那个被删了(或者换了账号)→ 退回默认。
      // 不清的话选择器上会显示一个已经不存在的 id,发出去必然报"模型不存在"。
      const cur = get().modelId
      if (cur && !models.some((m) => m.id === cur)) get().setModelId('')
    } catch {
      /* 网络抖动不该清空已有列表:清了的话选择器会突然变成"模型未配置" */
    }
  },

  setModelId: (id) => {
    if (id) localStorage.setItem(MODEL_KEY, id)
    else localStorage.removeItem(MODEL_KEY)
    set({ modelId: id })
  },

  // 拉当前身份和可见菜单。登录后、切换 token 后都要重新拉一次。
  //
  // 两个请求并行:它们互不依赖,串行只是白等一个往返。
  loadIdentity: async () => {
    try {
      const [meRes, menuRes] = await Promise.all([fetch('/api/me'), fetch('/api/menus')])
      const me: Me | null = meRes.ok ? await meRes.json() : null
      const menus: Menu[] = menuRes.ok ? await menuRes.json() : []
      set({ me, menus })
      // 当前停留的页面可能已经不在菜单里了(比如角色被降级)——退回设备页,
      // 否则用户会卡在一个空白页面上,而且不知道为什么。
      const view = get().view
      if (menus.length && !menus.some((m) => m.key === view)) set({ view: 'devices' })
      // 模型列表跟着身份走:换账号/换 token 后能用的模型是另一批,
      // 不重拉的话选择器上还挂着上一个账号的模型,发出去只会得到"模型不存在"。
      void get().loadModels()
    } catch {
      set({ me: null, menus: [] })
    }
  },

  setMatPlatform: (p) => set({ matPlatform: p, view: 'content' }),
  setSyncKM: (v) => set({ syncKM: v }),
  // 改了 token 等要重连:关掉当前 WS,onclose 会用新设置自动重连。
  reconnect: () => {
    if (ws) ws.close()
  },
  setSettings: (s) =>
    set((st) => {
      const settings = { ...st.settings, ...s }
      try {
        localStorage.setItem(SETTINGS_KEY, JSON.stringify(settings))
      } catch {
        /* ignore */
      }
      return { settings }
    }),
  setSettingsOpen: (v) => set({ settingsOpen: v }),
  setKernelOpen: (v) => set({ kernelOpen: v }),
  setShellOpen: (v) => set({ shellOpen: v }),

  connect: () => {
    if (ws) return
    set({ conn: 'connecting' })
    const tok = get().settings.token
    const q = tok ? `?token=${encodeURIComponent(tok)}` : ''
    ws = new WebSocket(`${serverBase(get().settings)}/client${q}`)
    ws.binaryType = 'arraybuffer'
    ws.onopen = () => set({ conn: 'open' })
    ws.onclose = () => {
      set({ conn: 'closed' })
      ws = null
      setTimeout(() => get().connect(), 1500) // 自动重连
    }
    ws.onmessage = (ev) => {
      if (typeof ev.data === 'string') {
        bytesAcc += ev.data.length
        handleJSON(JSON.parse(ev.data), set, get)
      } else {
        bytesAcc += (ev.data as ArrayBuffer).byteLength
        handleBinary(new Uint8Array(ev.data as ArrayBuffer), get, set)
      }
    }
    setInterval(() => {
      const kbps = (bytesAcc - lastBytes) / 1024
      lastBytes = bytesAcc
      set({ traffic: kbps > 1024 ? (kbps / 1024).toFixed(2) + ' MB/s' : kbps.toFixed(1) + ' KB/s' })
    }, 1000)
  },

  send: (o) => {
    if (ws && ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(o))
  },
  setFilter: (s) => set({ filter: s }),
  setStatus: (s) => set({ status: s }),
  setOnlineFirst: (v) => set({ onlineFirst: v }),
  toggleSel: (id, on) =>
    set((st) => {
      const n = new Set(st.selected)
      on ? n.add(id) : n.delete(id)
      return { selected: n }
    }),
  selectAll: (on) =>
    set((st) => ({
      selected: on
        ? new Set(visibleOf(st.devices, st.filter, st.status, st.onlineFirst).map((d) => d.id))
        : new Set(),
    })),
  clearLogs: () => set({ logs: [] }),
  // 清空这台设备的会话。
  //
  // 【服务端的日志不动】那是审计线索,不该被"清聊天"删掉;这里清的是对话这个视图。
  // 【本地存的那份也要删】否则刷新一次它就回来了 —— 这正是第一版的 bug。
  clearChat: (deviceId) => {
    saveChat(deviceId, [])
    set((st: Store) => ({ chats: { ...st.chats, [deviceId]: [] } }))
  },

  noteChat: (deviceId, text, kind) => {
    set((st: Store) => {
      const at = new Date().toLocaleTimeString('zh-CN', { hour12: false })
      const list = [...(st.chats[deviceId] || []), { role: 'sys' as ChatRole, text, kind, at }]
      const capped = list.length > CHAT_MAX ? list.slice(list.length - CHAT_MAX) : list
      saveChat(deviceId, capped)
      return { chats: { ...st.chats, [deviceId]: capped } }
    })
  },

  runBrain: (deviceIds, instruction, periodic) => {
    const g = instruction.trim()
    const ids = deviceIds.filter(Boolean)
    if (!g || !ids.length) return 0
    // 【一台一条 brain 消息】。服务端的 brain 路由是单设备的(Manager 按 deviceID 存任务,
    // 同一台已有任务在跑会被拒),没有"批量 brain"这种类型 —— 也不该有:
    // 十台手机各跑各的、各自暂停/停止,本来就是十个独立任务。
    // model 逐条带上:服务端按次解析,不存全局状态 ——
    // 这样"拿两个模型跑同一件事比一比"就是勾一批、切一下、再发一次,
    // 而且不会影响已经在跑的那批。
    const send = get().send
    const model = get().modelId
    ids.forEach((id) => send({ type: 'brain', deviceId: id, instruction: g, periodic, model }))
    set((st: Store) => {
      const bs = { ...st.brainState }
      ids.forEach((id) => { bs[id] = 'running' })
      return { brainState: bs }
    })
    return ids.length
  },
  openDetail: (id) => {
    const prev = get().openId
    // WebRTC 由播放器在处理器和 PC 就绪后订阅，避免 offer 早于组件挂载而丢失。
    const mode = effectiveVideoMode(get().videoMode, get().devices.find((d) => d.id === id)?.features)
    if (mode === 'ws' && prev && prev !== id) get().send({ type: 'unsubscribe', deviceId: prev })
    set({ openId: id, devLogs: [] })
    if (mode === 'ws' && id) get().send({ type: 'subscribe', deviceId: id })
  },
  setVideoSink: (fn) => {
    videoSink = fn
  },
  setVideoMode: (m) => {
    try {
      localStorage.setItem('autogov.videomode', m)
    } catch {
      /* ignore */
    }
    set({ videoMode: m })
  },
}))

// connMeta 把连接类型码翻成徽章展示信息(class/短标签/悬浮说明)。
// assetURL 给静态资源(素材图)补上凭证。
//
// 这些 URL 是塞进 <img src> 的,而 <img> 发不了 Authorization 头 ——
// fetch 拦截器对它不起作用。所以用 token 的场景只能把 token 放进 query
// (服务端的 tokenOf 本来就认 ?token=)。
//
// 已登录的场景不加:浏览器会自动带 cookie,而把 token 塞进 URL 会让它
// 出现在浏览器历史和访问日志里 —— 能不放就不放。
export function assetURL(u: string): string {
  if (!u) return u
  const st = loadSettings()
  // <img> 不经过 fetch 拦截器,所以补基址这件事在这里要【再做一次】。
  // 漏了的话客户端里素材图全是碎图,而接口都是好的 —— 很难往"基址"上想。
  const base = httpBase(st)
  if (base && u.startsWith('/')) u = base + u
  const tok = (st.token || '').trim()
  if (!tok) return u
  return u + (u.includes('?') ? '&' : '?') + 'token=' + encodeURIComponent(tok)
}

export function connMeta(c?: string): { cls: string; label: string; title: string } {
  switch (c) {
    case 'forward':
      return { cls: 'lan', label: '转发连接', title: '通过本地桥或代理转发连接，不代表 ADB' }
    case 'adb':
      return { cls: 'adb', label: 'ADB', title: 'adb reverse 隧道(USB/本机转发,服务端呈现为回环地址)' }
    case 'lan':
      return { cls: 'lan', label: '局域网', title: 'WiFi 直连:设备连的是 PC 的局域网 IP' }
    case 'wan':
      return { cls: 'wan', label: '公网', title: '公网来源(如 frp 穿透后的连接)' }
    default:
      return { cls: 'q', label: '未知', title: '连接方式未知' }
  }
}

// DevStatus 在线状态筛选档位。
export type DevStatus = 'all' | 'online' | 'offline'

// visibleOf 当前可见的 AI员工:搜索 + 状态筛选 + 排序。
//
// 【全选、网格、计数必须用同一个函数】—— 各自算一遍的话,"全选"会选中
// 屏幕上看不见的那些,而人以为自己只选了眼前这几台,批量操作就发到了别处。
export function visibleOf(
  devices: DeviceInfo[],
  filter: string,
  status: DevStatus = 'all',
  onlineFirst = false,
): DeviceInfo[] {
  const f = filter.trim().toLowerCase()
  // 搜索面放宽到 名字/ID/型号/分组:只按名字搜的话,一批还没改过备注名的新机
  // 全叫同一串 id 前缀,搜索框等于没用。
  let out = f
    ? devices.filter((d) =>
        [d.name, d.id, d.model, d.group].some((v) => (v || '').toLowerCase().includes(f)),
      )
    : devices.slice()
  if (status === 'online') out = out.filter((d) => d.online)
  else if (status === 'offline') out = out.filter((d) => !d.online)
  // 在线优先:离线的沉底。几十台里只有几台在线时,不排的话在线那几台散落在各处,
  // 而人真正要操作的永远是在线的。同状态内保持原有顺序(稳定排序)。
  if (onlineFirst) out.sort((a, b) => Number(b.online) - Number(a.online))
  return out
}

// targets 操控目标:键鼠同步开且有选中 → 当前设备 + 所有已选;否则仅当前设备。
export function targets(): string[] {
  const st = useStore.getState()
  if (st.syncKM && st.selected.size) {
    return [...new Set([st.openId, ...st.selected])].filter(Boolean) as string[]
  }
  return st.openId ? [st.openId] : []
}

function handleJSON(m: any, set: any, get: any) {
  switch (m.type) {
    case 'devices':
      set({ devices: m.devices || [] })
      break
    case 'tasks':
      set({ jobs: Array.isArray(m.jobs) ? m.jobs : [] })
      break
    case 'log':
      if (!m.log) return
      set((st: Store) => {
        const logs = pushLog(st.logs, m.log)
        const devLogs = st.openId && m.log.deviceId === st.openId ? pushLog(st.devLogs, m.log) : st.devLogs
        return { logs, devLogs, chats: intoChat(st.chats, m.log) }
      })
      break
    case 'logs':
      // 连上来时服务端补发的日志快照。【刻意不过会话解析】——
      // 过了的话,「清空会话」再刷新,对话会从快照里长回来(用户清了它又出现,
      // 比没有清空按钮更糟)。会话现在存本地,见 CHAT_KEY 那段注释。
      set((st: Store) => ({
        logs: (m.logs || []).reduce((a: LogEntry[], e: LogEntry) => pushLog(a, e), st.logs),
      }))
      break
    // AI 任务的运行状态。【收进 store 之后仍然往下传】——
    // 组件里除了"在不在跑"还要用这几条做别的事(比如把结果显示成一行提示)。
    case 'brain_state':
      if (m.deviceId) {
        set((st: Store) => ({
          brainState: { ...st.brainState, [m.deviceId]: m.msg === 'paused' ? 'paused' : 'running' },
        }))
      }
      msgBus.forEach((fn) => fn(m))
      break
    case 'brain_result':
      // 任务收尾(成功/失败/被停):从"在跑"名单里摘掉。
      if (m.deviceId) {
        set((st: Store) => {
          const bs = { ...st.brainState }
          delete bs[m.deviceId]
          return { brainState: bs }
        })
      }
      msgBus.forEach((fn) => fn(m))
      break
    case 'brain_running': {
      // 服务端给的权威名单(逗号分隔,空串=一个都没有)。
      // 【以它为准整表重建】—— 浏览器里的状态只是猜测:刷新过、切过标签页、
      // 别人在另一个浏览器停了任务,都会让本地那份变成假的。
      // 已经是 paused 的保留 paused:brain_running 只回答"在跑吗",不区分暂停。
      const ids = (m.msg || '').split(',').filter(Boolean)
      set((st: Store) => {
        const bs: Record<string, 'running' | 'paused'> = {}
        ids.forEach((id: string) => { bs[id] = st.brainState[id] === 'paused' ? 'paused' : 'running' })
        return { brainState: bs }
      })
      msgBus.forEach((fn) => fn(m))
      break
    }
    default:
      // task_result / yolo_result / findtap_result 等交给详情组件通过 msgBus 消费(见下)。
      msgBus.forEach((fn) => fn(m))
  }
}

function handleBinary(bytes: Uint8Array, get: any, set: any) {
  if (bytes.length < 2) return
  const type = bytes[0]
  const idLen = bytes[1]
  const id = new TextDecoder().decode(bytes.subarray(2, 2 + idLen))
  const payload = bytes.subarray(2 + idLen)
  if (type === 0x01) {
    const url = URL.createObjectURL(new Blob([payload as BlobPart]))
    set((st: Store) => {
      const old = st.thumbs[id]
      if (old) URL.revokeObjectURL(old)
      return { thumbs: { ...st.thumbs, [id]: url } }
    })
  } else if (type === 0x00) {
    if (id === (get() as Store).openId && videoSink) videoSink(payload)
  }
}

// 轻量消息总线:详情面板订阅它拿 task_result/brain_result/yolo_result 等。
type MsgFn = (m: any) => void
const msgBus = new Set<MsgFn>()
export function onServerMsg(fn: MsgFn): () => void {
  msgBus.add(fn)
  return () => msgBus.delete(fn)
}

// taskOf 取某台设备当前(最近一次)的任务。
// jobs 服务端按新→旧排,取第一个命中的即为该设备最新状态。
export function taskOf(jobs: Job[], deviceId: string): { job: Job; task: DevTask } | null {
  for (const j of jobs) {
    for (const t of j.tasks || []) {
      if (t.deviceId === deviceId) return { job: j, task: t }
    }
  }
  return null
}

// 任务状态 → 展示用文案/样式类(设备卡片角标与设备墙共用同一套配色)
export const TASK_META: Record<TaskState, { label: string; cls: string }> = {
  pending: { label: '排队', cls: 'tw-pending' },
  running: { label: '执行中', cls: 'tw-running' },
  ok: { label: '待验证', cls: 'tw-ok' },
  fail: { label: '失败', cls: 'tw-fail' },
  paused: { label: '已接管', cls: 'tw-paused' },
}

// can 判断当前身份有没有某个权限点。
//
// 【只用于界面显隐】—— 服务端那三个执行点才是真正拦人的地方。
// 组件里统一用它,不要各自去翻 me.perms:那样加一个权限点要改 N 处。
export function can(p: string): boolean {
  const me = useStore.getState().me
  if (!me) return false
  return (me.perms || []).includes(p)
}

// usePerm 是 can 的 hook 版:身份变了组件会自动重渲染。
// 组件里优先用它 —— can() 是快照,拿到的是调用那一刻的值,不会跟着更新。
export function usePerm(p: string): boolean {
  return useStore((s) => (s.me?.perms || []).includes(p))
}

