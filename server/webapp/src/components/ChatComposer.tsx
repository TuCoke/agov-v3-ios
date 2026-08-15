import { useEffect, useRef } from 'react'
import { useStore } from '../store'

// 聊天输入框。外层群发面板和设备详情的会话【共用这一个】——
// 两处各写一遍的话,快捷键、自动长高、禁用文案迟早不一致,而这是每天都要按几十次的东西。
//
// 交互照市面上通行的那套(ChatGPT / Claude / 飞书):
//   · 输入框【自动长高】:一行起,内容多了自己长,到 180px 封顶后内部滚动
//     —— 固定 rows 的框写长指令时只能看到三行,而 AI 指令经常是一段话
//   · Enter 发送、Shift+Enter 换行(不是反过来:这里主要动作是"发出去")
//   · 工具行【在框里面】,不是框外面一排按钮:模型选择、周期开关、目标提示、发送
//   · 发送键是圆的、在右下角
//   · 禁用时把【为什么】写在 placeholder 里,而不是让人对着一个灰按钮猜
export function ChatComposer({
  value,
  onChange,
  onSend,
  disabled,
  placeholder,
  periodic,
  onPeriodic,
  targetHint,
}: {
  value: string
  onChange: (v: string) => void
  onSend: () => void
  disabled?: boolean
  placeholder: string
  periodic: boolean
  onPeriodic: (v: boolean) => void
  targetHint?: string
}) {
  const ta = useRef<HTMLTextAreaElement>(null)
  const models = useStore((s) => s.models)
  const modelId = useStore((s) => s.modelId)
  const setModelId = useStore((s) => s.setModelId)
  const setView = useStore((s) => s.setView)
  const canEdit = useStore((s) => s.modelsCanEdit)

  // 自动长高。必须先把 height 置成 auto 再读 scrollHeight ——
  // 不置的话 scrollHeight 会被上一次设定的高度撑住,只会越来越高、永不回落。
  useEffect(() => {
    const el = ta.current
    if (!el) return
    el.style.height = 'auto'
    el.style.height = Math.min(el.scrollHeight, 180) + 'px'
  }, [value])

  const def = models.find((m) => m.isDefault) || models[0]

  return (
    <div className={'composer' + (disabled ? ' off' : '')}>
      <textarea
        ref={ta}
        rows={1}
        value={value}
        placeholder={placeholder}
        disabled={disabled}
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
            // isComposing:中文输入法选词时按回车是【上屏】,不是发送。
            // 不判这一下,打中文时每次选词都会把半截句子发出去。
            e.preventDefault()
            onSend()
          }
        }}
      />
      <div className="composer-bar">
        {/* 模型选择器就放在输入框里 —— 和市面上的聊天产品一致(模型名紧挨着输入框,
            随手可切)。一个模型都没配时不摆一个空下拉,直接给一条能点的提示:
            空下拉只会让人反复点它,而真正要做的事是去配一个。 */}
        {models.length > 0 ? (
          <select
            className="cmodel-sel"
            value={modelId}
            title="这次用哪个模型。换模型只影响接下来发出去的任务,不影响正在跑的。"
            onChange={(e) => setModelId(e.target.value)}
          >
            <option value="">🧠 默认{def ? `(${def.name})` : ''}</option>
            {models.map((m) => (
              <option key={m.id} value={m.id}>
                {m.shared ? '🌐 ' : ''}
                {m.name}
              </option>
            ))}
          </select>
        ) : canEdit ? (
          <button className="chip warn" title="还没有配置模型,点这里去配一个" onClick={() => setView('models')}>
            ⚠ 模型未配置
          </button>
        ) : (
          <span className="cmodel" title="联系管理员在「模型」页里配置">🧠 模型未配置</span>
        )}
        <button
          className={'chip' + (periodic ? ' on' : '')}
          title="周期/持续模式:重复动作不判定为无进展,要手动停止(养号、循环刷这类任务用)"
          onClick={() => onPeriodic(!periodic)}
        >
          🔁 周期
        </button>
        <span className="spacer" />
        {targetHint && <span className="ctarget">{targetHint}</span>}
        <button className="chat-send" disabled={disabled || !value.trim()} onClick={onSend} title="发送(Enter)">
          ➤
        </button>
      </div>
    </div>
  )
}
