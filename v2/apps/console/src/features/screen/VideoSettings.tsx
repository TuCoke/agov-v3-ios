import { useState } from 'react'
import { Button, Modal, Select } from '@mantine/core'
import { useStore } from '../../app/store'

// 投屏连接设置:只有【码率】一项可调。
//
// 【为什么"画面宽度"被拿掉了】
// 原来这里有三档(480/720/1080)让用户选。问题是这个选择根本没法做对:
// 同一个"720 宽"在 1080x1920 上恰好合理、在 1080x2400 上偏大、在横屏 1920x1080 上
// 只剩 720x405(整屏内容压进 40 万像素,字全糊)。用户看不到这层换算,
// 给他三个数字只是把一个他判断不了的问题推给他,而且他很容易选出更差的那个。
// 现在由设备自己按屏幕长边算(对标 scrcpy 的 --max-size,限长边而不是限宽),
// 转屏时自动重算 —— 不需要人参与,也不会选错。
//
// 【为什么参考图上的"传输帧率"也没做】
// 真机核实过:8.1 的 screenrecord 没有 --frame-rate;桥编码器虽然能设帧率,
// 却是【建流时】定的、运行中改不了。放一个点了没反应的下拉比不放更糟。
//
// 【剩下这一项的代价要说清楚】
//   码率 → MediaCodec.setParameters,不断流,点了立刻生效
// 这也正是它值得留在界面上的原因:画面卡的时候,降码率是唯一能当场见效的动作。

// 码率档位。上限只给到 4 Mbps:
// 长边 1280 给到 4M 已经过剩,而服务端 GOP 缓存上限是 4MB —— 码率再往上、关键帧间隔一长,
// 一组就可能撑爆缓存,触发截断,反而让中途加入的观众只拿到关键帧(见 hub/video.go)。
const BITRATES = [
  { value: '500000', label: '0.5 Mbps(省流量 / 弱网)' },
  { value: '1000000', label: '1 Mbps(省流量)' },
  { value: '1500000', label: '1.5 Mbps(默认)' },
  { value: '2000000', label: '2 Mbps' },
  { value: '2500000', label: '2.5 Mbps' },
  { value: '4000000', label: '4 Mbps(清晰 / 局域网)' },
]

export function VideoSettings({ deviceId, onClose }: { deviceId: string; onClose: () => void }) {
  const send = useStore((s) => s.send)
  const dev = useStore((s) => s.devices.find((x) => x.id === deviceId))
  // 服务端存的是权威值,但它不通过 WS 回推 —— 这里只做本地回显,
  // 默认值和服务端的 defaultBitrate 保持一致(1.5 Mbps),避免打开弹窗就显示一个错的档位。
  const [bitrate, setBitrate] = useState<string | null>('1500000')

  const apply = () => {
    // 【不传 vwidth】。宽度已改为设备自动,传 0 表示"不动它" ——
    // 服务端拿 0 会跳过尺寸分支,不会白重开一次流(重开会让画面断一下)。
    send({ type: 'video_cfg', deviceId, bitrate: Number(bitrate) || 0, vwidth: 0 })
    onClose()
  }

  return (
    <Modal opened onClose={onClose} title="连接设置" zIndex={200}>
      <div className="form">
        <Select
          label="视频码率"
          description="卡的时候先降这一项。改码率不会中断画面,点了立刻生效"
          data={BITRATES}
          value={bitrate}
          onChange={setBitrate}
          allowDeselect={false}
        />
        {/* 分辨率做成【只读信息】而不是不可点的下拉:后者看起来像是坏了。
            把设备真实屏幕摆出来,人一眼就知道"它自己认得这块屏"。 */}
        <div className="ro-field">
          <span className="ro-label">画面分辨率 / 帧率</span>
          <span className="ro-value">
            {dev?.w && dev?.h ? `${dev.w} × ${dev.h}` : '未知'} <span className="dim">· 按手机屏幕自动 · 20 fps</span>
          </span>
          <span className="ro-desc">
            按这台手机的屏幕比例自动换算(长边最多 1920,即 1080p 那一档),转屏后自动重算。
            帧率固定 20 —— 手机 UI 大半时间静止,帧率低一点每帧能分到更多码率,动起来反而更干净;
            它在建流时定死,运行中改不了,所以这两项都不做成下拉。
            <br />
            <b>1080p 配 1 Mbps 会偏花</b>(每像素分到的比特只有 720p 档的一半),画面糊就把上面的码率调到 2~2.5 Mbps。
          </span>
        </div>
        <p className="form-hint">
          这是<b>这台设备</b>的设置,会影响<b>所有正在看它的人</b> ——
          一台设备只有一条编码流,不是每人一份画质。
          <br />
          若这台机器没有硬件编码器(部分低端机、模拟器),投屏会自动回退到系统录屏,
          <b>码率就改不动</b>,日志里会写明原因。
        </p>
        <div className="form-actions">
          <Button variant="default" onClick={onClose}>取消</Button>
          <Button onClick={apply}>应用</Button>
        </div>
      </div>
    </Modal>
  )
}
