package store

import "errors"

// 通用错误。业务层据此决定返回 404 还是 403,而不是去认 sql.ErrNoRows ——
// 那会让业务代码依赖具体存储实现。
var (
	ErrNotFound  = errors.New("不存在")
	ErrForbidden = errors.New("无权访问")
)

// SystemTenant 是平台共享资源的归属者(流程模板等)。
//
// 单独留一个保留字,是为了避免让某个真实租户(比如"默认租户")身兼二职 ——
// 那样清理该租户时会连平台模板一起删掉,而且"这条到底是谁的"永远说不清。
// 读取规则统一为「自己的 + system 的」,写入只能写自己的。
const SystemTenant = "system"

// Unlimited 是卡密"设备数不限"的表示值。
//
// 用一个具体的大数而不是 0:发卡界面上"名额"是个数字输入框,
// 填 999 的意思一眼就懂,而 0 会被读成"一台都不能装"——
// 这两种理解正好相反,而填错的后果(整张卡废掉)要等装机时才暴露。
//
// 判断一律走 IsUnlimited,不要直接和 999 比:
// 历史数据里可能还有 0(v2 时期的默认值),那也该当作不限。
const Unlimited = 999

// IsUnlimited 判断这个名额值是不是"不限"。
func IsUnlimited(maxDevices int) bool { return maxDevices <= 0 || maxDevices >= Unlimited }

// Tenant 租户:数据的归属方。
type Tenant struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"` // active | disabled
	CreatedAt int64  `json:"createdAt"`
}

// User 账号:人的身份。
//
// 和 Token 的区别是【能不能找回】—— 账号忘了密码还能重置,卡丢了就是丢了。
// 所以身份必须挂在账号上,卡只当授权额度用。
type User struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	TenantID    string `json:"-"` // 不出给前端,和 Device 同理
	Status      string `json:"status"`
	CreatedAt   int64  `json:"createdAt"`
	LastLoginAt int64  `json:"lastLoginAt,omitempty"`
	// 没有密码字段 —— 库里只有 bcrypt 哈希,而且它一次都不该离开 store 包。
}

// Token 通往租户的凭证,同时是【授权额度的载体】(一张卡 = N 台设备)。
//
// 注意没有明文字段 —— 明文只在生成的那一刻打印一次,之后库里只有 hash。
// 忘了就吊销旧的、重发一个,而不是"找回"(找得回来就说明存了明文)。
type Token struct {
	// ID 是这张卡的【指纹】:key_hash 的前 10 位。
	//
	// 不是卡本身 —— 明文只在生成那一刻出现过,库里只有 sha256,谁也变不回去。
	// 但界面上必须有个东西能指认"这一行是哪张卡",否则一堆备注为空的卡
	// 摆在一起,根本分不清谁是谁,更没法说"把那张吊销掉"。
	//
	// 指纹是安全的:sha256 前 10 位反推不出原文,拿到它也用不了。
	ID         string `json:"id"`
	TenantID   string `json:"tenant"`
	Label      string `json:"label"`
	Status     string `json:"status"` // active | revoked
	ExpiresAt  int64  `json:"expiresAt,omitempty"`
	CreatedAt  int64  `json:"createdAt"`
	LastUsedAt int64  `json:"lastUsedAt,omitempty"`
	// MaxDevices 这张卡最多能激活几台设备。【999 = 不限】(见 Unlimited)。
	MaxDevices int `json:"maxDevices"`
	UsedSlots  int `json:"usedSlots"` // 实时数出来的,不存库
	// HasSecret 这张卡的明文还看得到吗。
	//
	// 【列表里只给这个标记,不给明文】—— 明文放进列表等于让它出现在
	// 每一次响应、每一条日志、每一张截图里。要看单独调 reveal(那一下记审计)。
	// 加密存储上线【之前】发的卡都是 false:它们从没存过明文,只能重新生成。
	HasSecret bool `json:"hasSecret"`
}

// Device 设备档案(持久部分)。
//
// 【不含在线状态/电量/前台App/分辨率】—— 那些每 5 秒变一次,属于易失数据,
// 留在 hub 的内存快照里。混进来的话,数据库会被心跳写满,而这些值丢了也无所谓。
type Device struct {
	ID        string `json:"id"`
	TenantID  string `json:"-"` // 不出给前端:租户是服务端的事,前端只看得到自己的
	Name      string `json:"name,omitempty"`
	Group     string `json:"group,omitempty"`
	Note      string `json:"note,omitempty"`
	Model     string `json:"model,omitempty"`
	CreatedAt int64  `json:"createdAt,omitempty"`
	UpdatedAt int64  `json:"updatedAt,omitempty"`
}
