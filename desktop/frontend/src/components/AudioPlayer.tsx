import { useEffect } from 'react'

interface AudioPlayerProps {
  deviceId: string
  enabled: boolean
}

export default function AudioPlayer({ deviceId, enabled }: AudioPlayerProps) {
  useEffect(() => {
    if (!enabled || typeof AudioDecoder === 'undefined') return

    let closed = false
    const audioCtx = new AudioContext({ sampleRate: 48000 })
    let nextTime = audioCtx.currentTime
    let decoder: AudioDecoder | null = null
    let configured = false

    const playAudioData = (data: AudioData) => {
      try {
        const chCount = data.numberOfChannels
        const frames = data.numberOfFrames
        const buf = audioCtx.createBuffer(chCount, frames, data.sampleRate)
        const tmp = new Float32Array(frames)
        for (let c = 0; c < chCount; c++) {
          data.copyTo(tmp, { planeIndex: c, format: 'f32-planar' })
          buf.copyToChannel(tmp, c)
        }
        const src = audioCtx.createBufferSource()
        src.buffer = buf
        src.connect(audioCtx.destination)
        const now = audioCtx.currentTime
        if (nextTime < now || nextTime - now > 0.35) {
          nextTime = now + 0.03
        }
        src.start(nextTime)
        nextTime += buf.duration
      } finally {
        data.close()
      }
    }

    const ensureDecoder = (description?: Uint8Array) => {
      if (decoder && decoder.state !== 'closed') {
        try {
          decoder.close()
        } catch {
          // ignore
        }
      }
      decoder = new AudioDecoder({
        output: playAudioData,
        error: () => {
          configured = false
        },
      })
      const cfg: AudioDecoderConfig = {
        codec: 'mp4a.40.2',
        sampleRate: 48000,
        numberOfChannels: 2,
      }
      if (description && description.byteLength > 0) {
        cfg.description = description
      }
      decoder.configure(cfg)
      configured = true
    }

    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${proto}//${window.location.host}/ws/audio/${encodeURIComponent(deviceId)}`)
    ws.binaryType = 'arraybuffer'

    ws.onmessage = (ev) => {
      if (closed || !(ev.data instanceof ArrayBuffer) || ev.data.byteLength <= 9) return
      const bytes = new Uint8Array(ev.data)
      const isConfig = (bytes[0] & 1) !== 0
      const payload = bytes.subarray(9)

      if (isConfig) {
        ensureDecoder(payload)
        return
      }
      if (!configured) {
        ensureDecoder()
      }
      if (decoder && decoder.state === 'configured') {
        try {
          if (audioCtx.state === 'suspended') {
            audioCtx.resume().catch(() => {})
          }
          decoder.decode(
            new EncodedAudioChunk({
              type: 'key',
              timestamp: performance.now() * 1000,
              data: payload,
            }),
          )
        } catch {
          // ignore malformed packet
        }
      }
    }

    return () => {
      closed = true
      ws.close()
      if (decoder && decoder.state !== 'closed') {
        try {
          decoder.close()
        } catch {
          // ignore
        }
      }
      audioCtx.close().catch(() => {})
    }
  }, [deviceId, enabled])

  return null
}
