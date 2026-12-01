// 音量流快捷方法（对标 AutoGo 2.x 的 GetMusicVolume / GetAlarmVolume / GetNotificationVolume）。
package device

// MusicVolume 媒体音量 (当前, 最大)。
func MusicVolume() (int, int) { var r0 int; var r1 int; return r0, r1 }

// SetMusicVolume 设媒体音量。
func SetMusicVolume(v int) {}

// AlarmVolume 闹钟音量。
func AlarmVolume() (int, int) { var r0 int; var r1 int; return r0, r1 }

// SetAlarmVolume 设闹钟音量。
func SetAlarmVolume(v int) {}

// NotificationVolume 通知音量。
func NotificationVolume() (int, int) { var r0 int; var r1 int; return r0, r1 }

// SetNotificationVolume 设通知音量。
func SetNotificationVolume(v int) {}

// RingVolume 铃声音量。
func RingVolume() (int, int) { var r0 int; var r1 int; return r0, r1 }

// SetRingVolume 设铃声音量。
func SetRingVolume(v int) {}

// SystemVolume 系统音量。
func SystemVolume() (int, int) { var r0 int; var r1 int; return r0, r1 }
