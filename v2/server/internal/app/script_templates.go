package app

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/jsrunner"
	"autogov1/v2/business/scripts"
	perm "autogov1/v2/core/identity/access"
)

var scriptRunner *jsrunner.Runner
var scriptPlugin *jsrunner.Plugin

func initScriptTemplates() error {
	scriptPlugin = nil
	scriptRunner = nil
	if os.Getenv("AUTOGO_V2_JS_ENABLED") == "false" {
		return jsrunner.RegisterUnavailable(dispatchQ)
	}
	catalog, err := jsrunner.Load(scripts.Files())
	if err != nil {
		log.Printf("内置 JS 模板清单无效，已停用该插件：%v；其他能力继续可用", err)
		return jsrunner.RegisterUnavailable(dispatchQ)
	}
	max := 4
	if raw := os.Getenv("AUTOGO_V2_JS_MAX_PROCESSES"); raw != "" {
		max, err = strconv.Atoi(raw)
		if err != nil {
			log.Printf("JS 进程并发配置无效，已停用该插件")
			return jsrunner.RegisterUnavailable(dispatchQ)
		}
	}
	runner, err := jsrunner.New(jsrunner.Options{NodePath: os.Getenv("AUTOGO_V2_NODE"), MaxProcesses: max})
	if err != nil {
		log.Printf("内置 JS 模板未启用：%v；其他任务能力继续可用", err)
		return jsrunner.RegisterUnavailable(dispatchQ)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_, err = runner.NodeVersion(ctx)
	cancel()
	if err != nil {
		_ = runner.Shutdown(context.Background())
		log.Printf("内置 JS 模板未启用：%v", err)
		return jsrunner.RegisterUnavailable(dispatchQ)
	}
	// 【设备归属解析必须延迟取】
	//
	// hub.DeviceScopeResolver 是在 main 里较晚才赋值的（initOperations 之后），
	// 直接把它写进 Host 会拿到 nil —— JS 插件因此判定"装配缺少依赖"，
	// 而该错误会让 initOperations 整体失败、服务起不来（线上真机踩过：
	// 装好 Node 22 之后重启直接 初始化工具服务失败: JS 插件装配缺少依赖）。
	// 这里传一个包装函数：注册时不要求解析器已就绪，真正调用时再取当前值。
	resolveDevice := func(id string) (string, string) {
		if hub.DeviceScopeResolver == nil {
			return "", ""
		}
		return hub.DeviceScopeResolver(id)
	}
	plugin, err := jsrunner.Register(jsrunner.Host{Operations: operations, Queue: dispatchQ, Identity: currentPrincipal, ResolveDevice: resolveDevice, Admission: db.CheckDeviceAdmission, Preflight: schedulePreflight, ValidateResults: validateResultDestination, Log: func(device, message string) { h.Logf(device, "info", "[JS] %s", message) }}, runner, catalog)
	if err != nil {
		_ = runner.Shutdown(context.Background())
		return err
	}
	scriptRunner, scriptPlugin = runner, plugin
	log.Printf("内置 JS 模板已启用：%d 个模板，最多 %d 个 Node 进程", len(catalog.List()), max)
	return nil
}

// handleScriptTemplates 仅公开元数据。源码已嵌入服务端，不提供路径、源码或下载 API。
func handleScriptTemplates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "请求方法不支持", 405)
		return
	}
	actor := identityOf(r.Context())
	if !actor.Can(perm.ToolView) {
		http.Error(w, "无权访问", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	items := []jsrunner.Manifest{}
	if scriptPlugin != nil {
		items = scriptPlugin.List(operationPrincipal(actor))
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"available": scriptPlugin != nil, "items": items})
}
