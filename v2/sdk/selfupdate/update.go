package selfupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Pkg 是一次更新的输入。热更包就是一个裸 agent.bin(不是 tar,不含 .so)。
type Pkg struct {
	URL     string // 新 agent.bin 的地址
	SHA256  string // bin 的校验和(小写十六进制)
	Version string // 新版本号(时间戳定长串),写进 .ver 备查/比较
}

// Apply 执行一次更新:下载新 bin → 校验 → 备份旧 bin → 原子替换。
//
// 不负责重启。重启由调用方决定时机(见 Restart)。
func Apply(p Pkg) (string, error) {
	if p.URL == "" {
		return "", fmt.Errorf("更新包地址为空")
	}
	if p.SHA256 == "" {
		// 不接受"不校验"的更新:内核跑在设备最底层,装错一次就等于失联。
		return "", fmt.Errorf("缺少 sha256,拒绝更新(内核必须校验)")
	}
	// 拒绝降级(anti-rollback):目标必须比当前新。版本是定长时间戳串,字符串比较即时间序。
	// 防的是"被塞一个已知有问题的旧版"以及重复推同一版空跑。
	if cur := CurrentVersion(); cur != "" && p.Version != "" && p.Version <= cur {
		return "", fmt.Errorf("目标版本 %s 不高于当前 %s,跳过", p.Version, cur)
	}

	bin := BinPath()
	stage := stagePath()
	defer os.Remove(stage)

	sum, err := download(p.URL, stage)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(sum, p.SHA256) {
		return "", fmt.Errorf("校验不通过(期望 %s,实际 %s),已丢弃", short(p.SHA256), short(sum))
	}
	if st, err := os.Stat(stage); err != nil || st.Size() == 0 {
		return "", fmt.Errorf("下载到的 bin 为空,拒绝替换")
	}
	if err := os.Chmod(stage, 0755); err != nil {
		return "", fmt.Errorf("agent.bin 加执行权限失败: %w", err)
	}

	// 备份当前 bin 供回滚。用 copy 不用 rename:rename 会让 bin 名字消失一瞬,
	// 那一瞬看护/开机若来拉起就扑空;copy 之后 bin 始终在。
	if err := copyFile(bin, bakPath()); err != nil {
		return "", fmt.Errorf("备份当前内核失败,放弃更新: %w", err)
	}

	// 先立 pending 再替换:顺序反了的话,替换完还没写标记就断电,
	// 新版起不来也没人回滚,设备就永久失联。
	if err := markPending(CurrentVersion()); err != nil {
		return "", fmt.Errorf("写回滚标记失败,放弃更新: %w", err)
	}

	// 原子替换:Linux 允许 rename 覆盖【正在运行的可执行文件】—— 旧进程续用旧 inode,
	// 文件名从此指向新 bin。这一步是原子的,没有"半新半旧"的中间态。
	if err := os.Rename(stage, bin); err != nil {
		_ = clearPending()
		return "", fmt.Errorf("替换内核失败: %w", err)
	}
	if p.Version != "" {
		_ = os.WriteFile(versionPath(), []byte(p.Version), 0644)
	}
	return p.Version, nil
}

// maxTries 新内核最多允许几次启动没能"确认成功"。超过就回滚。
//
// 取 2 而不是 1:更新后的第一次启动本身就要消耗一次,留一次余量给
// "首次启动恰好撞上网络抖动、没连上服务端"这类偶发。取太大则坏内核会反复
// 重启很久才退回去,那段时间设备是失联的。
const maxTries = 2

// pendingFile 内容:第一行=更新前的版本号(回滚时恢复),第二行=已尝试次数,第三行=时间。
func markPending(fromVer string) error {
	return os.WriteFile(pendingPath(),
		[]byte(fromVer+"\n0\n"+time.Now().Format(time.RFC3339)), 0644)
}

func bumpTries(fromVer string, n int) int {
	n++
	_ = os.WriteFile(pendingPath(),
		[]byte(fmt.Sprintf("%s\n%d\n%s", fromVer, n, time.Now().Format(time.RFC3339))), 0644)
	return n
}

func clearPending() error { return os.Remove(pendingPath()) }

// Confirm 由新版内核在【确认自己能正常工作】之后调用(连上服务端算数)。
// 清掉标记 = 这次更新落定,下次启动不会再回滚。
func Confirm() error {
	err := clearPending()
	if os.IsNotExist(err) {
		return nil // 没在更新,正常启动
	}
	return err
}

// RollbackIfPending 在启动早期调用。返回 (是否回滚了, 回滚到的版本)。
//
// 判据是【尝试次数】而不是"看没看到标记"—— 这点极易写错且错得隐蔽:更新完成后的
// 第一次启动跑的正是新内核,它当然也会看到 pending;若见到就回滚,新内核每次都把
// 自己退回去,更新永远不生效,表面还一切正常。正确语义是"给新内核几次机会":每次
// 启动 +1,连上服务端就 Confirm 清标记;连着 maxTries 次都没走到 Confirm,才回滚。
//
// 放在启动早期:越往后越可能卡在初始化(so 不配套会崩在加载阶段),那样这段根本
// 执行不到,设备就永久停在坏内核上了。
func RollbackIfPending() (bool, string) {
	b, err := os.ReadFile(pendingPath())
	if err != nil {
		return false, "" // 没有更新在途,正常启动
	}
	lines := strings.Split(string(b), "\n")
	fromVer := strings.TrimSpace(lines[0])
	tries := 0
	if len(lines) > 1 {
		tries, _ = strconv.Atoi(strings.TrimSpace(lines[1]))
	}
	if tries < maxTries {
		bumpTries(fromVer, tries)
		return false, "" // 还有机会,继续跑当前内核
	}
	// 用满机会仍没确认成功 → 回滚:把 .bak 换回 bin。
	// 没有备份可回滚就只能清标记接着跑(总比据坏标记乱动强)。
	if _, err := os.Stat(bakPath()); err != nil {
		_ = clearPending()
		return false, ""
	}
	// rename 覆盖当前(坏的)bin:当前进程续用旧 inode,文件名指回旧好版;
	// 下次拉起就是旧好版。
	if err := os.Rename(bakPath(), BinPath()); err != nil {
		_ = clearPending()
		return false, ""
	}
	if fromVer != "" {
		_ = os.WriteFile(versionPath(), []byte(fromVer), 0644)
	}
	_ = clearPending()
	return true, fromVer
}

func download(url, dst string) (string, error) {
	cli := &http.Client{Timeout: 10 * time.Minute} // 内核包 ~7MB,弱网要给足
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

func short(s string) string {
	if len(s) > 12 {
		return s[:12] + "…"
	}
	return s
}
