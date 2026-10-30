package motion

// 触摸设备查找(纯 Go:解析 getevent)。真正的事件注入在 inject.c(C),见 motion.go。

// findTouchDevice 解析 getevent -pl,返回带 ABS_MT_POSITION_X 的设备路径、X/Y 最大值,
// 以及压力/接触面积轴的 raw max(ABS_MT_PRESSURE / ABS_MT_TOUCH_MAJOR;0 = 该设备不声明该轴)。
// 压力/面积交给 inject.c 逐帧仿真 —— 但【仅在设备真声明该轴时】才发,免造出设备本没有的信号。

// 当前设备块累积的轴

// finalize:当前块若是触摸屏(有 ABS_MT_POSITION_X)就把它的轴落到返回值。

// 上一个块就是触摸屏 → 用它(轴都在块内,读全了才返回)

// 最后一个块(无后继设备行触发)
