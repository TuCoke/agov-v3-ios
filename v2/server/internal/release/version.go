package kernel

import (
	"regexp"
	"time"
)

// 版本号规则:打包时间的 yyyyMMddHHmm(如 202608111250)。
//
// 为什么用时间戳而不是 1.0.1 这种手编号:
//   - 天然递增,后打的包一定更大,不会撞号也不会搞错先后
//   - 定长,直接字符串比较就是时间序,设备端/APK 都不用解析语义化版本
//   - 自带信息,一眼看出这版什么时候出的
//
// 手编号在这个场景下没有好处:内核包不对外发布、没有兼容性承诺,
// 需要的只是"哪个更新"这一个判断。
var versionRe = regexp.MustCompile(`^\d{12}$`)

// ValidVersion 判断版本号是否符合时间戳规则。
func ValidVersion(v string) bool { return versionRe.MatchString(v) }

// NewVersion 按当前时间生成版本号。
func NewVersion(t time.Time) string { return t.Format("200601021504") }

// Newer 判断 a 是否比 b 新。两者定长,字典序即时间序。
func Newer(a, b string) bool { return a > b }
