// Package perm 是授权的【决策层】(PDP)。
//
// 它只做一件事:回答"这个身份能不能做这件事"。不碰数据库、不碰 HTTP、不碰 WS ——
// 三条入口(HTTP / WebSocket / MCP)各自有自己的执行点(PEP),但都来问这里的同一组函数,
// 所以规则只有一份。这是 AWS/Oracle 那套 PEP-PDP 分离的直接落地。
//
// 【为什么权限点是代码常量而不是数据库表】:加一个权限点,必然要同时写拦截它的地方。
// 存进库只会多出"库里有、代码不认"和"代码认、库里没有"两种悬空状态,
// 而它们都表现为"这个功能莫名其妙用不了",极难查。
package perm

import (
	"autogov1/v2/core/identity"
	"autogov1/v2/core/operation"
)

// OperationPrincipal 从已认证身份提取工具执行权限，流程参数不能覆盖它。
func (i Identity) OperationPrincipal() operation.Principal {
	p := operation.Principal{TenantID: i.TenantID, ActorID: i.UserID, CredentialID: i.CredentialID, Anonymous: i.Anonymous}
	for _, point := range i.Perms() {
		p.Permissions = append(p.Permissions, string(point))
	}
	return p
}

// Point 是一个权限点。命名是 资源:动作。
//
// 粒度按【后果】划分,不按接口划分:能点屏幕和能滑屏幕没有区别(都是 control),
// 但能点屏幕和能卸载 App 有本质区别(后者不可逆)。
type Point string

const (
	// 设备
	DeviceView    Point = "device:view"    // 看设备、截图、找图、读控件树
	DeviceControl Point = "device:control" // 点击/滑动/输入/启动应用 —— 操作屏幕
	DeviceEdit    Point = "device:edit"    // 装卸载应用、改设置、写文件、推内核
	DeviceRemove  Point = "device:remove"  // 从账号里移除设备(释放卡名额)
	DeviceGroup   Point = "device:group"   // 改分组(等于改别人的数据范围,所以单列)
	DeviceAdmin   Point = "device:admin"   // 重启设备/重启内核 —— 会打断正在跑的一切

	// 卡密
	TokenView   Point = "token:view"
	TokenIssue  Point = "token:issue"
	TokenRevoke Point = "token:revoke"

	// 脚本
	FlowView Point = "flow:view"
	FlowEdit Point = "flow:edit"
	FlowRun  Point = "flow:run"

	// 素材
	MaterialView Point = "material:view"
	MaterialEdit Point = "material:edit"

	// 成果使用独立权限，并在仓库内继续检查租户和所属身份。
	ResultView Point = "result:view"
	ResultEdit Point = "result:edit"

	// 外部工具与内部函数采用独立权限，不继承设备操控权限。
	ToolView      Point = "tool:view"
	ToolInvoke    Point = "tool:invoke"
	ToolReconcile Point = "tool:reconcile"

	// 账号与系统
	MemberManage Point = "member:manage"
	SettingsEdit Point = "settings:edit"
	AuditView    Point = "audit:view"

	// 平台级(跨租户)。它不属于任何角色,只看 IsPlatformAdmin 标记。
	PlatformAdmin Point = "platform:*"
)

// All 列出全部权限点。给"角色编辑"界面和自检测试用 ——
// 测试会遍历它,确认每个权限点都至少被一个角色用到,以及没有拼错的字符串。
var All = []Point{
	DeviceView, DeviceControl, DeviceEdit, DeviceRemove, DeviceGroup, DeviceAdmin,
	TokenView, TokenIssue, TokenRevoke,
	FlowView, FlowEdit, FlowRun,
	MaterialView, MaterialEdit,
	ResultView, ResultEdit,
	ToolView, ToolInvoke, ToolReconcile,
	MemberManage, SettingsEdit, AuditView,
}

// Role 是角色代号。
type Role string

const (
	RoleOwner    Role = "tenant_owner"    // 账号主人:本租户内全部
	RoleOperator Role = "tenant_operator" // 员工:能干活,不能删设备/发卡/改设置
	RoleViewer   Role = "tenant_viewer"   // 只读:连点屏幕都不行
)

// Matrix 是角色 → 权限点。
//
// 【这张表就是权限规则本身】,改它等于改产品行为,所以每一行都值得看一眼:
//
//   - operator 有 device:edit(能装 App),因为业务脚本经常要装应用;
//     但没有 device:remove —— 移除设备会释放卡名额、影响计费,那是老板的事。
//   - operator 没有 device:admin:重启设备会打断别人正在跑的任务。
//   - viewer 连 device:control 都没有 —— 他能看画面,但点不动。
//     这是"只读"三个字的真正含义,不是"少几个按钮"。
//   - flow:run 给了 operator,但脚本执行最终会落到 device:control,
//     所以 viewer 即使拿到 flow:run 也跑不动 —— 两层权限自然叠加,不用额外写规则。
var Matrix = map[Role][]Point{
	RoleOwner: {
		DeviceView, DeviceControl, DeviceEdit, DeviceRemove, DeviceGroup, DeviceAdmin,
		TokenView, TokenIssue, TokenRevoke,
		FlowView, FlowEdit, FlowRun,
		MaterialView, MaterialEdit,
		ResultView, ResultEdit,
		MemberManage, SettingsEdit, AuditView,
		ToolView, ToolInvoke, ToolReconcile,
	},
	RoleOperator: {
		DeviceView, DeviceControl, DeviceEdit,
		FlowView, FlowRun,
		MaterialView, MaterialEdit,
		ResultView, ResultEdit,
		ToolView, ToolInvoke,
	},
	RoleViewer: {
		DeviceView,
		FlowView,
		MaterialView,
		ResultView,
		ToolView,
	},
}

// RoleName 给界面显示用。
var RoleName = map[Role]string{
	RoleOwner:    "管理员",
	RoleOperator: "操作员",
	RoleViewer:   "只读",
}

// Scope 是数据范围:这个人能碰哪些设备。
//
// 功能权限回答"能不能做",数据范围回答"能对谁做"。
// 云控里后者更要紧:一个工作室 50 台手机分给 5 个人,谁都能操作全部就失去了分工的意义,
// 出了事也查不清是谁动的。
type Scope string

const (
	ScopeAll   Scope = "ALL"   // 本租户全部设备
	ScopeGroup Scope = "GROUP" // 只有被分配的设备组
)

// Identity 是一次请求的身份。三条入口各自解析出它,之后只传这一个东西。
//
// 【故意做成值语义】:它在 WS 那条路上会被钉在长连接上复用,
// 用指针的话某处不小心改了字段,会影响到这条连接后续的每一次鉴权。
type Identity struct {
	CredentialID string
	UserID       string
	Username     string
	TenantID     string
	Role         Role
	// PlatformAdmin 跨租户能力。它【不是角色】—— 角色是租户内的概念,
	// 而这个标记的作用域在租户之上,混在一起会让"角色"有两种含义。
	PlatformAdmin bool
	Scope         Scope
	Groups        []string // Scope=GROUP 时,他负责的组

	// Anonymous 表示这是本地开发的匿名后门(服务端宽松模式下无凭证也放行)。
	// 单独标出来是为了让"为什么它什么都能干"在日志和界面上说得清楚。
	Anonymous bool
}

// Can 判断有没有某个权限点。
func (i Identity) Can(p Point) bool {
	// 平台管理员和本地匿名后门放行一切。
	// 匿名只在服务端宽松模式(未设 AUTOGO_V2_STRICT)下才可能出现,公网必须关掉。
	if i.PlatformAdmin || i.Anonymous {
		return true
	}
	if p == PlatformAdmin {
		return false // 上面没返回,说明不是平台管理员
	}
	for _, x := range Matrix[i.Role] {
		if x == p {
			return true
		}
	}
	return false
}

// CanTouchDevice 判断能不能碰这台设备。
//
// 参数是设备【已经查出来】的归属和分组 —— 本包不查库,由调用方带进来。
// 这样 perm 保持纯函数,能单独测试,也不会和 store 形成循环依赖。
//
// 两道:先看是不是本租户的(平台管理员跳过),再看在不在数据范围内。
func (i Identity) CanTouchDevice(devTenantID, devGroup string) bool {
	return (identity.Scope{
		TenantID: i.TenantID, AllDevices: i.Scope == ScopeAll, Groups: i.Groups,
		Privileged: i.PlatformAdmin || i.Anonymous,
	}).CanAccessDevice(devTenantID, devGroup)
}

// Perms 展开当前身份的全部权限点,给 /api/me 和前端按钮显隐用。
func (i Identity) Perms() []Point {
	if i.PlatformAdmin || i.Anonymous {
		return append(append([]Point{}, All...), PlatformAdmin)
	}
	return append([]Point{}, Matrix[i.Role]...)
}
