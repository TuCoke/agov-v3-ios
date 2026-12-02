//go:build android

// 音量流快捷方法（对标 AutoGo 2.x 的 GetMusicVolume / GetAlarmVolume / GetNotificationVolume）。
package device

// MusicVolume 媒体音量 (当前, 最大)。
func MusicVolume() (int, int) { return GetVolume(StreamMusic) }

// SetMusicVolume 设媒体音量。
func SetMusicVolume(v int) { SetVolume(StreamMusic, v) }

// AlarmVolume 闹钟音量。
func AlarmVolume() (int, int) { return GetVolume(StreamAlarm) }

// SetAlarmVolume 设闹钟音量。
func SetAlarmVolume(v int) { SetVolume(StreamAlarm, v) }

// NotificationVolume 通知音量。
func NotificationVolume() (int, int) { return GetVolume(StreamNotification) }

// SetNotificationVolume 设通知音量。
func SetNotificationVolume(v int) { SetVolume(StreamNotification, v) }

// RingVolume 铃声音量。
func RingVolume() (int, int) { return GetVolume(StreamRing) }

// SetRingVolume 设铃声音量。
func SetRingVolume(v int) { SetVolume(StreamRing, v) }

// SystemVolume 系统音量。
func SystemVolume() (int, int) { return GetVolume(StreamSystem) }

func GetMusicVolume() int    { value, _ := MusicVolume(); return value }
func GetMusicMaxVolume() int { _, value := MusicVolume(); return value }

func GetAlarmVolume() int    { value, _ := AlarmVolume(); return value }
func GetAlarmMaxVolume() int { _, value := AlarmVolume(); return value }

func GetNotificationVolume() int    { value, _ := NotificationVolume(); return value }
func GetNotificationMaxVolume() int { _, value := NotificationVolume(); return value }
