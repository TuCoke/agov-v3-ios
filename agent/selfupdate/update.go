package selfupdate

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Pkg 是一次更新的输入。
type Pkg struct {
	URL     string // 内核包(tar.gz)地址
	SHA256  string // 整包校验和(小写十六进制)
	Version string // 新内核版本号,写进槽里备查
}

// pendingFile 记「刚切过槽、还没确认新版活下来」。
//
// 存在它是因为:切槽 + 重启之后,新内核可能起得来也可能起不来。起不来的话
// 没人会来告诉服务端 —— 所以判断责任只能落在设备自己身上:启动后看到这个
// 标记还在,说明上一次切换后没能走到"确认成功"那一步,直接回滚。
const pendingFile = "update.pending"

// Apply 执行一次更新:下载到备槽 → 校验 → 切指针。
//
// 不负责重启。重启由调用方决定时机(agent 可能正在跑任务,不该说停就停)。
func Apply(p Pkg) (string, error) {
	if p.URL == "" {
		return "", fmt.Errorf("更新包地址为空")
	}
	if p.SHA256 == "" {
		// 不接受"不校验"的更新:内核跑在设备最底层,装错一次就是砖。
		// 宁可拒绝更新,也不要在没有校验的情况下换掉它。
		return "", fmt.Errorf("缺少 sha256,拒绝更新(内核包必须校验)")
	}
	target := Standby()

	// 决不能把【正在运行的槽】当成备槽清掉。
	//
	// 真机上出过这事:上一版切槽后没重启,active 指向 b、进程还跑在 a,
	// 于是 Standby() 算出备槽是 a —— 正好是运行中的那个,RemoveAll 一把
	// 连 agent.bin 带 so 全删了,进程一被杀就再也起不来(路径变成
	// "agent.bin (deleted)")。这种情况下宁可不更新,也不能把设备搞挂。
	if run := RunningSlot(); run != "" && run == target {
		return "", fmt.Errorf("备槽 %s 正是当前运行的槽(active=%s 与实际不一致),拒绝更新以免删掉运行中的内核",
			target, Active())
	}
	dir := Dir(target)

	// 备槽整个清掉重建:里面可能留着上上个版本的残骸,混着解包会得到
	// 一堆新旧混杂的文件 —— 正是双槽要避免的情况。
	if err := os.RemoveAll(dir); err != nil {
		return "", fmt.Errorf("清理备槽失败: %w", err)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("创建备槽失败: %w", err)
	}

	tmp := filepath.Join(Root, "kernel.tar.gz.part")
	defer os.Remove(tmp)
	sum, err := download(p.URL, tmp)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(sum, p.SHA256) {
		return "", fmt.Errorf("校验不通过(期望 %s,实际 %s),已丢弃", short(p.SHA256), short(sum))
	}
	if err := untar(tmp, dir); err != nil {
		return "", fmt.Errorf("解包失败: %w", err)
	}
	// 解出来必须真有 agent.bin,否则切过去就是个空槽,重启即失联
	bin := filepath.Join(dir, "agent.bin")
	if st, err := os.Stat(bin); err != nil || st.Size() == 0 {
		return "", fmt.Errorf("包里没有可用的 agent.bin,拒绝切换")
	}
	if err := os.Chmod(bin, 0755); err != nil {
		return "", fmt.Errorf("agent.bin 加执行权限失败: %w", err)
	}
	if p.Version != "" {
		_ = os.WriteFile(filepath.Join(dir, "version"), []byte(p.Version), 0644)
	}

	// 先立 pending 再切槽:顺序反过来的话,切完槽却没来得及写标记就断电,
	// 新版起不来也没人回滚,设备就永久失联了。
	if err := markPending(Active()); err != nil {
		return "", fmt.Errorf("写回滚标记失败,放弃切换: %w", err)
	}
	if err := Switch(target); err != nil {
		_ = clearPending()
		return "", err
	}
	return target, nil
}

// maxTries 新内核最多允许尝试几次启动。
//
// 超过就回滚。取 2 而不是 1:更新后的第一次启动本身就要消耗一次,
// 留一次余量给"首次启动恰好撞上网络抖动、没连上服务端"这类偶发情况。
// 取太大则崩溃的内核会反复重启很久才退回去,那段时间设备是失联的。
const maxTries = 2

// markPending 记下"从哪个槽切走的" + 已尝试次数,供回滚用。
// 格式:第一行=来源槽,第二行=已尝试次数,第三行=时间。
func markPending(from string) error {
	return os.WriteFile(filepath.Join(Root, pendingFile),
		[]byte(from+"\n0\n"+time.Now().Format(time.RFC3339)), 0644)
}

// bumpTries 尝试次数 +1,返回加完之后的值。
func bumpTries(from string, n int) int {
	n++
	_ = os.WriteFile(filepath.Join(Root, pendingFile),
		[]byte(fmt.Sprintf("%s\n%d\n%s", from, n, time.Now().Format(time.RFC3339))), 0644)
	return n
}

func clearPending() error { return os.Remove(filepath.Join(Root, pendingFile)) }

// Confirm 由新版内核在【确认自己能正常工作】之后调用(连上服务端算数)。
// 清掉标记就意味着这次更新落定,下次启动不会再回滚。
func Confirm() error {
	err := clearPending()
	if os.IsNotExist(err) {
		return nil // 没在更新,正常启动
	}
	return err
}

// RollbackIfPending 在启动早期调用。返回 (是否回滚了, 目标槽)。
//
// 判据是【尝试次数】而不是"看没看到标记"。这一点很容易写错,而且错了极隐蔽:
// 更新完成后的第一次启动,跑的正是新内核,它当然也会看到 pending ——
// 若见到就回滚,新内核每次都把自己退回去,更新永远不可能生效,
// 表面上还一切正常(切槽成功、进程在跑),只是重启后又回到旧版。
//
// 正确的语义是"给新内核几次机会":每次启动把计数 +1,连上服务端就 Confirm
// 清掉标记;只有连着几次都没能走到 Confirm,才判定它起不来并回滚。
//
// 放在启动早期是因为越往后越可能卡在初始化里(so 版本不配套会直接崩在
// 加载阶段),那样这段代码根本执行不到,设备就永久停在坏内核上了。
func RollbackIfPending() (bool, string) {
	b, err := os.ReadFile(filepath.Join(Root, pendingFile))
	if err != nil {
		return false, "" // 没有更新在途,正常启动
	}
	lines := strings.Split(string(b), "\n")
	from := strings.TrimSpace(lines[0])
	if from != slotA && from != slotB {
		_ = clearPending() // 标记坏了,清掉当没更新过 —— 总比据此乱切槽强
		return false, ""
	}
	tries := 0
	if len(lines) > 1 {
		tries, _ = strconv.Atoi(strings.TrimSpace(lines[1]))
	}
	if tries < maxTries {
		bumpTries(from, tries)
		return false, "" // 还有机会,继续跑这个内核
	}
	_ = Switch(from)
	_ = clearPending()
	return true, from
}

func download(url, dst string) (string, error) {
	cli := &http.Client{Timeout: 10 * time.Minute} // 内核包 10MB 级,弱网要给足
	resp, err := cli.Get(url)
	if err != nil {
		return "", fmt.Errorf("下载失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}
	f, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(f, h), resp.Body); err != nil {
		return "", fmt.Errorf("下载中断: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// untar 解 tar.gz 到目标目录。
//
// 只收顶层普通文件,不建子目录、不认软链 —— 内核包就是一把平铺的文件。
// 更重要的是防「..」穿越:包若是被人做过手脚,带上 ../../ 路径就能写到
// 槽外面去(比如覆盖启动脚本)。宁可拒绝也不解。
func untar(src, dstDir string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("不是有效的 gzip: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	n := 0
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue // 目录/软链一律跳过
		}
		name := filepath.Base(hdr.Name)
		if name == "." || name == ".." || name == "" || strings.ContainsAny(hdr.Name, "\\") {
			return fmt.Errorf("包里有可疑路径 %q,拒绝解包", hdr.Name)
		}
		out := filepath.Join(dstDir, name)
		w, err := os.OpenFile(out, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			return err
		}
		if _, err := io.Copy(w, tr); err != nil {
			_ = w.Close()
			return err
		}
		_ = w.Close()
		n++
	}
	if n == 0 {
		return fmt.Errorf("包是空的")
	}
	return nil
}

func short(s string) string {
	if len(s) > 12 {
		return s[:12] + "…"
	}
	return s
}
