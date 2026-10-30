package commands

import "autogov1/v2/sdk/core"

// opResult 回一条命令执行结果(统一信封)。
//   - id 非空:原样回填,供服务端「查询往返」按请求 id 配对(app_list/device_info 等查询类命令用)。
//   - data 非空:结构化返回(会 JSON 序列化进 data 字段),供 LLM/控制台消费。
//
// 动作类命令(卸载/清数据等)传 id=c.ID、data=nil 即可,只回 ok/msg。
func opResult(ctx *core.Ctx, id string, ok bool, msg string, data any) {
	m := map[string]any{"type": "op_result", "deviceId": ctx.ID, "ok": ok, "msg": msg}
	if id != "" {
		m["id"] = id
	}
	if data != nil {
		m["data"] = data
	}
	_ = ctx.Conn.WriteJSON(m)
}
