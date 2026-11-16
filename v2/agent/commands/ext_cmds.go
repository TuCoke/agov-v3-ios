package commands

import (
	"errors"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"time"

	"autogov1/v2/agent/core"
	"autogov1/v2/agent/selfupdate"
	"autogov1/v2/sdk/files"
	"autogov1/v2/sdk/https"
	"autogov1/v2/sdk/media"
	"autogov1/v2/sdk/shell"
	"autogov1/v2/sdk/storages"
)

// 文件 / KV存储 / HTTP —— 对标 AutoGo files/storages/https 包。均查询类(回 op_result),纯 Go。
// 字段复用(不改 proto):
//
//	文件:Path=路径,Text=内容,Val=目标路径(copy/move)
//	KV:  By=表,Val=键,Text=值
//	HTTP:Val=URL,Text=body,Value=超时秒
func init() {
	// ---- files ----
	core.Register("file_read", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { fileRead(ctx, c) }) })
	core.Register("file_write", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { fileWrite(ctx, c, false) }) })
	core.Register("file_append", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { fileWrite(ctx, c, true) }) })
	core.Register("file_list", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { fileList(ctx, c) }) })
	core.Register("file_delete", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { fileDelete(ctx, c) }) })
	core.Register("clear_dir", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { clearDir(ctx, c) }) })
	// ---- 自更新 ----
	core.Register("self_update", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { selfUpdate(ctx, c) }) })
	core.Register("kernel_info", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { kernelInfo(ctx, c) }) })
	// ---- 远程 shell(运维/调试用)----
	core.Register("shell", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { runScript(ctx, c) }) })
	core.Register("file_copy", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { fileCopyMove(ctx, c, false) }) })
	core.Register("file_move", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { fileCopyMove(ctx, c, true) }) })
	core.Register("file_info", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { fileInfo(ctx, c) }) })
	// ---- storages (KV) ----
	core.Register("kv_get", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { kvGet(ctx, c) }) })
	core.Register("kv_put", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { kvPut(ctx, c) }) })
	core.Register("kv_delete", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { kvDelete(ctx, c) }) })
	core.Register("kv_list", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { kvList(ctx, c) }) })
	core.Register("kv_clear", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { kvClear(ctx, c) }) })
	// ---- https ----
	core.Register("http_get", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { httpGet(ctx, c) }) })
	core.Register("download", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { download(ctx, c) }) })
	core.Register("http_post", func(ctx *core.Ctx, c core.Cmd) { core.Go(ctx, func() { httpPost(ctx, c) }) })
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
	opResult(ctx, c.ID, true, fmt.Sprintf("GET 调用返回 HTTP %d", code),
		map[string]any{"code": code, "body": string(body), "len": len(body)})
}

func httpPost(ctx *core.Ctx, c core.Cmd) {
	code, body, err := https.Post(c.Val, []byte(c.Text), nil, c.Value)
	if err != nil {
		opResult(ctx, c.ID, false, "POST 失败: "+err.Error(), nil)
		return
	}
	opResult(ctx, c.ID, true, fmt.Sprintf("POST 调用返回 HTTP %d", code),
		map[string]any{"code": code, "body": string(body), "len": len(body)})
}

// clearDir 清空目录里的文件(保留目录本身,不递归)。
// 发布前清图片落地目录用:勾选是按位置点的,残留旧图会让位置全错。
func clearDir(ctx *core.Ctx, c core.Cmd) {
	if c.Path == "" {
		opResult(ctx, c.ID, false, "clear_dir 需要 path", nil)
		return
	}
	n, err := files.ClearDir(c.Path)
	if err != nil {
		opResult(ctx, c.ID, false, "清空目录失败: "+err.Error(), nil)
		return
	}
	// 删完通知媒体库重扫,否则相册里那些图的缩略图还挂着(记录没清),
	// 后面按位置勾选会把"已经不存在的图"也算进去。
	msg := fmt.Sprintf("已清空 %s(删除 %d 个文件)", c.Path, n)
	if out, e := media.ScanFile(c.Path); e == nil {
		msg += "(已通知媒体库)"
		_ = out
	}
	opResult(ctx, c.ID, true, msg, map[string]any{"removed": n, "path": c.Path})
}

// selfUpdate 自更新:下载新 agent.bin → 校验 sha256 → 备份旧 bin → 原子替换 → 立即重启。
//
// 复用 Cmd 现成字段:val=包地址, text=sha256, path=版本号。
// 不新增 proto 字段是有意的 —— 服务端那边也就少一处要同步改的地方。
//
// 更新即重启,不管手头的任务。这是明确的产品选择:更新是低频动作,
// 为了保住一个正在跑的任务而让新内核延迟生效(甚至等到下次开机),
// 会让"什么时候真的更新完了"变得不可预期,灰度和排障都无从谈起。
func selfUpdate(ctx *core.Ctx, c core.Cmd) {
	if c.Val == "" {
		opResult(ctx, c.ID, false, "self_update 需要 val(包地址)", nil)
		return
	}
	ver, err := selfupdate.ApplyContext(ctx.Context, selfupdate.Pkg{Arch: runtime.GOARCH, URL: c.Val, SHA256: c.Text, Version: c.Path})
	if errors.Is(err, selfupdate.ErrAlreadyCurrent) {
		opResult(ctx, c.ID, true, "已是目标版本，跳过更新", map[string]any{"version": ver, "skipped": true, "restarting": false})
		return
	}
	if err != nil {
		opResult(ctx, c.ID, false, "更新失败: "+err.Error(), nil)
		return
	}
	// 先把结果发出去再重启 —— Exec 之后本进程的一切(包括还没发出的 WS 帧)都没了,
	// 服务端那边就只剩一个没有回音的命令,分不清是装失败了还是装完重启了。
	opResult(ctx, c.ID, true,
		fmt.Sprintf("已装入新内核(版本 %s),正在重启;若连不上服务端会自动回滚", ver),
		map[string]any{"version": ver, "restarting": true})
	time.Sleep(600 * time.Millisecond) // 给 WS 一点时间把上面那条真正写出去

	if err := selfupdate.Restart(); err != nil {
		// 走到这里说明 Exec 失败了(bin 权限不对、路径没了…)。
		// agent.bin 已被替换成新版,直接退出,把重新拉起交给看护(它拉的就是这个路径 = 新版)。
		log.Printf("[update] 自重启失败,改为退出让看护拉起: %v", err)
		os.Exit(0)
	}
}

// kernelInfo 上报当前内核状态,供控制台展示"哪台在什么版本"。
func kernelInfo(ctx *core.Ctx, c core.Cmd) {
	bin := selfupdate.BinPath()
	opResult(ctx, c.ID, true, "内核信息", map[string]any{
		"bin":     bin,
		"version": selfupdate.RunningIdentity().Version,
		"sha256":  selfupdate.RunningIdentity().SHA256,
		"size":    selfupdate.RunningIdentity().Size,
	})
}

// runScript 执行下发的 shell 脚本,合并 stdout+stderr 回传。
//
// 字段:text=脚本内容(可多行),value=超时秒(默认 60)。
//
// 这是【任意命令执行】,权限等同 agent 自身(免 root 时是 shell uid,root 时是 root)。
// 服务端那边有 token 鉴权把门,这里不再做命令白名单 —— 白名单挡不住真正想绕的人,
// 却会让正常的运维脚本处处碰壁,反而逼人去找更糟的旁路。
func runScript(ctx *core.Ctx, c core.Cmd) {
	body := c.Text
	if strings.TrimSpace(body) == "" {
		opResult(ctx, c.ID, false, "shell 需要 text(脚本内容)", nil)
		return
	}
	sec := c.Value
	if sec <= 0 {
		sec = 60
	}
	out, err := shell.Script(body, time.Duration(sec)*time.Second)
	data := map[string]any{"output": out, "lines": len(strings.Split(strings.TrimRight(out, "\n"), "\n"))}
	if err != nil {
		// 失败也把输出带上:出错原因基本都在输出里,只回一句 "exit status 1" 没法排查
		data["error"] = err.Error()
		opResult(ctx, c.ID, false, "脚本执行失败: "+err.Error(), data)
		return
	}
	opResult(ctx, c.ID, true, "脚本执行完成", data)
}
