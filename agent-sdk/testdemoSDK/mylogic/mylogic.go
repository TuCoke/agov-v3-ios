// 用户自己的业务包(自定义文件夹/包结构),既调我们的 SDK、又用任意标准库/第三方。
package mylogic

import (
	"fmt"
	"sort"

	"autogov.dev/sdk/ocr"
	"autogov.dev/sdk/uiacc"
)

// Hit 用户自定义类型。
type Hit struct {
	Text string
	Y    int
}

// ScanTexts 用我们的 OCR + 用户自己的排序/过滤逻辑。
func ScanTexts(min int) []Hit {
	var hits []Hit
	for _, r := range ocr.Screen() {
		if len(r.Text) >= min {
			hits = append(hits, Hit{Text: r.Text, Y: r.Y})
		}
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].Y < hits[j].Y })
	return hits
}

// ClickText 用我们的控件树封装。
func ClickText(t string) bool {
	if o := uiacc.New().TextContains(t).WaitFor(3000); o != nil {
		return o.Click()
	}
	return false
}

func (h Hit) String() string { return fmt.Sprintf("%q@y=%d", h.Text, h.Y) }
