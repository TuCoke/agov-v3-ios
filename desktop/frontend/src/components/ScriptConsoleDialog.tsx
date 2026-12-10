import React, { useEffect, useState } from 'react'
import { api, Device, SavedCommand, ScriptRecord } from '../api'

const BUILTIN_COMMANDS: SavedCommand[] = [
  { id: 'builtin-reboot', name: '重启设备', command: 'reboot', builtin: true, sortOrder: 1 },
  {
    id: 'builtin-clear-bg',
    name: '清理后台（强停三方App）',
    command: 'n=0; for p in $(pm list packages -3 | cut -d: -f2); do am force-stop "$p"; n=$((n+1)); done; am kill-all; echo "✓ 已清理 $n 个第三方应用后台"',
    builtin: true,
    sortOrder: 2,
  },
  { id: 'builtin-stop-scripts', name: '停止脚本', command: 'pkill -f agov-script || true; echo "✓ 已停止运行中的脚本"', builtin: true, sortOrder: 3 },
  {
    id: 'builtin-res-720',
    name: '修改分辨率 (720x1600 省电)',
    command: 'wm size 720x1600 && wm density 300 && launcher=$(cmd shortcut get-default-launcher 2>/dev/null | sed -n "s/.*ComponentInfo{\\([^\\/]*\\).*/\\1/p"); [ -n "$launcher" ] && am force-stop "$launcher"; input keyevent 3; echo "✓ 分辨率已设为 720x1600 (300dpi)"',
    builtin: true,
    sortOrder: 4,
  },
  {
    id: 'builtin-res-reset',
    name: '恢复分辨率（含重载桌面）',
    command: 'wm size reset && wm density reset && launcher=$(cmd shortcut get-default-launcher 2>/dev/null | sed -n "s/.*ComponentInfo{\\([^\\/]*\\).*/\\1/p"); [ -n "$launcher" ] && am force-stop "$launcher"; input keyevent 3; echo "✓ 已恢复默认分辨率并重载桌面"',
    builtin: true,
    sortOrder: 5,
  },
  { id: 'builtin-net-adb', name: '开启网络ADB (5555)', command: 'setprop service.adb.tcp.port 5555 && stop adbd && start adbd && echo "✓ 已开启 5555 网络ADB"', builtin: true, sortOrder: 6 },
  { id: 'builtin-screen-off', name: '息屏挂机-开启（真关屏）', command: '@screen_off', builtin: true, sortOrder: 7 },
  { id: 'builtin-screen-on', name: '息屏挂机-关闭（亮屏）', command: '@screen_on', builtin: true, sortOrder: 8 },
  { id: 'builtin-sk5-stop', name: '停止SK5代理', command: 'settings put global http_proxy :0 && echo "✓ 已清除代理"', builtin: true, sortOrder: 9 },
  { id: 'builtin-open-url', name: '打开网址', command: 'am start -a android.intent.action.VIEW -d https://www.baidu.com && echo "✓ 已打开网址"', builtin: true, sortOrder: 10 },
]

export function ScriptConsoleDialog({
  targetDevices,
  scripts,
  onReloadScripts,
  onClose,
  onToast,
}: {
  targetDevices: Device[]
  scripts: ScriptRecord[]
  onReloadScripts: () => void
  onClose: () => void
  onToast: (msg: string) => void
}) {
  const [tab, setTab] = useState<'commands' | 'scripts'>('commands')
  const [savedCmds, setSavedCmds] = useState<SavedCommand[]>([])
  const [history, setHistory] = useState<string[]>([])
  const [cmdName, setCmdName] = useState('')
  const [cmdText, setCmdText] = useState('')
  const [running, setRunning] = useState(false)
  const [logs, setLogs] = useState<{ ts: string; device: string; text: string }[]>([])

  const loadCmds = async () => {
    try {
      const list = await api.listCommands()
      setSavedCmds(list)
    } catch {
      // ignore
    }
  }

  useEffect(() => {
    loadCmds()
  }, [])

  const runCommand = async (text = cmdText) => {
    const trimmed = text.trim()
    if (!trimmed) return onToast('请输入命令内容')
    if (targetDevices.length === 0) return onToast('请先在主界面勾选至少一台设备')
    setRunning(true)
    setHistory((h) => [trimmed, ...h.filter((x) => x !== trimmed)].slice(0, 20))
    try {
      const res = await api.runShellCommand(
        targetDevices.map((d) => d.id),
        trimmed,
      )
      const ts = new Date().toLocaleTimeString()
      const entries = Object.entries(res.outputs).map(([id, out]) => {
        const dev = targetDevices.find((d) => d.id === id)
        return { ts, device: dev?.alias || dev?.model || id, text: out }
      })
      setLogs((prev) => [...entries, ...prev].slice(0, 200))
    } catch (e) {
      onToast((e as Error).message)
    } finally {
      setRunning(false)
    }
  }

  const saveCmd = async () => {
    if (!cmdName.trim() || !cmdText.trim()) return onToast('请填写命令名称和命令内容')
    await api.saveCommand({ name: cmdName.trim(), command: cmdText.trim(), sortOrder: savedCmds.length + 1 })
    setCmdName('')
    await loadCmds()
    onToast('指令保存成功')
  }

  const uploadPkg = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const f = e.target.files?.[0]
    if (!f) return
    try {
      await api.uploadScript(f)
      onReloadScripts()
      onToast(`已导入脚本包 ${f.name}`)
    } catch (err) {
      onToast((err as Error).message)
    }
  }

  const runPkg = async (s: ScriptRecord) => {
    if (targetDevices.length === 0) return onToast('请先勾选目标设备')
    try {
      await api.runBatch(
        s.id,
        targetDevices.map((d) => d.id),
        {},
      )
      onToast(`已下发脚本 ${s.name} 到 ${targetDevices.length} 台设备`)
    } catch (err) {
      onToast((err as Error).message)
    }
  }

  const allCmds = [...BUILTIN_COMMANDS, ...savedCmds]

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" style={{ width: 880, maxWidth: '94vw', height: 600 }} onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div className="modal-title">
            脚本命令控制台 — 已选中设备（{targetDevices.length}）
          </div>
          <div className="form-row">
            <button className={`btn btn-sm ${tab === 'commands' ? 'btn-primary' : ''}`} onClick={() => setTab('commands')}>
              常用命令 & Shell
            </button>
            <button className={`btn btn-sm ${tab === 'scripts' ? 'btn-primary' : ''}`} onClick={() => setTab('scripts')}>
              .agpkg 脚本包 ({scripts.length})
            </button>
            <button className="btn btn-sm" onClick={onClose}>关闭</button>
          </div>
        </div>

        {tab === 'commands' ? (
          <div className="console-split">
            <div className="console-left">
              <div className="console-sec-title">常用命令</div>
              <div className="console-cmd-list">
                {allCmds.map((c) => (
                  <div key={c.id} className="console-cmd-item" onClick={() => { setCmdText(c.command); setCmdName(c.builtin ? '' : c.name) }}>
                    <div>
                      <div className="console-cmd-name">{c.name}</div>
                      <div className="console-cmd-code">{c.command}</div>
                    </div>
                    <div className="form-row" style={{ gap: 4 }}>
                      <button
                        className="btn btn-sm btn-primary"
                        onClick={(e) => {
                          e.stopPropagation()
                          runCommand(c.command)
                        }}
                      >
                        执行
                      </button>
                      {!c.builtin && (
                        <button
                          className="btn btn-sm"
                          onClick={async (e) => {
                            e.stopPropagation()
                            await api.deleteCommand(c.id)
                            loadCmds()
                          }}
                        >
                          删
                        </button>
                      )}
                    </div>
                  </div>
                ))}
              </div>
              {history.length > 0 && (
                <>
                  <div className="console-sec-title" style={{ marginTop: 10 }}>历史记录</div>
                  <div className="console-hist">
                    {history.map((h, i) => (
                      <button key={i} className="console-hist-item" onClick={() => setCmdText(h)}>
                        {h}
                      </button>
                    ))}
                  </div>
                </>
              )}
            </div>

            <div className="console-right">
              <textarea
                className="input mono"
                rows={4}
                placeholder="输入脚本命令，例如 pm list packages -3 或 settings put ..."
                value={cmdText}
                onChange={(e) => setCmdText(e.target.value)}
              />
              <div className="form-row" style={{ marginTop: 8 }}>
                <input
                  className="input"
                  placeholder="命令名称（保存到常用）"
                  value={cmdName}
                  onChange={(e) => setCmdName(e.target.value)}
                />
                <button className="btn btn-sm" onClick={saveCmd}>保存到常用</button>
                <button className="btn btn-primary" disabled={running} onClick={() => runCommand()}>
                  {running ? '执行中…' : `批量执行 (${targetDevices.length})`}
                </button>
              </div>
              <div className="console-log-head">
                <span>执行日志</span>
                <button className="btn btn-sm" onClick={() => setLogs([])}>清除日志</button>
              </div>
              <div className="console-log-box mono">
                {logs.length === 0 ? (
                  <div className="muted">暂无执行记录</div>
                ) : (
                  logs.map((l, i) => (
                    <div key={i} className="console-log-line">
                      <span className="muted">[{l.ts}]</span> <b>{l.device}</b>: {l.text}
                    </div>
                  ))
                )}
              </div>
            </div>
          </div>
        ) : (
          <div className="modal-body">
            <div className="form-row" style={{ marginBottom: 12 }}>
              <label className="btn btn-primary" style={{ cursor: 'pointer' }}>
                + 导入 .agpkg 脚本包
                <input type="file" accept=".agpkg,.zip" style={{ display: 'none' }} onChange={uploadPkg} />
              </label>
              <button
                className="btn"
                onClick={async () => {
                  await api.stopDevices(targetDevices.map((d) => d.id))
                  onToast('已向选中设备发送停止脚本指令')
                }}
              >
                停止选中设备脚本
              </button>
            </div>
            {scripts.length === 0 ? (
              <div className="muted" style={{ padding: 32, textAlign: 'center' }}>
                暂无脚本包，点击上方导入由 OpenIDEA 打包的 .agpkg 文件
              </div>
            ) : (
              <table className="data-table">
                <thead>
                  <tr>
                    <th>名称</th>
                    <th>版本</th>
                    <th>支持平台</th>
                    <th>体积</th>
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  {scripts.map((s) => (
                    <tr key={s.id}>
                      <td>{s.name}</td>
                      <td>v{s.version}</td>
                      <td>{s.platforms.join(', ')}</td>
                      <td>{(s.sizeBytes / 1024).toFixed(1)} KB</td>
                      <td>
                        <div className="form-row" style={{ gap: 6 }}>
                          <button className="btn btn-sm btn-primary" onClick={() => runPkg(s)}>下发运行</button>
                          <button
                            className="btn btn-sm"
                            onClick={async () => {
                              await api.deleteScript(s.id)
                              onReloadScripts()
                            }}
                          >
                            删除
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        )}
      </div>
    </div>
  )
}
