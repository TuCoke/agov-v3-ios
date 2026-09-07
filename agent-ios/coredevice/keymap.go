// keymap.go:ASCII 字符 → HID Keyboard(usage page 0x07)键码 + 是否需要 Shift。
// 参考 hid_service.py 的 ASCII_TO_HID,自己实现。
//
// 注意:HID 键盘只能打 ASCII。中文/emoji 等非 ASCII 走不了键盘,需用剪贴板(pasteboard 服务)粘贴,
// 由 driver.InputText 判断:纯 ASCII 走键盘,含非 ASCII 时返回提示(后续接 pasteboard)。
package coredevice

// HID Keyboard 常用键码(usage page 0x07)。
const (
	keyA = 0x04
	keyZ = 0x1D
	key1 = 0x1E
	key0 = 0x27

	keyEnter     = 0x28
	keyEsc       = 0x29
	keyBackspace = 0x2A
	keyTab       = 0x2B
	keySpace     = 0x2C
	keyMinus     = 0x2D
	keyEqual     = 0x2E
	keyLBracket  = 0x2F
	keyRBracket  = 0x30
	keyBackslash = 0x31
	keySemicolon = 0x33
	keyApostroph = 0x34
	keyGrave     = 0x35
	keyComma     = 0x36
	keyDot       = 0x37
	keySlash     = 0x38

	keyLeftShift = 0xE1
)

// hidKey 是一个字符对应的键码与是否按 Shift。
type hidKey struct {
	usage int
	shift bool
}

// asciiToHID 是字符→HID 键的表。
var asciiToHID = buildASCIIMap()

func buildASCIIMap() map[rune]hidKey {
	m := make(map[rune]hidKey, 128)
	// 字母 a-z / A-Z
	for i := 0; i < 26; i++ {
		lower := rune('a' + i)
		upper := rune('A' + i)
		m[lower] = hidKey{usage: keyA + i, shift: false}
		m[upper] = hidKey{usage: keyA + i, shift: true}
	}
	// 数字 1-9,0
	digits := "1234567890"
	for i, ch := range digits {
		m[ch] = hidKey{usage: key1 + i, shift: false}
	}
	// Shift + 数字 的符号
	shiftDigits := map[rune]int{
		'!': key1, '@': key1 + 1, '#': key1 + 2, '$': key1 + 3, '%': key1 + 4,
		'^': key1 + 5, '&': key1 + 6, '*': key1 + 7, '(': key1 + 8, ')': key0,
	}
	for ch, u := range shiftDigits {
		m[ch] = hidKey{usage: u, shift: true}
	}
	// 其余标点与空白
	add := func(ch rune, u int, shift bool) { m[ch] = hidKey{usage: u, shift: shift} }
	add(' ', keySpace, false)
	add('\t', keyTab, false)
	add('\n', keyEnter, false)
	add('-', keyMinus, false)
	add('_', keyMinus, true)
	add('=', keyEqual, false)
	add('+', keyEqual, true)
	add('[', keyLBracket, false)
	add('{', keyLBracket, true)
	add(']', keyRBracket, false)
	add('}', keyRBracket, true)
	add('\\', keyBackslash, false)
	add('|', keyBackslash, true)
	add(';', keySemicolon, false)
	add(':', keySemicolon, true)
	add('\'', keyApostroph, false)
	add('"', keyApostroph, true)
	add('`', keyGrave, false)
	add('~', keyGrave, true)
	add(',', keyComma, false)
	add('<', keyComma, true)
	add('.', keyDot, false)
	add('>', keyDot, true)
	add('/', keySlash, false)
	add('?', keySlash, true)
	return m
}
