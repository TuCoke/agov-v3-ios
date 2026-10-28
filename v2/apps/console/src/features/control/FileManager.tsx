import { useCallback, useEffect, useState } from 'react'
import { Modal } from '@mantine/core'
import { invoke } from '@tauri-apps/api/core'
import { listen } from '@tauri-apps/api/event'
import { inTauri } from '../../app/store'

// 双栏文件管理:左「本地电脑」右「设备」,选中文件用「传输」互拷。
//
// 【走 adb,不走服务端】用户定的:传输量大,走公网/WS 太费流量;adb 本机直连、快、不占服务器带宽。
// 代价:设备要 adb 可达(插 USB 或 adb 无线)。设备端默认 /sdcard(非 root 唯一稳可写处)。
//
// 【只在桌面客户端】「本地电脑」那栏要读本机磁盘,只有 Tauri 有;网页版直接给一句说明。
// 后端在 src-tauri/src/flash/fs.rs;命令名和参数(camelCase)一一对应。

type Entry = { name: string; isDir: boolean; size: number }
type DirList = { path: string; parent: string; entries: Entry[] }
type Prog = { name: string; index: number; total: number; done: boolean; ok: boolean; err: string }

function fmtSize(n: number): string {
  if (n < 0) return ''
  if (n < 1024) return n + ' B'
  if (n < 1048576) return (n / 1024).toFixed(1) + ' KB'
  if (n < 1073741824) return (n / 1048576).toFixed(1) + ' MB'
  return (n / 1073741824).toFixed(2) + ' GB'
}

function iconOf(e: Entry): string {
  if (e.isDir) return '📁'
  const ext = e.name.toLowerCase().split('.').pop() || ''
  if (['png', 'jpg', 'jpeg', 'webp', 'gif', 'bmp'].includes(ext)) return '🖼️'
  if (['mp4', 'mov', 'mkv', 'avi', 'webm'].includes(ext)) return '🎬'
  if (['mp3', 'wav', 'flac', 'm4a', 'aac'].includes(ext)) return '🎵'
  if (['zip', 'rar', '7z', 'apk', 'tar', 'gz'].includes(ext)) return '📦'
  if (['txt', 'md', 'json', 'log', 'html', 'csv'].includes(ext)) return '📄'
  return '📄'
}

// 拼子路径:两边都用正斜杠(Rust 的 read_dir 在 Windows 上也认 /,设备本就是 /)。
const join = (dir: string, name: string) => dir.replace(/\/+$/, '') + '/' + name

export function FileManager({ deviceId, onClose }: { deviceId: string; onClose: () => void }) {
  const [local, setLocal] = useState<DirList | null>(null)
  const [device, setDevice] = useState<DirList | null>(null)
  const [localSel, setLocalSel] = useState<Set<string>>(new Set())
  const [devSel, setDevSel] = useState<Set<string>>(new Set())
  const [localErr, setLocalErr] = useState('')
  const [devErr, setDevErr] = useState('')
  const [busy, setBusy] = useState(false)
  const [progress, setProgress] = useState<Prog[]>([])

  const loadLocal = useCallback((path: string) => {
    invoke<DirList>('fs_local_list', { path })
      .then((d) => { setLocal(d); setLocalSel(new Set()); setLocalErr('') })
      .catch((e) => setLocalErr(String(e)))
  }, [])
  const loadDevice = useCallback((path: string) => {
    invoke<DirList>('fs_device_list', { serial: deviceId, path })
      .then((d) => { setDevice(d); setDevSel(new Set()); setDevErr('') })
      .catch((e) => setDevErr(String(e)))
  }, [deviceId])

  useEffect(() => {
    if (!inTauri()) return
    invoke<string>('fs_local_home').then(loadLocal).catch((e) => setLocalErr(String(e)))
    invoke<string>('fs_device_default').then(loadDevice).catch((e) => setDevErr(String(e)))
  }, [loadLocal, loadDevice])

  // 传输进度:每个文件一条,按 name+index 去重更新。
  useEffect(() => {
    const un = listen<Prog>('fs:progress', (ev) => {
      const p = ev.payload
      setProgress((prev) => {
        const i = prev.findIndex((x) => x.name === p.name && x.index === p.index)
        if (i >= 0) { const c = [...prev]; c[i] = p; return c }
        return [...prev, p]
      })
    })
    return () => { void un.then((f) => f()) }
  }, [])

  const toggleSel = (side: 'pc' | 'dev', name: string) => {
    const setSel = side === 'pc' ? setLocalSel : setDevSel
    setSel((prev) => {
      const n = new Set(prev)
      if (n.has(name)) n.delete(name)
      else n.add(name)
      return n
    })
  }
  const enter = (side: 'pc' | 'dev', dir: DirList, e: Entry) => {
    if (!e.isDir) return
    side === 'pc' ? loadLocal(join(dir.path, e.name)) : loadDevice(join(dir.path, e.name))
  }

  const push = async () => {
    if (!local || !device || !localSel.size || busy) return
    const locals = [...localSel].map((n) => join(local.path, n))
    setProgress([]); setBusy(true)
    try {
      await invoke('fs_push', { serial: deviceId, locals, remoteDir: device.path })
      loadDevice(device.path)
    } catch (e) { setDevErr(String(e)) } finally { setBusy(false) }
  }
  const pull = async () => {
    if (!local || !device || !devSel.size || busy) return
    const remotes = [...devSel].map((n) => join(device.path, n))
    setProgress([]); setBusy(true)
    try {
      await invoke('fs_pull', { serial: deviceId, remotes, localDir: local.path })
      loadLocal(local.path)
    } catch (e) { setLocalErr(String(e)) } finally { setBusy(false) }
  }

  // 新建文件夹 / 重命名 / 删除:用 prompt/confirm(和 OpsPanel、BatchBar 一致的轻量做法)。
  const mkdir = async (side: 'pc' | 'dev') => {
    const dir = side === 'pc' ? local : device
    if (!dir) return
    const name = prompt('新建文件夹名称:')?.trim()
    if (!name) return
    const path = join(dir.path, name)
    try {
      await (side === 'pc' ? invoke('fs_local_mkdir', { path }) : invoke('fs_device_mkdir', { serial: deviceId, path }))
      side === 'pc' ? loadLocal(dir.path) : loadDevice(dir.path)
    } catch (e) { alert('新建失败:' + e) }
  }
  const rename = async (side: 'pc' | 'dev') => {
    const dir = side === 'pc' ? local : device
    const sel = side === 'pc' ? localSel : devSel
    if (!dir || sel.size !== 1) { alert('先选中【一个】要改名的项'); return }
    const old = [...sel][0]
    const name = prompt('新名称:', old)?.trim()
    if (!name || name === old) return
    const from = join(dir.path, old), to = join(dir.path, name)
    try {
      await (side === 'pc' ? invoke('fs_local_rename', { from, to }) : invoke('fs_device_rename', { serial: deviceId, from, to }))
      side === 'pc' ? loadLocal(dir.path) : loadDevice(dir.path)
    } catch (e) { alert('重命名失败:' + e) }
  }
  const del = async (side: 'pc' | 'dev') => {
    const dir = side === 'pc' ? local : device
    const sel = side === 'pc' ? localSel : devSel
    if (!dir || !sel.size) return
    if (!confirm(`删除选中的 ${sel.size} 项?此操作不可撤销。`)) return
    const paths = [...sel].map((n) => join(dir.path, n))
    try {
      await (side === 'pc' ? invoke('fs_local_delete', { paths }) : invoke('fs_device_delete', { serial: deviceId, paths }))
      side === 'pc' ? loadLocal(dir.path) : loadDevice(dir.path)
    } catch (e) { alert('删除失败:' + e) }
  }

  const pane = (side: 'pc' | 'dev', title: string, dir: DirList | null, sel: Set<string>, err: string) => (
    <div className="fm-pane">
      <div className={'fm-h ' + (side === 'pc' ? 'pc-h' : 'dev-h')}>{side === 'pc' ? '💻' : '📱'} {title}</div>
      <div className="fm-nav">
        <button className="fm-ib" title="上一级" disabled={!dir}
          onClick={() => dir && (side === 'pc' ? loadLocal(dir.parent) : loadDevice(dir.parent))}>↑</button>
        <button className="fm-ib" title="刷新" disabled={!dir}
          onClick={() => dir && (side === 'pc' ? loadLocal(dir.path) : loadDevice(dir.path))}>⟳</button>
        <span className="path" title={dir?.path}>{dir?.path || '…'}</span>
        <button className="fm-ib" title="新建文件夹" onClick={() => mkdir(side)}>🗂</button>
        <button className="fm-ib" title="重命名(选一个)" onClick={() => rename(side)}>✎</button>
        <button className="fm-ib" title="删除选中" onClick={() => del(side)}>🗑</button>
      </div>
      {err
        ? <div className="fm-err">{err}</div>
        : <div className="fm-list">
            {dir && dir.entries.length === 0 && <div className="fm-empty">(空目录)</div>}
            {dir?.entries.map((e) => (
              <div
                key={e.name}
                className={'fm-row' + (sel.has(e.name) ? ' sel' : '')}
                onClick={() => toggleSel(side, e.name)}
                onDoubleClick={() => enter(side, dir, e)}
                title={e.isDir ? '双击进入 · 单击选中' : '单击选中'}
              >
                <span className="ic">{iconOf(e)}</span>
                <span className="nm">{e.name}</span>
                <span className="sz">{e.isDir ? '' : fmtSize(e.size)}</span>
              </div>
            ))}
          </div>}
    </div>
  )

  return (
    <Modal
      opened
      onClose={onClose}
      title={`📁 文件管理 — ${deviceId}`}
      size="90%"
      zIndex={90}
      styles={{ body: { padding: 0, height: '74vh' }, content: { overflow: 'hidden' } }}
    >
      {!inTauri() ? (
        <div className="fm-err" style={{ padding: 24 }}>
          文件管理只在【桌面客户端】可用 —— 它要访问你电脑的本地磁盘,并通过 adb 直连设备,
          网页版做不到这两件事。
        </div>
      ) : (
        <div className="fm-wrap">
          <div className="fm-body">
            {pane('pc', '本地电脑', local, localSel, localErr)}
            {pane('dev', deviceId, device, devSel, devErr)}
          </div>

          {progress.length > 0 && (
            <div className="fm-prog">
              {progress.map((p, i) => (
                <div className="pr" key={p.name + i}>
                  <span className="fn">{p.name}</span>
                  <span className={'st ' + (!p.done ? 'run' : p.ok ? 'ok' : 'err')}>
                    {!p.done ? '传输中…' : p.ok ? '完成' : ('失败 ' + p.err)}
                  </span>
                </div>
              ))}
            </div>
          )}

          <div className="fm-foot">
            <div className="fm-ff">
              已选择 {localSel.size} 项
              <span className="spacer" />
              <button className="btn primary" disabled={!localSel.size || busy} onClick={push}>
                传输到设备 →
              </button>
            </div>
            <div className="fm-ff">
              已选择 {devSel.size} 项
              <span className="spacer" />
              <button className="btn" disabled={!devSel.size || busy} onClick={pull}>
                ← 拉回本地
              </button>
            </div>
          </div>
        </div>
      )}
    </Modal>
  )
}
