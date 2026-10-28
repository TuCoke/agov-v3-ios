import { useEffect, useRef } from 'react'
import { useStore, assetURL } from '../../app/store'
import type { PickMaterial } from '../materials/MaterialPicker'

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
  attached,
  flowName,
  onOpenPicker,
  onRemoveAttached,
}: {
  value: string
  onChange: (v: string) => void
  onSend: () => void
  disabled?: boolean
  placeholder: string
  periodic: boolean
  onPeriodic: (v: boolean) => void
  targetHint?: string
  // ---- 素材挂载(可选;只有单设备会话传,群发面板不传 → 这套 UI 不出现)----
  // 挂了素材,发送就走【确定性派发 /api/dispatch】而不是 brain —— 见 ChatPanel.run。
  attached?: PickMaterial[]
  flowName?: string
  onOpenPicker?: () => void
  onRemoveAttached?: (id: string) => void
}) {
  const hasAttached = !!attached?.length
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
      {/* 素材行 —— 放在【输入框上方】,不占底部发送键那一行(不然发送键被挤得难找,用户反馈过)。
          左边一个"🖼素材"入口常驻,后面跟挂上的缩略图小卡(照 ChatGPT/Claude 挂附件那套)。
          只在单设备会话出现(onOpenPicker 由它传;群发面板不传)。 */}
      {onOpenPicker && (
        <div className="ctray">
          <button
            className={'ctray-add' + (hasAttached ? ' on' : '')}
            title="从素材库挑内容;挂上后点发送 = 交给 AI 学/回放发布"
            onClick={onOpenPicker}
          >
            🖼 素材{hasAttached ? ` (${attached!.length})` : ''}
          </button>
          {attached?.map((m) => (
            <span className="ctray-chip" key={m.id} title={m.title}>
              {m.images?.[0] ? <img src={assetURL(m.images[0])} alt="" /> : <span className="ctray-noimg">▦</span>}
              <span className="ctray-name">{m.title}</span>
              <button className="ctray-x" title="移除" onClick={() => onRemoveAttached?.(m.id)}>
                ×
              </button>
            </span>
          ))}
        </div>
      )}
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
        {/* 素材入口已移到输入框上方那一行(见上面的 .ctray),不再占这条发送键行 */}
        <span className="spacer" />
        {targetHint && <span className="ctarget">{hasAttached ? '发布这台' : targetHint}</span>}
        <button
          className="chat-send"
          disabled={disabled || (!value.trim() && !hasAttached)}
          onClick={onSend}
          title={hasAttached ? '派发发布(Enter)' : '发送(Enter)'}
        >
          ➤
        </button>
      </div>
    </div>
  )
}
