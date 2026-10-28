// Package workflows 保存随产品交付的具体业务模板，内核不依赖本包。
package workflows

import (
	flows "autogov1/v2/core/workflow/engine"
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed templates/*.json
var templates embed.FS

func init() {
	entries, err := templates.ReadDir("templates")
	if err != nil {
		panic(err)
	}
	definitions := []*flows.Flow{xhsTextFlow()}
	for _, entry := range entries {
		body, err := templates.ReadFile("templates/" + entry.Name())
		if err != nil {
			panic(err)
		}
		var f flows.Flow
		if json.Unmarshal(body, &f) != nil {
			panic(fmt.Errorf("内置业务模板无效: %s", entry.Name()))
		}
		definitions = append(definitions, &f)
	}
	if err := flows.RegisterTemplates(definitions); err != nil {
		panic(err)
	}
}

// xhsTextFlow 小红书"写想法"纯文字帖模板(正文/标题为变量槽)。
// 步骤实机验证过;导航步固定,输入步用变量。发布步默认带上(供真跑)。
func xhsTextFlow() *flows.Flow {
	return &flows.Flow{
		Name:     "小红书发文字",
		App:      "com.xingin.xhs",
		Owner:    "default",
		Platform: "xhs",
		Intent:   "文字", // 和 平台 一起当派发查询键(见 dispatch.resolveFlow)
		Status:   "verified",
		Source:   "human",
		Vars:     []string{"正文", "标题"},
		Steps: []flows.Step{
			{Do: "亮屏"}, // 先点亮(否则黑屏上跑、OCR 全黑)
			{Do: "等", Sec: 1},
			{Do: "强停App", Val: "com.xingin.xhs"}, // 杀掉旧任务,保证冷启到首页
			{Do: "等", Sec: 1},
			{Do: "打开App", Val: "com.xingin.xhs"},
			{Do: "等", Sec: 6},
			{Do: "点坐标", X: 0.5, Y: 0.955}, // + 发布
			{Do: "等", Sec: 3},
			{Do: "找字点", Val: "写文字"},
			{Do: "等", Sec: 3},
			{Do: "点坐标", X: 0.5, Y: 0.4}, // 聚焦正文
			{Do: "等", Sec: 1},
			{Do: "输入中文", Var: "正文"}, // ← 变量槽
			{Do: "等", Sec: 1},
			{Do: "找字点", Val: "下一步"}, // → 卡片预览
			{Do: "等", Sec: 3},
			{Do: "找字点", Val: "下一步"}, // → 发布页
			{Do: "等", Sec: 3},
			{Do: "找字点", Val: "取消", Opt: true}, // 关权限框(仅首次;没有则跳过)
			{Do: "等", Sec: 1},
			// ⚠️ 安全起见种子模板到"发布页"即止(不含"发布笔记",避免误发真账号)。
			// 需真发布时,在此追加一步:{Do:"找字点", Val:"发布笔记"}。
		},
	}
}
