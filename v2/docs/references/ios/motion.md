# motion - 操作
---
motion 模块提供模拟用户操作的函数，如点击、滑动、按键等。

以下为 `motion` 包中的按键常量（用于 `KeyAction`）：

| **常量** | **值** | **说明** |
|---------|--------|---------|
| `KEYCODE_HOME` | 3 | Home |
| `KEYCODE_DPAD_UP` | 19 | 方向键上 |
| `KEYCODE_DPAD_DOWN` | 20 | 方向键下 |
| `KEYCODE_DPAD_LEFT` | 21 | 方向键左 |
| `KEYCODE_DPAD_RIGHT` | 22 | 方向键右 |
| `KEYCODE_VOLUME_UP` | 24 | 音量加 |
| `KEYCODE_VOLUME_DOWN` | 25 | 音量减 |
| `KEYCODE_POWER` | 26 | 电源 |
| `KEYCODE_TAB` | 61 | Tab |
| `KEYCODE_SPACE` | 62 | 空格 |
| `KEYCODE_ENTER` | 66 | 回车 |
| `KEYCODE_DEL` | 67 | 退格 |
| `KEYCODE_SEARCH` | 84 | 搜索/回车（搜索框场景） |
| `KEYCODE_ESCAPE` | 111 | Escape |
| `KEYCODE_FORWARD_DEL` | 112 | 向前删除 |
| `KEYCODE_APP_SWITCH` | 187 | 应用切换 |

## TouchDown
<hr style="margin: 0;">

模拟触摸按下。

- `x` {int} 触摸点 X 坐标。
- `y` {int} 触摸点 Y 坐标。
- `fingerID` {int} 触摸点指针 ID（0~9）。

```go
motion.TouchDown(500, 600, 0)
```

## TouchMove
<hr style="margin: 0;">

模拟触摸移动。

- `x` {int} 目标 X 坐标。
- `y` {int} 目标 Y 坐标。
- `fingerID` {int} 触摸点指针 ID（0~9）。

```go
motion.TouchMove(550, 650, 0)
```

## TouchUp
<hr style="margin: 0;">

模拟触摸抬起。

- `x` {int} 抬起点 X 坐标。
- `y` {int} 抬起点 Y 坐标。
- `fingerID` {int} 触摸点指针 ID（0~9）。

```go
motion.TouchUp(550, 650, 0)
```

## Click
<hr style="margin: 0;">

模拟单击（内部为按下与抬起，带短随机间隔）。

- `x` {int} 点击 X 坐标。
- `y` {int} 点击 Y 坐标。
- `fingerID` {int} 触摸点指针 ID（0~9）。

```go
motion.Click(500, 600, 0)
```

## LongClick
<hr style="margin: 0;">

模拟长按。

- `x` {int} 长按点 X 坐标。
- `y` {int} 长按点 Y 坐标。
- `duration` {int} 长按持续时间（毫秒）。
- `fingerID` {int} 触摸点指针 ID（0~9）。

```go
motion.LongClick(500, 600, 1000, 0)
```

## Swipe
<hr style="margin: 0;">

模拟直线滑动。

- `x1` {int} 起点 X。
- `y1` {int} 起点 Y。
- `x2` {int} 终点 X。
- `y2` {int} 终点 Y。
- `duration` {int} 持续时间（毫秒）。
- `fingerID` {int} 触摸点指针 ID（0~9）。

```go
motion.Swipe(300, 800, 300, 200, 500, 0)
```

## Swipe2
<hr style="margin: 0;">

使用贝塞尔等方式滑动，轨迹更接近自然手势。

参数与 `Swipe` 相同。

```go
motion.Swipe2(300, 800, 300, 200, 500, 0)
```

## Home
<hr style="margin: 0;">

模拟按下 Home 键。

```go
motion.Home()
```

## Recents
<hr style="margin: 0;">

打开最近任务（实现为连续 Home 相关按键组合，行为与系统相关）。

```go
motion.Recents()
```

## VolumeUp
<hr style="margin: 0;">

按下音量加键。

```go
motion.VolumeUp()
```

## VolumeDown
<hr style="margin: 0;">

按下音量减键。

```go
motion.VolumeDown()
```

## KeyAction
<hr style="margin: 0;">

模拟按下指定按键。

- `code` {int} 按键码，使用上表 `KEYCODE_*` 常量。

```go
motion.KeyAction(motion.KEYCODE_ENTER)
```
