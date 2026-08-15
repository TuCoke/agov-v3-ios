import { useEffect, useState } from 'react'
import { Button } from '@mantine/core'

// 操作日志:谁在什么时候做了什么。
//
// 【只记有后果的动作】—— 移除设备、发卡、改设置、下发脚本、AI 执行。
// 点击滑动不记:一台手机一天能产生几万行,而它们对"谁干了什么"几乎没有信息量,
// 反而会把真正要查的那几条淹掉。

type Entry = {
  username: string
  action: string
  target?: string
  detail?: string
  ip?: string
  at: number
}

// 动作名翻译。用映射而不是在后端存中文:后端存的是稳定的机器标识
// (device:remove 这种),显示成什么话是界面的事,改文案不用动数据。
const ACTION: Record<string, { label: string; danger?: boolean }> = {
  'device:remove': { label: '移除设备', danger: true },
  'device:edit': { label: '修改设备' },
  'token:issue': { label: '发放卡密' },
  'token:revoke': { label: '吊销卡密', danger: true },
  'member:add': { label: '添加成员' },
  'member:update': { label: '修改成员权限' },
  'member:remove': { label: '移除成员', danger: true },
  'settings:edit': { label: '修改系统设置' },
  'shell:run': { label: '下发 shell 脚本', danger: true },
  'kernel:push': { label: '推送内核更新' },
  'flow:run': { label: '执行脚本' },
  'brain:run': { label: 'AI 执行' },
  'dispatch': { label: '素材派发' },
}

export function Audit() {
  const [list, setList] = useState<Entry[]>([])
  const [err, setErr] = useState('')
  const [loading, setLoading] = useState(false)

  const load = () => {
    setLoading(true)
    return fetch('/api/audit')
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('HTTP ' + r.status))))
      .then((d) => { setList(d || []); setErr('') })
      .catch((e) => setErr(String(e.message || e)))
      .finally(() => setLoading(false))
  }

  useEffect(() => { void load() }, [])

  return (
    <div className="page">
      <div className="page-head">
        <div>
          <h2 className="page-title">操作日志</h2>
          <p className="page-sub">最近 200 条 · 只记有后果的动作</p>
        </div>
        <Button size="xs" variant="default" loading={loading} onClick={() => void load()}>刷新</Button>
      </div>

      {err && <div className="page-err">{err}</div>}

      <div className="tablewrap">
        <table className="dtable">
          <thead>
            <tr><th style={{ width: 160 }}>时间</th><th style={{ width: 120 }}>谁</th><th>做了什么</th><th>对象</th><th style={{ width: 130 }}>来源</th></tr>
          </thead>
          <tbody>
            {list.map((e, i) => {
              const a = ACTION[e.action]
              return (
                <tr key={i}>
                  <td className="mono dim">{new Date(e.at * 1000).toLocaleString()}</td>
                  <td>{e.username}</td>
                  <td className={a?.danger ? 'act-danger' : ''}>
                    {a?.label || e.action}
                    {e.detail && <span className="dim"> · {e.detail}</span>}
                  </td>
                  <td className="mono dim">{e.target || '—'}</td>
                  <td className="mono dim">{e.ip || '—'}</td>
                </tr>
              )
            })}
            {!list.length && !loading && (
              <tr><td colSpan={5} className="dim" style={{ textAlign: 'center', padding: 28 }}>还没有记录</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}
