import { useEffect, useState } from 'react'
import { Button, Modal, PasswordInput, Select, TextInput, Textarea } from '@mantine/core'
import { useStore, type LLMModel } from '../../app/store'

// 模型管理:配置可用的大模型,在对话框里选。
//
// 【为什么要有这一页】原来模型配置是服务端的一个 llm.env 文件,经环境变量全局生效。
// 于是:只能有一个模型、换模型必须重启(重启会掐掉所有在跑的任务)、
// 所有租户共用一把 key。现在存库、按租户隔离、随时改随时生效。
//
// 【为什么必须有「测试」按钮】配错模型有四种原因(连不上 / key 错 / 模型名错 / 不认图片),
// 而它们在业务日志里长得一模一样,都是"AI 执行失败"。没有自检的话,用户只能靠
// 真机反复试错来排除,每次还要占一台设备几分钟。尤其是最后一种 ——
// 纯文本模型会【收下】带图的请求然后忽略图,不测根本发现不了,
// 表现成"每一步都点空",看起来完全像是设备坏了。

// 常见服务商的接口地址。【填错地址是最高频的配置错误】——
// 让人从零手打一个 URL,少个 /v1、多个 /chat/completions 都会变成 404,
// 而 404 又和"模型名写错"长得一模一样。选一下就不会错。
const PRESETS = [
  { value: 'https://open.bigmodel.cn/api/paas/v4', label: '智谱 GLM · open.bigmodel.cn', models: 'autoglm-phone / glm-4.6v' },
  { value: 'https://dashscope.aliyuncs.com/compatible-mode/v1', label: '阿里百炼(通义) · dashscope', models: 'qwen3-vl-plus' },
  { value: 'https://api.deepseek.com/v1', label: 'DeepSeek · api.deepseek.com', models: 'deepseek-chat(不能看图)' },
  { value: 'https://api.moonshot.cn/v1', label: '月之暗面 Kimi · api.moonshot.cn', models: 'moonshot-v1-8k-vision-preview' },
  { value: 'https://api.openai.com/v1', label: 'OpenAI · api.openai.com', models: 'gpt-4o' },
]

type Probe = {
  ok: boolean
  stage: string
  message: string
  latencyMs: number
  reply?: string
  /// yes = 确认能看图 · no = 确认不能 · unknown = 这次没测出来(限流/对方 5xx/超时)。
  /// 【unknown 必须和 no 分开】:把网络抖动算成"不支持",用户会去换一个本来好好的模型。
  visionState: 'yes' | 'no' | 'unknown'
  visionMessage?: string
}

export function Models() {
  const models = useStore((s) => s.models)
  const canEdit = useStore((s) => s.modelsCanEdit)
  const canShare = useStore((s) => s.modelsCanShare)
  const loadModels = useStore((s) => s.loadModels)
  const [err, setErr] = useState('')
  const [editing, setEditing] = useState<LLMModel | null>(null)
  const [adding, setAdding] = useState(false)
  // 每条的自检结果,按 id 存 —— 测完留在行上,而不是弹一个看完就没的提示:
  // 用户测完往往要照着结果去改配置,提示消失了就得重测一遍。
  const [probes, setProbes] = useState<Record<string, Probe | 'running'>>({})

  useEffect(() => { void loadModels() }, [loadModels])

  const test = async (m: LLMModel) => {
    setProbes((p) => ({ ...p, [m.id]: 'running' }))
    try {
      const r = await fetch('/api/models/test', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: m.id }),
      })
      if (!r.ok) throw new Error((await r.text()).trim() || 'HTTP ' + r.status)
      const res: Probe = await r.json()
      setProbes((p) => ({ ...p, [m.id]: res }))
    } catch (e) {
      setProbes((p) => ({ ...p, [m.id]: { ok: false, stage: 'reach', message: String((e as Error).message || e), latencyMs: 0, visionState: 'unknown' } }))
    }
  }

  const remove = async (m: LLMModel) => {
    if (!confirm(`删除模型「${m.name}」?\n正在用它的任务会跑完,之后发的会回落到默认模型。`)) return
    const q = '/api/models?id=' + encodeURIComponent(m.id) + (m.shared ? '&shared=1' : '')
    const r = await fetch(q, { method: 'DELETE' })
    if (!r.ok) { setErr((await r.text()).trim() || '删除失败'); return }
    setErr('')
    void loadModels()
  }

  const setDefault = async (m: LLMModel) => {
    const r = await fetch('/api/models/default?id=' + encodeURIComponent(m.id), { method: 'POST' })
    if (!r.ok) { setErr((await r.text()).trim() || '设置失败'); return }
    setErr('')
    void loadModels()
  }

  return (
    <div className="page">
      <div className="page-head">
        <div>
          <h2 className="page-title">模型</h2>
          <p className="page-sub">
            配置可用的大模型,在<b>对话框左下角</b>随时切换。改完<b>立刻生效</b>,不用重启。
          </p>
          <p className="page-sub">
            {models.length} 个可用 · 新配一条<b>先点「测试」再保存</b> —— 配错的四种原因在日志里长得一模一样
          </p>
        </div>
        {canEdit && <Button size="xs" onClick={() => setAdding(true)}>+ 添加模型</Button>}
      </div>

      {err && <div className="page-err">{err}</div>}

      <div className="tablewrap">
        <table className="dtable">
          <thead>
            <tr>
              <th>名称</th><th>模型名</th><th>接口地址</th><th>API Key</th>
              <th style={{ width: 260 }}>自检</th><th style={{ width: 210 }}>操作</th>
            </tr>
          </thead>
          <tbody>
            {models.map((m) => {
              const p = probes[m.id]
              return (
                <tr key={m.id}>
                  <td>
                    <b>{m.name}</b>
                    {/* 「默认」标的是【实际会被用到的那条】,不是库里那个标记 ——
                        自己的默认和平台公共默认是分开算的,直接透出来会同时出现两个"默认"。 */}
                    {m.isDefault && <span className="minipill" title="不选模型时用的就是它">默认</span>}
                    {/* 公共模型要标出来:它是平台配的兜底,客户改不了 ——
                        不标的话客户会对着一条自己没法编辑的记录反复点。 */}
                    {m.shared && <span className="minipill" title="平台配置的公共模型,所有账号可用">公共</span>}
                    {m.note && <div className="dim" style={{ fontSize: 11.5 }}>{m.note}</div>}
                  </td>
                  <td className="mono">{m.model}</td>
                  <td className="mono dim" style={{ fontSize: 11.5, wordBreak: 'break-all' }}>{m.baseUrl}</td>
                  <td className="mono dim">{m.hasKey ? `••••${m.keyTail || ''}` : <span className="warn-t">未设置</span>}</td>
                  <td>{probeCell(p)}</td>
                  <td>
                    <Button size="compact-xs" variant="default" onClick={() => void test(m)}>测试</Button>
                    {canEdit && !m.isDefault && !m.shared && (
                      <Button size="compact-xs" variant="default" ml={6} onClick={() => void setDefault(m)}>设为默认</Button>
                    )}
                    {canEdit && (!m.shared || canShare) && (
                      <>
                        <Button size="compact-xs" variant="default" ml={6} onClick={() => setEditing(m)}>编辑</Button>
                        <Button size="compact-xs" variant="default" color="red" ml={6} onClick={() => void remove(m)}>删除</Button>
                      </>
                    )}
                  </td>
                </tr>
              )
            })}
            {!models.length && (
              <tr><td colSpan={6} className="dim" style={{ textAlign: 'center', padding: 28 }}>
                还没有配置模型 —— AI 执行和视觉定位都不可用
              </td></tr>
            )}
          </tbody>
        </table>
      </div>

      <p className="page-note">
        接口地址填到 <b>/v1</b> 或 <b>/v4</b> 这一层就行,<b>不要带 /chat/completions</b> —— 带了会 404,
        而 404 和"模型名写错"报的是同一个错。
        <br />
        API Key 加密存库,存进去<b>就再也读不出来</b>(界面上只显示尾四位)。改名字/换端点时 Key 留空即可保留原来那把。
        <br />
        要驱动手机的模型<b>必须能看图</b>。自检会发一张纯色图去问它颜色 —— 答不上来的模型只能拿来写文案。
        <br />
        标着<b>「默认」</b>的是<b>不选模型时实际会用的那条</b>。自己配的排在公共模型前面,所以配了自己的就一定用自己的。
      </p>

      {adding && <ModelForm canShare={canShare} onClose={() => setAdding(false)} onDone={() => { setAdding(false); void loadModels() }} />}
      {editing && <ModelForm model={editing} canShare={canShare} onClose={() => setEditing(null)} onDone={() => { setEditing(null); void loadModels() }} />}
    </div>
  )
}

// probeCell 把自检结果画成一格。【分阶段显示,不是一个对勾】——
// 全部价值就在于说清楚"错在哪一步、该改什么"。
function probeCell(p: Probe | 'running' | undefined) {
  if (!p) return <span className="dim" style={{ fontSize: 11.5 }}>未测</span>
  if (p === 'running') return <span className="dim" style={{ fontSize: 11.5 }}>测试中…</span>
  if (!p.ok) {
    return (
      <div className="warn-t" style={{ fontSize: 11.5, lineHeight: 1.45 }}>
        <b>{stageName(p.stage)}</b>
        <div>{p.message}</div>
      </div>
    )
  }
  return (
    <div style={{ fontSize: 11.5, lineHeight: 1.45 }}>
      <span className="pill role">连通 {p.latencyMs} ms</span>
      {p.visionState === 'yes' && <span className="minipill">能看图</span>}
      {p.visionState === 'no' && <span className="minipill warn-t" title={p.visionMessage}>不能看图</span>}
      {p.visionState === 'unknown' && <span className="minipill warn-t" title={p.visionMessage}>看图没测出来</span>}
      {p.visionState !== 'yes' && <div className="warn-t">{p.visionMessage}</div>}
    </div>
  )
}

function stageName(stage: string) {
  switch (stage) {
    case 'reach': return '连不上'
    case 'auth': return 'Key 不对'
    case 'model': return '模型名或地址不对'
    case 'request': return '请求被拒绝'
    case 'quota': return '限流/余额不足'
    case 'server': return '对方服务出错'
    case 'protocol': return '不是 OpenAI 兼容接口'
    default: return '失败'
  }
}

function ModelForm({ model, canShare, onClose, onDone }: {
  model?: LLMModel; canShare: boolean; onClose: () => void; onDone: () => void
}) {
  const isEdit = !!model
  const [name, setName] = useState(model?.name || '')
  const [baseUrl, setBaseUrl] = useState(model?.baseUrl || PRESETS[0].value)
  const [modelName, setModelName] = useState(model?.model || '')
  const [apiKey, setApiKey] = useState('')
  const [note, setNote] = useState(model?.note || '')
  const [shared, setShared] = useState(model?.shared || false)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const [probe, setProbe] = useState<Probe | 'running' | null>(null)

  const preset = PRESETS.find((p) => p.value === baseUrl)

  // 【先测再存】是这个表单的主张:测试用的是当前框里的值,不需要先保存。
  // 反过来(存了才能测)会在库里留下一堆配错的记录,而用户还以为已经配好了。
  const test = async () => {
    setProbe('running'); setErr('')
    try {
      const r = await fetch('/api/models/test', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: model?.id || '', baseUrl, model: modelName, apiKey }),
      })
      if (!r.ok) throw new Error((await r.text()).trim() || 'HTTP ' + r.status)
      setProbe(await r.json())
    } catch (e) {
      setProbe({ ok: false, stage: 'reach', message: String((e as Error).message || e), latencyMs: 0, visionState: 'unknown' })
    }
  }

  const submit = async () => {
    setBusy(true); setErr('')
    try {
      const r = await fetch('/api/models', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: model?.id || '', name, baseUrl, model: modelName, apiKey, note, shared }),
      })
      if (!r.ok) throw new Error((await r.text()).trim() || '保存失败')
      onDone()
    } catch (e) {
      setErr(String((e as Error).message || e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal opened onClose={onClose} title={isEdit ? `编辑「${model!.name}」` : '添加模型'} centered size="lg">
      <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
        <TextInput
          label="名称" placeholder="手机专训" value={name} required
          description="给人看的名字,对话框的下拉里显示的就是它"
          onChange={(e) => setName(e.currentTarget.value)}
        />
        <Select
          label="接口地址" data={PRESETS.map((p) => ({ value: p.value, label: p.label }))}
          value={PRESETS.some((p) => p.value === baseUrl) ? baseUrl : null}
          placeholder="选一个服务商,或在下面直接改地址"
          description="选一下就不会填错 —— 少个 /v1 或多个 /chat/completions 都会变成 404"
          onChange={(v) => v && setBaseUrl(v)}
        />
        <TextInput
          label="接口地址(可手改)" value={baseUrl} required
          onChange={(e) => setBaseUrl(e.currentTarget.value)}
        />
        <TextInput
          label="模型名" placeholder={preset ? preset.models.split(' / ')[0] : 'autoglm-phone'} value={modelName} required
          description={preset ? `${preset.label.split(' · ')[0]} 常用:${preset.models}` : '要和服务商平台上的名字完全一致'}
          onChange={(e) => setModelName(e.currentTarget.value)}
        />
        <PasswordInput
          label="API Key" value={apiKey}
          placeholder={isEdit ? '留空 = 保留原来那把' : 'sk-…'}
          description={isEdit ? '存进去就读不出来了,只在要换 Key 时才填' : '加密存库,之后界面上只显示尾四位'}
          onChange={(e) => setApiKey(e.currentTarget.value)}
        />
        <Textarea label="备注" placeholder="选填,比如「便宜,拿来写文案」" value={note} autosize minRows={1}
          onChange={(e) => setNote(e.currentTarget.value)} />

        {canShare && (
          <label style={{ display: 'flex', gap: 8, alignItems: 'flex-start', fontSize: 13 }}>
            <input type="checkbox" checked={shared} onChange={(e) => setShared(e.currentTarget.checked)} style={{ marginTop: 3 }} />
            <span>
              设为<b>公共模型</b>
              <div className="dim" style={{ fontSize: 11.5 }}>所有账号都能用它(自己没配模型时的兜底),但只有你能改。</div>
            </span>
          </label>
        )}

        {probe && (
          <div className={'probe-box' + (probe !== 'running' && !probe.ok ? ' bad' : '')}>
            {probe === 'running' ? '测试中…(最多等 60 秒)' : (
              <>
                <b>{probe.ok ? `连通 · ${probe.latencyMs} ms` : stageName(probe.stage)}</b>
                <div style={{ marginTop: 3 }}>{probe.message}</div>
                {probe.ok && probe.visionMessage && (
                  <div style={{ marginTop: 3 }} className={probe.visionState === 'yes' ? '' : 'warn-t'}>{probe.visionMessage}</div>
                )}
                {probe.ok && probe.reply && <div className="dim" style={{ marginTop: 3 }}>模型回了:{probe.reply}</div>}
              </>
            )}
          </div>
        )}

        {err && <div className="page-err">{err}</div>}

        <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
          <Button variant="default" onClick={() => void test()}
            disabled={!baseUrl || !modelName || (!apiKey && !isEdit) || probe === 'running'}
            loading={probe === 'running'}>
            测试
          </Button>
          <span style={{ flex: 1 }} />
          <Button variant="default" onClick={onClose}>取消</Button>
          <Button loading={busy} disabled={!name.trim() || !baseUrl || !modelName.trim() || (!isEdit && !apiKey)} onClick={() => void submit()}>
            保存
          </Button>
        </div>
      </div>
    </Modal>
  )
}
