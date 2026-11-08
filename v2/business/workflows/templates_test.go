package workflows

// 内置流程的守卫测试。
//
// 【替代了什么】原来 core/workflow/engine 里有一组测试直接读 templates/*.json，
// 用来保证"手写 JSON 没被改坏"。那些 JSON 已经删掉（业务流程改由 JS 脚本模板承担），
// 但"内置流程必须有平台和意图、状态必须是已验证"这条约束仍然要守住 ——
// 少了平台/意图，按「平台+类型」查询就找不到它，派发会静默失败。

import (
	"strings"
	"testing"

	flows "autogov1/v2/core/workflow/engine"
)

func TestBuiltinTemplatesHavePlatformAndIntent(t *testing.T) {
	defs := []*flows.Flow{xhsTextFlow()}
	for _, f := range defs {
		if f == nil {
			t.Fatal("内置流程为空")
		}
		if f.Name == "" {
			t.Error("内置流程没有名字")
		}
		if f.Platform == "" {
			t.Errorf("流程「%s」没有平台：按平台+类型派发时查不到它", f.Name)
		}
		if f.Intent == "" {
			t.Errorf("流程「%s」没有意图：按平台+类型派发时查不到它", f.Name)
		}
		if f.Status != "verified" {
			t.Errorf("流程「%s」状态是 %q：只有 verified 的流程才允许被派发", f.Name, f.Status)
		}
		if len(f.Steps) == 0 {
			t.Errorf("流程「%s」一步都没有", f.Name)
		}
		// 变量声明与步骤里引用必须对得上：声明了不用没事，用了没声明会在派发时炸。
		declared := map[string]bool{}
		for _, v := range f.Vars {
			declared[v] = true
		}
		for _, s := range f.Steps {
			if s.Var != "" && !declared[s.Var] {
				t.Errorf("流程「%s」用到了没声明的变量 %q", f.Name, s.Var)
			}
		}
	}
}

// 注册必须已经发生过（init 里做过），且重复注册要被拒绝 ——
// RegisterTemplates 的语义是"只在启动期调用一次"，重复注册返回错误是它的契约，
// 这里用一次重复注册来确认这条契约还在（init 已经登记过同名流程）。
func TestRegisterBuiltinTemplatesRejectsDuplicate(t *testing.T) {
	err := flows.RegisterTemplates([]*flows.Flow{xhsTextFlow()})
	if err == nil {
		t.Fatal("重复注册同一份内置流程应当报错：否则不同装配方会互相覆盖模板")
	}
	if !strings.Contains(err.Error(), "重复") {
		t.Fatalf("错误信息应说明是重复注册，实际: %v", err)
	}
}
