package flows

import (
	"encoding/json"
	"regexp"
	"strconv"
	"time"

	hub "autogov1/v2/core/devices"
)

// 相册页底部按钮会把已选数量写在文字里:「下一步(2)」。
// 这是界面自己给出的**真实**选中数 —— 比"我点了 N 次所以应该选中 N 张"可靠得多。
// 真机上就撞过:点了 3 次、只选中 1 张,而每一步都报成功。
var selCountRe = regexp.MustCompile(`^下一步[(（](\d+)[)）]$`)

// ParseSelectedCount 从一页控件的文字里读出已选数量。
// 第二个返回值为 false 表示这一页没有带计数的按钮(比如一张都没选时按钮是「下一步」),
// 此时不做判断 —— 宁可不校验,也不要误判成失败。
func ParseSelectedCount(texts []string) (int, bool) {
	for _, t := range texts {
		if m := selCountRe.FindStringSubmatch(t); m != nil {
			n, err := strconv.Atoi(m[1])
			if err == nil {
				return n, true
			}
		}
	}
	return 0, false
}

// selectedCount 读当前页面的已选数量。
func selectedCount(h hub.Driver, id string) (int, bool) {
	data, err := h.CaptureUITree(id, 10*time.Second)
	if err != nil {
		return 0, false
	}
	var nodes []Node
	if err := json.Unmarshal(data, &nodes); err != nil {
		return 0, false
	}
	texts := make([]string, 0, len(nodes))
	for _, n := range nodes {
		if n.Text != "" {
			texts = append(texts, n.Text)
		}
	}
	return ParseSelectedCount(texts)
}
