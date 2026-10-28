package agentv2

import (
	"encoding/json"
	"fmt"
	"strings"
)

// plan 规划:总目标 → 子目标列表(纯文本,不发图)。
func plan(task string) ([]string, error) {
	out, err := chat(plannerSystem, "总目标: "+task, nil)
	if err != nil {
		return nil, err
	}
	var r struct {
		Plan []string `json:"plan"`
	}
	if err := json.Unmarshal([]byte(extractJSON(out)), &r); err != nil {
		return nil, fmt.Errorf("解析计划失败: %v", err)
	}
	return r.Plan, nil
}

// decide 决策:看 状态 + 感知 → 一个动作。
func decide(s *State, obs Observation) (Action, error) {
	user := fmt.Sprintf("【总目标】%s\n【计划】%s\n【已完成进度】%s\n",
		s.Task, strings.Join(s.Plan, " → "), progressOr(s.Progress))
	if s.Correction != "" {
		user += "【上一步反思(需纠正)】" + s.Correction + "\n"
	}
	user += "【可交互控件列表】\n" + formatElements(obs.Elements) + "\n请给出下一步动作 JSON。"
	out, err := chat(deciderSystem, user, obs.JPEG)
	if err != nil {
		return Action{}, err
	}
	var a Action
	a.Target = -1
	if err := json.Unmarshal([]byte(extractJSON(out)), &a); err != nil {
		return Action{}, fmt.Errorf("解析动作失败: %v (原文 %.80s)", err, out)
	}
	return a, nil
}

// reflect 反思:上一步动作 + 执行后截图 → 是否达成预期。
func reflect(act Action, obs Observation) (bool, string) {
	user := fmt.Sprintf("【上一步动作】%s %s\n请判断这步是否达到预期,输出 JSON。", act.Type, act.Reason)
	out, err := chat(reflectorSystem, user, obs.JPEG)
	if err != nil {
		return true, "" // 反思失败不阻断,视为通过
	}
	var r struct {
		Success bool   `json:"success"`
		Note    string `json:"note"`
	}
	if json.Unmarshal([]byte(extractJSON(out)), &r) != nil {
		return true, ""
	}
	return r.Success, r.Note
}

// formatElements 把控件编号列出(只列有文字/描述/可点的,减噪)。
func formatElements(els []Element) string {
	var b strings.Builder
	n := 0
	for i, e := range els {
		if e.Text == "" && e.Desc == "" && !e.Clickable {
			continue
		}
		label := e.Text
		if label == "" {
			label = e.Desc
		}
		click := ""
		if e.Clickable {
			click = " 可点"
		}
		fmt.Fprintf(&b, "#%d \"%s\"%s 中心(%.2f,%.2f)\n", i, label, click, e.CX, e.CY)
		n++
		if n >= 60 { // 控件太多时截断,省 token
			b.WriteString("...(更多略)\n")
			break
		}
	}
	if n == 0 {
		return "(无可用控件,依据截图判断)"
	}
	return b.String()
}

func progressOr(p string) string {
	if p == "" {
		return "(刚开始)"
	}
	return p
}
