package selfupdate

import (
	"autogov1/v2/protocol"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// ErrAlreadyCurrent 表示已运行目标版本；调用方应回报跳过，不能重启。
var ErrAlreadyCurrent = errors.New("已是目标版本，跳过更新")

// Pkg 是一次更新的输入。热更包就是一个裸 agent.bin(不是 tar,不含 .so)。
type Pkg struct {
	Arch    string // 实际设备执行器指定的架构，不能来自未经验证的下载包
	URL     string // 新 agent.bin 的地址
	SHA256  string // bin 的校验和(小写十六进制)
	Version string // 新版本号(时间戳定长串),写进 .ver 备查/比较
}

// Apply 执行一次更新:下载新 bin → 校验 → 备份旧 bin → 原子替换。
//
// 不负责重启。重启由调用方决定时机(见 Restart)。
func Apply(p Pkg) (string, error) { return ApplyContext(context.Background(), p) }

func ApplyContext(ctx context.Context, p Pkg) (string, error) {

	if p.URL == "" {
		return "", fmt.Errorf("更新包地址为空")
	}
	if p.SHA256 == "" {
		// 不接受"不校验"的更新:内核跑在设备最底层,装错一次就等于失联。
		return "", fmt.Errorf("缺少 sha256,拒绝更新(内核必须校验)")
	}
	digest, err := hex.DecodeString(p.SHA256)
	if err != nil || len(digest) != sha256.Size {
		return "", fmt.Errorf("内核 SHA256 格式无效")
	}
	if len(p.Version) > 96 {
		return "", fmt.Errorf("内核版本无效")
	}
	if _, err := protocol.CompareKernelVersions(p.Version, p.Version); err != nil {
		return "", err
	}
	current := CurrentVersion()
	if BuildVersion != "" {
		current = BuildVersion
	}
	if cur := current; cur != "" {
		compared, err := protocol.CompareKernelVersions(p.Version, cur)
		if err != nil {
			return "", err
		}
		if compared == 0 {
			return p.Version, ErrAlreadyCurrent
		}
		if compared < 0 {
			return "", fmt.Errorf("目标版本低于当前版本，拒绝降级")
		}
	}

	// 两种布局共享版本准入，跳过时不能创建备槽或改动 active。
	if slot, ok := InSlotLayout(); ok {
		return applyToSlot(ctx, p, slot)
	}
	bin := BinPath()
	stage := stagePath()
	defer os.Remove(stage)

	sum, err := downloadContext(ctx, p.URL, stage)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(sum, p.SHA256) {
		return "", fmt.Errorf("校验不通过(期望 %s,实际 %s),已丢弃", short(p.SHA256), short(sum))
	}
	if st, err := os.Stat(stage); err != nil || st.Size() == 0 {
		return "", fmt.Errorf("下载到的 bin 为空,拒绝替换")
	}
	if p.Arch != "" {
		if err := validateExecutable(stage, p.Arch); err != nil {
			return "", err
		}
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
	if err := markPending(current); err != nil {
		return "", fmt.Errorf("写回滚标记失败,放弃更新: %w", err)
	}

	// 原子替换:Linux 允许 rename 覆盖【正在运行的可执行文件】—— 旧进程续用旧 inode,
	// 文件名从此指向新 bin。这一步是原子的,没有"半新半旧"的中间态。
	if err := os.Rename(stage, bin); err != nil {
		_ = clearPending()
		return "", fmt.Errorf("替换内核失败: %w", err)
	}
	if p.Version != "" {
		if err := writeState(versionPath(), []byte(p.Version), 0644); err != nil {
			return "", fmt.Errorf("内核已替换但版本状态落盘失败，结果需核对: %w", err)
		}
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
	return writeState(pendingPath(),
		[]byte(fromVer+"\n0\n"+time.Now().Format(time.RFC3339)), 0644)
}

func bumpTries(fromVer string, n int) (int, error) {
	n++
	err := writeState(pendingPath(),
		[]byte(fmt.Sprintf("%s\n%d\n%s", fromVer, n, time.Now().Format(time.RFC3339))), 0644)
	return n, err
}

func clearPending() error {
	if err := os.Remove(pendingPath()); err != nil {
		return err
	}
	return syncUpdateDirectory(pendingPath())
}

// Confirm 由新版内核在【确认自己能正常工作】之后调用(连上服务端算数)。
// 清掉标记 = 这次更新落定,下次启动不会再回滚。
func Confirm() error {
	if _, ok := InSlotLayout(); ok {
		if err := confirmSlot(); err != nil {
			return err
		}
	}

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
// RollbackIfPending 保留原调用契约；启动入口必须使用带错误的严格版本。
func RollbackIfPending() (bool, string) {
	rolled, version, _ := RollbackIfPendingDetailed()
	return rolled, version
}

func RollbackIfPendingDetailed() (bool, string, error) {
	if _, ok := InSlotLayout(); ok {
		if rolled, version, err, handled := rollbackSlotIfPending(); handled {
			return rolled, version, err
		}
	}

	b, err := os.ReadFile(pendingPath())
	if os.IsNotExist(err) {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	lines := strings.Split(string(b), "\n")
	if len(lines) < 3 {
		return false, "", fmt.Errorf("回滚状态损坏，拒绝清除标记")
	}
	fromVer := strings.TrimSpace(lines[0])
	tries, err := strconv.Atoi(strings.TrimSpace(lines[1]))
	if err != nil || tries < 0 {
		return false, "", fmt.Errorf("回滚计数损坏")
	}
	if tries < maxTries {
		_, err := bumpTries(fromVer, tries)
		return false, "", err
	}
	if _, err := os.Stat(bakPath()); err != nil {
		return false, "", fmt.Errorf("回滚备份不可用，保留待处理标记: %w", err)
	}
	rollback := BinPath() + ".rollback"
	defer os.Remove(rollback)
	if err := copyFile(bakPath(), rollback); err != nil {
		return false, "", err
	}
	if err := os.Rename(rollback, BinPath()); err != nil {
		return false, "", err
	}
	if err := syncUpdateDirectory(BinPath()); err != nil {
		return false, "", err
	}
	if fromVer != "" {
		if err := writeState(versionPath(), []byte(fromVer), 0644); err != nil {
			return false, "", err
		}
	} else {
		if err := os.Remove(versionPath()); err != nil && !os.IsNotExist(err) {
			return false, "", err
		}
	}
	if err := clearPending(); err != nil {
		return false, "", err
	}
	return true, fromVer, nil
}

func download(url, dst string) (string, error) {
	return downloadContext(context.Background(), url, dst)
}

func downloadContext(ctx context.Context, address, dst string) (string, error) {
	cli := &http.Client{Timeout: 120 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return fmt.Errorf("内核下载不允许重定向") }}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", fmt.Errorf("内核下载地址无效")
	}
	resp, err := cli.Do(request)
	if err != nil {
		var urlError *url.Error
		if errors.As(err, &urlError) {
			err = urlError.Err
		}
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
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, (128<<20)+1))
	if err != nil {
		return "", fmt.Errorf("下载中断: %w", err)
	}
	if n < 1 || n > 128<<20 {
		return "", fmt.Errorf("内核包为空或超过128MiB")
	}
	if err := f.Sync(); err != nil {
		return "", fmt.Errorf("暂存内核落盘失败: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func short(s string) string {
	if len(s) > 12 {
		return s[:12] + "…"
	}
	return s
}
