//go:build android || ios

package core

import (
	"crypto/rand"
	"math/big"
	"strconv"
	"strings"
)

func Random(min, max int) int {
	if min > max {
		min, max = max, min // 确保 min <= max
	}

	delta := max - min + 1 // 计算范围（包含 max）
	if delta <= 0 {
		return min // 当 min == max 时直接返回
	}

	// 生成 0 到 delta-1 的随机数
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(delta)))
	if err != nil {
		panic(err) // 处理错误（例如系统随机源不可用）
	}

	return min + int(nBig.Int64()) // 转换为 min ~ max 的范围
}

func I2s(i int) string {
	return strconv.Itoa(i)
}

func S2i(s string) int {
	i, _ := strconv.Atoi(strings.TrimSpace(s))
	return i
}

// ResolveDisplayID 未指定时使用主屏幕，指定时取第一个屏幕 ID。
func ResolveDisplayID(displayId ...int) int {
	if len(displayId) == 0 {
		return 0
	}
	return displayId[0]
}
