import { useEffect, useRef, useState } from 'react'
import { useStore } from '../../app/store'
import { ChatComposer } from './ChatComposer'
import { MaterialPicker, type PickMaterial, type PubType, type PubFinish } from '../materials/MaterialPicker'

import { labelOf } from '../../shared/platforms'
import type { BrainState } from '../../shared/types'

// 设备详情右侧的 AI 会话面板 —— 原来的「🤖 AI 执行(MCP·多步)」textarea 变成对话。
//
// 【为什么值得改成对话】原来:填一段话、点执行,然后去左边那栏日志里一行行找
// 🧠 开头的行,自己在脑子里把"想了什么 / 做了什么 / 成没成"拼起来。
// 对话形态把这三样按步骤摆好,而这本来就是模型的输出结构(think → 动作 → 结果)。
//
// 【这一版是"单轮"的,界面上必须如实说】brain 每次执行都是独立任务:
// State.History 只在本次执行内保留最近 8 个动作,任务结束即清空。所以第二条指令
// 【不知道】第一条干了什么。装成连续对话是在骗人 —— 每条用户指令上面画一条
// 「新任务」分隔线,让人一眼看出上下文是断的。真多轮要改服务端的 prompt 组装
// (而且要先读 autoglm-phone 的官方多轮格式),那是独立的下一步。
//
// 【运行状态读 store,不自己存】外层群发面板也要显示同一批设备的状态,
// 两处各存一份必然打脸(见 store.brainState 的注释)。
export function ChatPanel({ deviceId }: { deviceId: string }) {
  const send = useStore((s) => s.send)
  const runBrain = useStore((s) => s.runBrain)
  const chats = useStore((s) => s.chats[deviceId])
  const clearChat = useStore((s) => s.clearChat)
  const noteChat = useStore((s) => s.noteChat)
  // 有没有可用模型看列表,不看 me.model —— me.model 只是"默认那条的模型名",
  // 而用户可能在下拉里选了另一条。列表空才是真的发不出去。
  const hasModel = useStore((s) => s.models.length > 0)
  // 不在 brainState 里 = 空闲。
  // 【类型标在 selector 上,不是标在 const 上】const 上标了也没用:
  // brainState 的值类型不含 undefined,TS 认为 `|| 'idle'` 那半边永远走不到,
  // 于是把类型收窄成 running|paused,后面每处和 'idle' 的比较都被判成"永假比较"。
  const state = useStore((s): BrainState => s.brainState[deviceId] || 'idle')
  const [input, setInput] = useState('')
  const [periodic, setPeriodic] = useState(false)
  // 挂载的素材 + 发布类型(图文/文字/视频)+ 末尾动作(草稿/发布),都在挑素材时选定。
  const [attached, setAttached] = useState<PickMaterial[]>([])
  const [pubType, setPubType] = useState<PubType>('图文')
  const [pubFinish, setPubFinish] = useState<PubFinish>('草稿')
  const [pickerOpen, setPickerOpen] = useState(false)
  const [dispatching, setDispatching] = useState(false)
  // 哪些 AI 气泡的"思考"被展开了。默认只显示头两行(见 .think.clip),点一下看全文 ——
  // 模型每步吐一整段"我看到…我需要…让我点击…",全铺出来一屏塞不下几步,而真正要扫的是
  // 动作行(点了哪、成没成)。按消息下标记,够用:展开态是纯前端临时状态,不落库。
  const [openThink, setOpenThink] = useState<Set<number>>(new Set())
  const toggleThink = (i: number) =>
    setOpenThink((s) => {
      const n = new Set(s)
      n.has(i) ? n.delete(i) : n.add(i)
      return n
    })
  const bodyRef = useRef<HTMLDivElement>(null)
  const msgs = chats || []

  // 跟随滚到底。
  //
  // 【依赖必须是 msgs 本身,不能是 msgs.length】—— 这是第一版的 bug:
  // AI 的思考和动作是【往同一个气泡里追加】的(decide/act 改的是最后那条,
  // 见 store.pushChat),数组长度根本不变。所以按 length 依赖只会在
  // "第 N 步"新气泡出现的那一下滚一次,后面长出来的正文一律不跟 ——
  // 表现就是"每次都要自己往下拉才看得到最新的"。
  // pushChat 每次都返回新数组,所以拿 msgs 当依赖是可靠的。
  //
  // 【"是否贴底"要在用户滚动时记下来,不能在追加时才算】第一版在追加后算
  // "距底 < 120px",而一条长思考一次就能撑开两三百像素 —— 一旦超过阈值,
  // 之后永远判成"用户在看历史",跟随就永久失效了。
  // 现在用 onScroll 记 stick:只有用户【真的往上翻】才停跟随,内容长高不影响。
  const stick = useRef(true)
  const onScroll = () => {
    const el = bodyRef.current
    if (!el) return
    stick.current = el.scrollHeight - el.scrollTop - el.clientHeight < 60
  }
  useEffect(() => {
    const el = bodyRef.current
    if (el && stick.current) el.scrollTop = el.scrollHeight
  }, [msgs])
  // 换设备/首次打开:直接贴底,并且恢复跟随(上一台看历史时的状态别带过来)
  useEffect(() => {
    stick.current = true
    const el = bodyRef.current
    if (el) el.scrollTop = el.scrollHeight
  }, [deviceId])

  // 换设备时问一次服务端"到底谁在跑" —— 浏览器里的状态只是猜测:
  // 刷新过就回 idle,而后端任务还在调模型。真相在后端。
  useEffect(() => {
    send({ type: 'brain_running' })
  }, [deviceId, send])

  const run = () => {
    if (state !== 'idle') return
    // 挂了素材 → 走确定性派发(而不是 brain)。发布这种 39 步含相册六个坑的活,
    // LLM 现场做整条通率极低(见 material-dispatch-chat-design),派发是刚验证过的稳路。
    if (attached.length) {
      doDispatch()
      return
    }
    // 【不做本地回显】用户气泡由服务端那条 "🧠 MCP 执行开始: xxx" 日志生成。
    // 这样另一个人在别的浏览器发起的任务,这边也看得见;本地回显反而只有自己能看到。
    if (runBrain([deviceId], input, periodic) > 0) setInput('')
  }

  // 发布:素材 + 平台 + 类型 → 服务端查出对应流程 → /api/dispatch(确定性回放 + 卡住自愈)。
  // 类型在挑素材时已选定,入口路径定死,AI 不在岔路口猜。
  // 跑到发布页停住(流程里的提交步默认禁用),不真发。
  const doDispatch = async () => {
    if (!attached.length || dispatching) return
    const n = attached.length
    // 平台取自素材自己标的(挑素材那步已按平台限定了可选类型,所以这里必然对得上)。
    const platform = attached[0].platforms?.[0] ?? ''
    const platLabel = platform ? labelOf(platform) : '未知平台'
    // 发布是公开、不可逆的,确认语要重一些;存草稿只是存草稿箱(可删)。
    const warn =
      pubFinish === '发布'
        ? `确认【直接发布】${n} 条素材(${platLabel}·${pubType})到账号?内容会公开,只能手动删。`
        : `把 ${n} 条素材(${platLabel}·${pubType})存成草稿?(存草稿箱,可删,不公开)`
    if (!confirm(warn)) return
    setDispatching(true)
    try {
      // 【不再传 flow 名】原来这里查一张写死在前端的 类型→流程名 表,
      // 三条全是小红书 —— 挑一条闲鱼素材点发布,照样去开小红书。
      // 现在只报"什么平台、发什么",由服务端在流程库里查(dispatch.resolveFlow)。
      const r = await fetch('/api/dispatch', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify({
          materialIds: attached.map((m) => m.id),
          deviceIds: [deviceId],
          platform,
          type: pubType,
          finish: pubFinish,
          pair: 'each',
        }),
      })
      if (!r.ok) throw new Error((await r.text()).trim() || 'HTTP ' + r.status)
      noteChat(deviceId, `▶ 已派发 ${n} 条素材(${pubType}·${pubFinish})→ 进度看下方「本机日志」`, 'done')
      setAttached([])
    } catch (e: any) {
      noteChat(deviceId, `派发失败:${String(e.message || e)}`, 'err')
    } finally {
      setDispatching(false)
    }
  }
  const pauseResume = () => {
    if (state === 'running') send({ type: 'brain_pause', deviceId })
    else if (state === 'paused') send({ type: 'brain_resume', deviceId })
  }
  // 停止按钮【永远可点】:brainState 是服务端同步过来的,但网络/刷新都可能让它短暂失真,
  // 按它 disabled 会出现"任务在跑却停不下来"。多发一条无效的停止没有副作用。
  const stop = () => send({ type: 'brain_stop', deviceId })

  return (
    <div className="chat">
      <div className="chat-head">
        <span className="cm">🧠 对话</span>
        <span className="spacer" />
        {!!msgs.length && (
          <button className="chat-clear" title="只清这台设备的对话显示,服务端日志不动" onClick={() => clearChat(deviceId)}>
            ⟲ 清空会话
          </button>
        )}
      </div>

      <div className="chat-body" ref={bodyRef} onScroll={onScroll}>
        {!msgs.length && (
          <div className="chat-empty">
            <div className="ghost">👻</div>
            <p>说一句话,它自己在这台手机上做</p>
            <p className="dim">例如:打开浏览器搜杭州天气,再把结果记到便签里</p>
            {!hasModel && <p className="warn-t">还没有配置模型,现在发不出去 —— 到侧栏「模型」页里加一个</p>}
          </div>
        )}
        {msgs.map((m, i) => {
          if (m.role === 'user') {
            return (
              <div key={i}>
                {/* 【新任务分隔线】不是装饰:上下文到这里断了,模型不知道上面发生过什么 */}
                <div className="chat-sep"><span>新任务{m.kind === 'periodic' ? ' · 周期模式' : ''}</span></div>
                <div className="bub user">{m.text}</div>
              </div>
            )
          }
          if (m.role === 'ai') {
            const open = openThink.has(i)
            return (
              <div key={i} className="bub ai">
                {m.step ? <b className="stepno">第 {m.step} 步</b> : null}
                {m.text && (
                  <div
                    className={'think' + (open ? ' open' : ' clip')}
                    title={open ? '点击收起' : '点击展开完整思考'}
                    onClick={() => toggleThink(i)}
                  >
                    {m.text}
                  </div>
                )}
                {(m.acts || []).map((a, k) => {
                  const ret = a.startsWith('→')
                  // 隐藏那串丑坐标 json(如 tap {"x":0.9329329...,"y":0.056...}):工具调用行只要
                  // 带 {…} 参数就不显示 —— 紧跟的 → 结果行已带工具名和【可读】坐标 (0.933, 0.056)。
                  // 非 json 的调用(input_text "美食" 这种)保留,那是有用信息、也不丑。
                  if (!ret && /\{[\s\S]*\}/.test(a)) return null
                  return (
                    <div key={k} className={'act' + (ret ? ' ret' : '')}>
                      {ret ? a : '▸ ' + a}
                    </div>
                  )
                })}
              </div>
            )
          }
          return <div key={i} className={'bub sys ' + (m.kind || '')}>{m.text}</div>
        })}
      </div>

      {state !== 'idle' && (
        <div className="chat-status">
          <span className={'dot ' + state} />
          {state === 'paused' ? '已暂停(人工接管中)' : '执行中…'}
          <span className="spacer" />
          <button className="btn" onClick={pauseResume}>{state === 'paused' ? '继续' : '暂停'}</button>
          <button className="btn danger" onClick={stop}>停止</button>
        </div>
      )}

      <ChatComposer
        value={input}
        onChange={setInput}
        onSend={run}
        disabled={state !== 'idle' || dispatching}
        placeholder={
          state !== 'idle'
            ? '任务进行中,先停止再发新指令'
            : attached.length
              ? `已挂 ${attached.length} 条素材(${pubType}·${pubFinish})—— 点 ➤ 执行`
              : '说一句话,它自己在这台手机上做…(Enter 发送,Shift+Enter 换行)'
        }
        periodic={periodic}
        onPeriodic={setPeriodic}
        targetHint="发给这台"
        attached={attached}
        onOpenPicker={() => setPickerOpen(true)}
        onRemoveAttached={(id) => setAttached((a) => a.filter((m) => m.id !== id))}
      />

      <MaterialPicker
        opened={pickerOpen}
        onClose={() => setPickerOpen(false)}
        onConfirm={(mats, type, finish) => {
          setAttached(mats)
          setPubType(type)
          setPubFinish(finish)
          setPickerOpen(false)
        }}
      />
    </div>
  )
}
