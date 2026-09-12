package mcp

import "testing"

// 模型被允许"先想再答",所以解析必须扛得住前面那段自然语言。
//
// 这些用例全部来自真机:兜底触发时模型回的就是这种"先解释、再给结论"的文本
// (有一次它完整判断出「暂不升级」该点,却因为一个 JSON 都没给而白跑一趟)。
func TestParseLocateToleratesThinking(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantOK  bool
		wantX   float64
		wantErr bool
	}{
		{
			name:   "思考在前,JSON 收尾",
			in:     "我看到弹窗里有「暂不升级」和「立即下载与更新」,应该点前者。\n{\"found\":true,\"x\":0.30,\"y\":0.85}",
			wantOK: true, wantX: 0.30,
		},
		{
			// 【取最后一个而不是第一个】的理由:思考里会复述格式示例
			name:   "思考里复述了示例,结论在最后",
			in:     "如果没有就该输出 {\"found\":false},但这里确实有。\n{\"found\":true,\"x\":0.5,\"y\":0.5}",
			wantOK: true, wantX: 0.5,
		},
		{
			name:   "带 markdown 围栏",
			in:     "判断如下:\n```json\n{\"found\":false}\n```",
			wantOK: false,
		},
		{
			name:   "0..1000 量纲要归一化",
			in:     "{\"found\":true,\"x\":300,\"y\":850}",
			wantOK: true, wantX: 0.3,
		},
		{
			// 这种就是真机上那次:通篇没有 JSON,只能判失败(但错误信息要截断)
			name:    "通篇自然语言,没有 JSON",
			in:      "我需要先关闭这个弹窗,然后才能继续操作。我应该点击「暂不升级」。",
			wantErr: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok, x, _, err := parseLocate(c.in)
			if c.wantErr {
				if err == nil {
					t.Fatal("应当报错(没有 JSON 可解析)")
				}
				return
			}
			if err != nil {
				t.Fatalf("不该报错: %v", err)
			}
			if ok != c.wantOK {
				t.Errorf("found = %v,期望 %v", ok, c.wantOK)
			}
			if c.wantOK && (x < c.wantX-0.001 || x > c.wantX+0.001) {
				t.Errorf("x = %v,期望 %v", x, c.wantX)
			}
		})
	}
}

// 模型不守格式时会回几百字,这段原文会一路进设备日志再推到控制台 ——
// 一次失败刷掉半屏。必须截断,而且要按【字符】切,别把中文劈成乱码。
func TestEllipsisCutsByRune(t *testing.T) {
	s := "关闭弹窗关闭弹窗关闭弹窗"
	got := ellipsis(s, 4)
	if got != "关闭弹窗…" {
		t.Errorf("按字符截断应得「关闭弹窗…」,实际 %q", got)
	}
	if ellipsis("短", 10) != "短" {
		t.Error("没超长就不该动它")
	}
}
