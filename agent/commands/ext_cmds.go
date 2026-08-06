package commands

import (
	"fmt"

	"autogov1/agent/core"
	"autogov1/agent/files"
	"autogov1/agent/https"
	"autogov1/agent/media"
	"autogov1/agent/storages"
)

// 文件 / KV存储 / HTTP —— 对标 AutoGo files/storages/https 包。均查询类(回 op_result),纯 Go。
// 字段复用(不改 proto):
//   文件:Path=路径,Text=内容,Val=目标路径(copy/move)
//   KV:  By=表,Val=键,Text=值
//   HTTP:Val=URL,Text=body,Value=超时秒
func init() {
	// ---- files ----
	core.Register("file_read", func(ctx *core.Ctx, c core.Cmd) { go fileRead(ctx, c) })
	core.Register("file_write", func(ctx *core.Ctx, c core.Cmd) { go fileWrite(ctx, c, false) })
	core.Register("file_append", func(ctx *core.Ctx, c core.Cmd) { go fileWrite(ctx, c, true) })
	core.Register("file_list", func(ctx *core.Ctx, c core.Cmd) { go fileList(ctx, c) })
	core.Register("file_delete", func(ctx *core.Ctx, c core.Cmd) { go fileDelete(ctx, c) })
	core.Register("file_copy", func(ctx *core.Ctx, c core.Cmd) { go fileCopyMove(ctx, c, false) })
	core.Register("file_move", func(ctx *core.Ctx, c core.Cmd) { go fileCopyMove(ctx, c, true) })
	core.Register("file_info", func(ctx *core.Ctx, c core.Cmd) { go fileInfo(ctx, c) })
	// ---- storages (KV) ----
	core.Register("kv_get", func(ctx *core.Ctx, c core.Cmd) { go kvGet(ctx, c) })
	core.Register("kv_put", func(ctx *core.Ctx, c core.Cmd) { go kvPut(ctx, c) })
	core.Register("kv_delete", func(ctx *core.Ctx, c core.Cmd) { go kvDelete(ctx, c) })
	core.Register("kv_list", func(ctx *core.Ctx, c core.Cmd) { go kvList(ctx, c) })
	core.Register("kv_clear", func(ctx *core.Ctx, c core.Cmd) { go kvClear(ctx, c) })
	// ---- https ----
	core.Register("http_get", func(ctx *core.Ctx, c core.Cmd) { go httpGet(ctx, c) })
	core.Register("download", func(ctx *core.Ctx, c core.Cmd) { go download(ctx, c) })
	core.Register("http_post", func(ctx *core.Ctx, c core.Cmd) { go httpPost(ctx, c) })
}

// ---- files ----

func fileRead(ctx *core.Ctx, c core.Cmd) {
	s, err := files.Read(c.Path)
	if err != nil {
		opResult(ctx, c.ID, false, "读文件失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, "已读 "+c.Path, map[string]any{"path": c.Path, "content": s, "size": len(s)})
}

func fileWrite(ctx *core.Ctx, c core.Cmd, appendMode bool) {
	var err error
	if appendMode {
		err = files.Append(c.Path, c.Text)
	} else {
		err = files.Write(c.Path, c.Text)
	}
	if err != nil {
		opResult(ctx, c.ID, false, "写文件失败: "+err.Error(), nil)
		return
	}
	act := "已写"
	if appendMode {
		act = "已追加"
	}
	opResult(ctx, c.ID, true, act+" "+c.Path+fmt.Sprintf("(%d 字节)", len(c.Text)), nil)
}

func fileList(ctx *core.Ctx, c core.Cmd) {
	es, err := files.ListDir(c.Path)
	if err != nil {
		opResult(ctx, c.ID, false, "列目录失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, fmt.Sprintf("%s 下 %d 项", c.Path, len(es)), map[string]any{"path": c.Path, "entries": es})
}

func fileDelete(ctx *core.Ctx, c core.Cmd) {
	if err := files.Remove(c.Path); err != nil {
		opResult(ctx, c.ID, false, "删除失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, "已删除 "+c.Path, nil)
}

func fileCopyMove(ctx *core.Ctx, c core.Cmd, move bool) {
	var err error
	act := "复制"
	if move {
		act = "移动"
		err = files.Move(c.Path, c.Val)
	} else {
		err = files.Copy(c.Path, c.Val)
	}
	if err != nil {
		opResult(ctx, c.ID, false, act+"失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, fmt.Sprintf("已%s %s -> %s", act, c.Path, c.Val), nil)
}

func fileInfo(ctx *core.Ctx, c core.Cmd) {
	// 存在性查询:不存在也算查询成功(exists:false),不当错误——否则 LLM 收到"错误"而非干净结果。
	if !files.Exists(c.Path) {
		opResult(ctx, c.ID, true, "不存在: "+c.Path, map[string]any{"path": c.Path, "exists": false})
		return
	}
	md5, _ := files.GetMd5(c.Path)
	info := map[string]any{
		"path": c.Path, "exists": true,
		"name": files.GetName(c.Path), "ext": files.GetExtension(c.Path),
		"isDir": files.IsDir(c.Path), "isFile": files.IsFile(c.Path), "md5": md5,
	}
	opResult(ctx, c.ID, true, "信息: "+c.Path, info)
}

// ---- storages (KV) ----

func kvGet(ctx *core.Ctx, c core.Cmd) {
	opResult(ctx, c.ID, true, "kv get", map[string]any{"table": c.By, "key": c.Val, "value": storages.Get(c.By, c.Val)})
}

func kvPut(ctx *core.Ctx, c core.Cmd) {
	if err := storages.Put(c.By, c.Val, c.Text); err != nil {
		opResult(ctx, c.ID, false, "kv put 失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, fmt.Sprintf("已存 %s[%s]", c.By, c.Val), nil)
}

func kvDelete(ctx *core.Ctx, c core.Cmd) {
	if err := storages.Remove(c.By, c.Val); err != nil {
		opResult(ctx, c.ID, false, "kv delete 失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, fmt.Sprintf("已删 %s[%s]", c.By, c.Val), nil)
}

func kvList(ctx *core.Ctx, c core.Cmd) {
	opResult(ctx, c.ID, true, "kv list "+c.By, map[string]any{"table": c.By, "all": storages.GetAll(c.By)})
}

func kvClear(ctx *core.Ctx, c core.Cmd) {
	if err := storages.Clear(c.By); err != nil {
		opResult(ctx, c.ID, false, "kv clear 失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, "已清空表 "+c.By, nil)
}

// ---- https ----

// download 设备侧下载文件落地。Val=url,Path=保存路径,Value=超时秒,On=下载后是否入媒体库。
//
// 为什么不能用 http_get 顶替:那条把响应体转成 string 走 JSON 回传给服务端 ——
// 二进制会被 UTF-8 编码毁掉,而且几百 KB 的图片传回服务端再喂给模型也毫无意义。
// 下载这件事的产物应该留在设备上,回传的只是"多大、存哪了"。
func download(ctx *core.Ctx, c core.Cmd) {
	if c.Val == "" || c.Path == "" {
		opResult(ctx, c.ID, false, "download 需要 url 与 path", nil)
		return
	}
	code, n, err := https.Download(c.Val, c.Path, c.Value)
	if err != nil {
		opResult(ctx, c.ID, false, fmt.Sprintf("下载失败(HTTP %d): %v", code, err), nil)
		return
	}
	msg := fmt.Sprintf("已下载 %d 字节 -> %s", n, c.Path)
	data := map[string]any{"code": code, "size": n, "path": c.Path}
	if c.On { // 入媒体库:不扫的话文件在那儿但相册看不见
		if out, e := media.ScanFile(c.Path); e == nil {
			msg += "(已加入媒体库)"
			data["scan"] = out
		} else {
			msg += "(入媒体库失败: " + e.Error() + ")"
		}
	}
	opResult(ctx, c.ID, true, msg, data)
}

func httpGet(ctx *core.Ctx, c core.Cmd) {
	code, body, err := https.Get(c.Val, c.Value)
	if err != nil {
		opResult(ctx, c.ID, false, "GET 失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, fmt.Sprintf("GET %s -> %d", c.Val, code),
		map[string]any{"code": code, "body": string(body), "len": len(body)})
}

func httpPost(ctx *core.Ctx, c core.Cmd) {
	code, body, err := https.Post(c.Val, []byte(c.Text), nil, c.Value)
	if err != nil {
		opResult(ctx, c.ID, false, "POST 失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, fmt.Sprintf("POST %s -> %d", c.Val, code),
		map[string]any{"code": code, "body": string(body), "len": len(body)})
}
