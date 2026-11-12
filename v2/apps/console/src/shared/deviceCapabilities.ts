import type { DeviceInfo } from './types'

// iOS 按实际设备声明判断；安卓入口保留现有行为，避免接入 iOS 时改变安卓功能。
export function supportsCommand(device: DeviceInfo | undefined, command: string): boolean {
  if (!device) return false
  return device.platform !== 'ios' || !!device.commands?.includes(command)
}
export function supportsKey(device: DeviceInfo | undefined, key: number): boolean {
  return supportsCommand(device, 'key') && !(device?.platform === 'ios' && (key === 4 || key === 187))
}
