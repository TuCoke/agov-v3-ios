// Package workflows 保存随产品交付的具体业务模板，内核不依赖本包。
package workflows

import (
	flows "autogov1/v2/core/workflow/engine"
)

// 【为什么这里不再用 JSON 模板】
//
// 原来 templates/ 下放着三份手写 JSON 流程（小红书发布-完整 / 小红书种草 / 闲鱼发闲置），
// 用 //go:embed templates/*.json 打进二进制。它们在真实使用里的问题越来越明显：
//
//  1. 只能表达固定动作序列，写不了条件、循环、重试和失败兜底 —— 页面一变就只能改 JSON 重发版；
//  2. 做不了"先看当前在哪个页面，再决定点哪里"这种判断，JSON 动作表表达不了；
//  3. 与 AI 结合不了：AI 要能现场判断、现场改写步骤，JSON 只能被整体替换；
//  4. 每次 App 改版都要人重新探屏、手改 JSON，而这类改动进不了代码评审，也没有测试守着。
//
// 所以流程模板改由【JS 脚本模板】承担（business/scripts/templates，走 script.dispatch 能力）：
// 能写逻辑、能调 AI、能被单元测试覆盖，参数表单仍然是平台固定的。
//
// 这里只保留代码里直接定义的流程（下面这个纯文字帖），它不依赖任何外部文件。
// 今后要加业务，请写 JS 脚本模板，不要再往 templates/ 里放 JSON。
//
// 注：原 //go:embed templates/*.json 已删除 —— 目录为空时 embed 会直接编译失败
// （pattern templates/*.json: no matching files found），删了文件不删 embed 连编译都过不去。
func init() {
	if err := flows.RegisterTemplates([]*flows.Flow{xhsTextFlow()}); err != nil {
		panic(err)
	}
}

// xhsTextFlow 小红书"写想法"纯文字帖模板(正文/标题为变量槽)。
// 步骤实机验证过;导航步固定,输入步用变量。发布步默认不带上(停在发布页)。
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
