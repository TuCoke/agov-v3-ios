package brain

import (
	"errors"
	"testing"
)

// 这几条测的是【选模型】的规矩,而不是"函数跑不跑得通"。
// 它们全都对应一种真实事故:模型选错了,而现象是"每一步都点空",
// 看起来完全像是设备坏了 —— 没有哪条日志会指向"用了另一个模型"。

func withResolver(t *testing.T, fn func(tenantID, modelID string) (ModelRef, error)) {
	t.Helper()
	prev := ResolveModel
	ResolveModel = fn
	t.Cleanup(func() { ResolveModel = prev })
}

// 点名的模型取不到时【必须报错】,绝不悄悄换一条。
//
// 悄悄回落的后果:用户在对话里选了 A、界面上显示 A、日志里写着 A,实际跑的是 B。
// 效果对不上,而排查时没有任何线索指向模型 —— 这正是要在这里钉死的行为。
func TestPickConfig_NamedModelMissing_MustFail(t *testing.T) {
	t.Setenv("LLM_API_KEY", "k")
	t.Setenv("LLM_BASE_URL", "https://example.com/v1")
	t.Setenv("LLM_MODEL", "env-model")

	boom := errors.New("模型不存在或无权访问")
	withResolver(t, func(_, _ string) (ModelRef, error) { return ModelRef{}, boom })

	if _, err := PickConfig("t1", "lm_someone_elses"); err == nil {
		t.Fatal("点名了一个取不到的模型,却没有报错 —— 它会悄悄回落到 llm.env 的模型")
	}
}

// 没点名时取不到,才允许回落到 llm.env。
// 这一条是给"没接数据库的本地开发 / 命令行版"留的:库里一条都没配时,
// 回落成功比报"还没有配置任何模型"有用。
func TestPickConfig_NoNameFallsBackToEnv(t *testing.T) {
	t.Setenv("LLM_API_KEY", "k")
	t.Setenv("LLM_BASE_URL", "https://example.com/v1")
	t.Setenv("LLM_MODEL", "env-model")

	withResolver(t, func(_, _ string) (ModelRef, error) { return ModelRef{}, errors.New("库里没有") })

	cfg, err := PickConfig("t1", "")
	if err != nil {
		t.Fatalf("没点名模型时应该回落到 llm.env,却报错了: %v", err)
	}
	if cfg.Model != "env-model" {
		t.Fatalf("回落后应该用 llm.env 的模型,实际是 %q", cfg.Model)
	}
}

// 库里取到时,三元组【全部】来自库,不能有一项还沿用环境变量。
//
// 混用是最难查的一种:比如 BaseURL 用了库里的、APIKey 还是 llm.env 那把,
// 表现是 401 —— 而界面上这条模型的 key 明明是对的。
func TestPickConfig_ResolvedOverridesEnvCompletely(t *testing.T) {
	t.Setenv("LLM_API_KEY", "env-key")
	t.Setenv("LLM_BASE_URL", "https://env.example.com/v1")
	t.Setenv("LLM_MODEL", "env-model")

	withResolver(t, func(_, _ string) (ModelRef, error) {
		return ModelRef{ID: "lm_1", Name: "库里那条", APIKey: "db-key",
			BaseURL: "https://db.example.com/v4", Model: "db-model"}, nil
	})

	cfg, err := PickConfig("t1", "lm_1")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "db-key" || cfg.BaseURL != "https://db.example.com/v4" || cfg.Model != "db-model" {
		t.Fatalf("三元组没有全部来自库: key=%q base=%q model=%q", cfg.APIKey, cfg.BaseURL, cfg.Model)
	}
	// Label 是给日志和回执用的:日志里只写 API 模型名的话,
	// 同一个模型配了两条(不同 key/不同端点)就分不清用的哪条。
	if cfg.Label != "库里那条" {
		t.Fatalf("Label 应该是模型在界面上的名字,实际是 %q", cfg.Label)
	}
}

// 一条都没有时给一句人能照着做的话,而不是 nil 或空 Config。
// 空 Config 会一路传到 Manager.Start,报成"模型配置不完整" —— 那句话
// 看不出到底是没配、还是配了但缺一项。
func TestPickConfig_NothingConfigured(t *testing.T) {
	t.Setenv("LLM_API_KEY", "")
	t.Setenv("LLM_BASE_URL", "")
	t.Setenv("LLM_MODEL", "")
	withResolver(t, nil)

	if _, err := PickConfig("t1", ""); err == nil {
		t.Fatal("什么都没配却没有报错")
	}
}
