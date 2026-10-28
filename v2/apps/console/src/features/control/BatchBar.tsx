import { useEffect, useMemo, useState } from 'react'
import { Button, Modal, Select, Textarea } from '@mantine/core'
import { useMediaQuery } from '@mantine/hooks'
import { useStore } from '../../app/store'
import type { Flow } from '../../shared/types'

// 批量动作条:勾选了设备才出现的"上下文工具条"(仿 Gmail 批量条)。
// 全走现成路由:开App=launch(服务端解析包名+fanout);其余=batch(任意cmd fanout到N台)。
//
// 「跑脚本」也在这里 —— 设备已经勾好了,再去别的页面重选一遍很蠢。
// 派发后每台的进度直接显示在设备卡片角标上。
export function BatchBar() {
  const selected = useStore((s) => s.selected)
  const selectAll = useStore((s) => s.selectAll)
  const send = useStore((s) => s.send)
  const jobs = useStore((s) => s.jobs)
  const [app, setApp] = useState('')
  const [runOpen, setRunOpen] = useState(false)

  const n = selected.size
  if (!n) return null // 没选就不占地方

  const ids = () => [...selected]
  const batch = (cmd: Record<string, unknown>) => send({ type: 'batch', deviceIds: ids(), cmd })
  const openApp = () => {
    const v = app.trim()
    if (!v) return
    send({ type: 'launch', app: v, deviceIds: ids() }) // launch 路由会 ResolvePackage
  }
  const restartAgent = () => {
    if (confirm(`重启这 ${n} 台的 agent?(由看护自动重拉,约 2 秒恢复)`)) batch({ cmd: 'restart_agent' })
  }
  const running = jobs.find((j) => j.state === 'running')

  return (
    <>
      <div className="batchbar">
        <span className="bcount">已选 {n} 台</span>
        <button className="btn" onClick={() => selectAll(false)}>清空</button>
        <span className="sep" />
        <button className="btn primary" onClick={() => setRunOpen(true)}>▶ 跑脚本</button>
        {running && (
          <button className="btn" title="停止当前这批任务" onClick={() => send({ type: 'task_stop', jobId: running.id })}>
            停止任务
          </button>
        )}
        <span className="sep" />
        <input
          className="search"
          style={{ width: 150 }}
          value={app}
          onChange={(e) => setApp(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && openApp()}
          placeholder="App名/包名,如 微信"
        />
        <button className="btn" onClick={openApp}>开App</button>
        <span className="sep" />
        <button className="btn" onClick={() => batch({ cmd: 'wake' })}>亮屏</button>
        <button className="btn" onClick={() => batch({ cmd: 'sleep' })}>息屏</button>
        <button className="btn" title="立即刷新已选AI员工的缩略图快照" onClick={() => batch({ cmd: 'snap' })}>截屏刷新</button>
        <span className="spacer" />
        <button className="btn" title="重启选中AI员工的 agent(看护自动重拉)" onClick={restartAgent}>重启agent</button>
      </div>

      <RunFlowModal
        opened={runOpen}
        onClose={() => setRunOpen(false)}
        count={n}
        onSend={(flow, varName, contents) => {
          send({ type: 'task_create', flow, varName, deviceIds: ids(), contents })
          setRunOpen(false)
        }}
      />
    </>
  )
}

// 跑脚本弹窗:设备在外面已经选好了,这里只需要"脚本 + 内容"。
function RunFlowModal({
  opened,
  onClose,
  count,
  onSend,
}: {
  opened: boolean
  onClose: () => void
  count: number
  onSend: (flow: string, varName: string, contents: string[]) => void
}) {
  const [flows, setFlows] = useState<Flow[]>([])
  const [flowName, setFlowName] = useState<string | null>(null)
  const [text, setText] = useState('')
  const isMobile = useMediaQuery('(max-width: 720px)') ?? false

  useEffect(() => {
    if (!opened) return
    fetch('/api/flows')
      .then((r) => r.json())
      .then((d) => setFlows(Array.isArray(d) ? d : []))
      .catch(() => setFlows([]))
  }, [opened])

  const contents = useMemo(() => text.split('\n').map((s) => s.trim()).filter(Boolean), [text])
  const flow = flows.find((f) => f.名称 === flowName)
  const varName = flow?.变量?.[0] || ''
  const needContent = !!varName
  // 一对一,用完即止:内容不够就少跑几台,不重复(发布类场景重复内容是大忌)
  const willRun = needContent ? Math.min(count, contents.length) : count

  return (
    <Modal
      opened={opened}
      onClose={onClose}
      title={`跑脚本 · 已选 ${count} 台`}
      size="lg"
      zIndex={80}
      fullScreen={isMobile}
      styles={{ body: { maxHeight: isMobile ? undefined : '72vh', overflowY: 'auto' } }}
    >
      <div className="nj">
        <label>① 选脚本</label>
        <Select
          placeholder="选择要跑的流程"
          data={flows.map((f) => ({ value: f.名称 || '', label: (f.名称 || '') + (f.应用 ? ' · ' + f.应用 : '') }))}
          value={flowName}
          onChange={setFlowName}
          searchable
        />
        {flow && (
          <div className="dim" style={{ fontSize: 12, marginTop: 4 }}>
            {flow.步骤?.length || 0} 步
            {varName ? ` · 内容会注入变量「${varName}」` : ' · 该脚本没有变量槽,直接跑'}
          </div>
        )}

        {needContent && (
          <>
            <label style={{ marginTop: 12 }}>② 内容池 <span className="dim">(一行一条,按顺序一对一分给AI员工)</span></label>
            <Textarea
              autosize
              minRows={4}
              maxRows={10}
              value={text}
              onChange={(e) => setText(e.currentTarget.value)}
              placeholder={'今天去了城郊那家咖啡馆\n新买的相机第一次出片\n周末爬山记录'}
            />
          </>
        )}

        <div className="njsum">
          {needContent ? (
            <>
              已选 <b>{count}</b> 台 × <b>{contents.length}</b> 条内容 → 将派发 <b className="c-ok">{willRun}</b> 台
              {count > contents.length && contents.length > 0 && (
                <span className="c-warn"> (内容不够,多出的 {count - contents.length} 台不派发)</span>
              )}
            </>
          ) : (
            <>将在 <b className="c-ok">{count}</b> 台上执行(该脚本不需要内容)</>
          )}
        </div>

        <div className="njactions">
          <Button variant="default" onClick={onClose}>取消</Button>
          <Button disabled={!flowName || willRun === 0} onClick={() => onSend(flowName!, varName, contents)}>
            派发 {willRun} 台
          </Button>
        </div>
      </div>
    </Modal>
  )
}
