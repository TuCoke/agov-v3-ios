// AutoGo 云控服务端。分层:proto(类型)· hub(状态中枢)· automation(识别/多步)· router(命令路由)。
// main 只做装配:建 hub → 建 router → HTTP + 两个 WS 端点(/agent 设备、/client 控制台)。
package app

import (
	_ "autogov1/v2/adapters/models"
	_ "autogov1/v2/business/workflows"
	"autogov1/v2/server/internal/campaign"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"autogov1/v2/adapters/agentws"
	"autogov1/v2/adapters/artifactstore"
	"autogov1/v2/adapters/discovery"
	"autogov1/v2/adapters/mcp"
	"autogov1/v2/adapters/media"
	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/ai"
	"autogov1/v2/core/artifact"
	"autogov1/v2/core/artifact/materials"
	"autogov1/v2/core/devices"
	"autogov1/v2/core/execution"
	"autogov1/v2/core/execution/dispatch"
	"autogov1/v2/core/identity/access"
	"autogov1/v2/core/operation"
	"autogov1/v2/core/workflow"
	"autogov1/v2/core/workflow/engine"
	"autogov1/v2/protocol"
	"autogov1/v2/protocol/compat"
	"autogov1/v2/server/internal/consolews"
	"autogov1/v2/server/internal/release"
)

var (
	h   = hub.New()
	rtr = router.New(h)

	// 派发队列:同一台设备上的活一条接一条,不同设备并行。
	// 建在这里(而不是 handler 里)是因为它要跨请求存活 —— 队列的意义就在于
	// 记住"还有谁在排队",每次请求新建一个等于没有队列。
	dispatchQ = dispatch.NewQueue(h)

	// db 持久层:租户、token、设备档案。在 main 里 Open,这里只留句柄给各 handler 用。
	db *store.DB

	// allowAnonymous 允许不带 token 访问,此时落到【首个租户】。
	//
	// 默认关闭。开发时必须显式设置 AUTOGO_V2_ALLOW_ANONYMOUS=1，且仅放行回环地址。
	// AUTOGO_V2_STRICT=1 始终覆盖匿名开发配置。
	//
	// 注意它和旧的 AUTOGO_V2_TOKEN 不是一回事:那个是"全局一把钥匙",
	// 现在的模型是"token → tokens 表 → 租户",一个 token 对应一个租户。
	allowAnonymous = os.Getenv("AUTOGO_V2_ALLOW_ANONYMOUS") == "1" && os.Getenv("AUTOGO_V2_STRICT") == ""

	upgrader = websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		// 跨域交给 token 鉴权兜底:别的网页能发起 WS 但拿不到 token,连不上。
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	// serverWSPort 本机 WS 监听端口(从 -addr 解析);注册后据此拼本机 LAN 端点下发给 agent。
	serverWSPort int
)

// lanAgentEndpoints 枚举本机私网 IPv4,拼成 agent 可连的 ws://ip:port/agent 列表。
// 注册后下发给 agent(B 方案):agent 借 adb reverse 先连上 → 拿到这些 LAN 地址 → 拔 USB
// 后自动改用它们连,无需在 APK 里写死服务端 IP;PC 的 IP 变了,下次注册自动上报新的。
func lanAgentEndpoints() []string {
	if serverWSPort == 0 {
		return nil
	}
	var out []string

	// 公网/穿透入口。这一条【必须显式配置】,推断不出来 ——
	// 网卡上只能看到 VPS 的内网地址(10.x)和 docker 网桥(172.17.0.1 之类),
	// 把它们下发给公网上的手机全是死地址,而且会被 agent 持久化进端点文件,
	// 之后每次重连都去挨个乱试。真机上就是这么"切不到公网"的。
	// 例:AUTOGO_V2_PUBLIC_URL=wss://frpc.api-y.cn/agent
	if pub := strings.TrimSpace(os.Getenv("AUTOGO_V2_PUBLIC_URL")); pub != "" {
		out = append(out, pub) // 排最前:公网可达性最高
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		return out
	}
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		if virtualIface(ifc.Name) {
			continue // docker/网桥/虚拟网卡:只有宿主机自己到得了,下发出去纯属噪声
		}
		addrs, e := ifc.Addrs()
		if e != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			ip4 := ip.To4()
			if ip4 == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() || !ip.IsPrivate() {
				continue
			}
			out = append(out, fmt.Sprintf("ws://%s:%d/agent", ip4.String(), serverWSPort))
		}
	}
	return out
}

// endpointsFor 按【这台设备是从哪儿连进来的】筛掉发过去也没用的端点。
//
// 【为什么必须按对端筛】我们的内网地址(比如 VPS 的 10.0.16.8)对公网上的手机
// 是死地址,而 agent 会把收到的端点【持久化】下来,以后每次重连都挨个试一遍。
// 真机实测的后果很严重:那条死地址的 TCP 连接要 32 秒才超时,
// 而它排在可用端点前面 —— 手机在"连不上 → 等 32 秒 → 换一个"的循环里,
// 一分半钟里有一分钟是离线的,看起来就是"公网时好时坏"。
//
// 判据:对端地址是私网/回环(同局域网、或 adb 转发)才发内网地址;
// 公网 IP 进来的只给显式配置的公网入口(AUTOGO_V2_PUBLIC_URL)。
func endpointsFor(remoteAddr string, eps []string) []string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	// 解析不出来 / 私网 / 回环 → 当成"可能同网",原样给(经反代时对端是回环,
	// 那种情况下 X-Forwarded-For 已经在 handleAgent 里重判过连接类型)。
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return eps
	}
	var out []string
	for _, ep := range eps {
		h := ep
		if u, e := url.Parse(ep); e == nil && u.Host != "" {
			h = u.Hostname()
		}
		epIP := net.ParseIP(h)
		// 域名(公网入口)保留;私网 IP 丢掉 —— 公网上的手机永远到不了。
		if epIP == nil || !(epIP.IsPrivate() || epIP.IsLoopback() || epIP.IsLinkLocalUnicast()) {
			out = append(out, ep)
		}
	}
	return out
}

// virtualIface 判断是不是容器/虚拟网卡 —— 这类地址只有宿主机自己可达。
func virtualIface(name string) bool {
	n := strings.ToLower(name)
	for _, p := range []string{"docker", "br-", "veth", "virbr", "vmnet", "tun", "tap", "cni", "flannel", "kube"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

// ---- token 鉴权 + 租户身份 ----
//
// 这是【唯一】做身份识别的地方。11 个路由和 /mcp 都套着下面两个中间件,
// 所以加接口不用改鉴权、也不会漏 —— 靠人记得在每个 handler 里加校验的方案,
// 迟早会漏一个,而漏在鉴权上就是安全事故。
//
// 中间件负责两件事:①token 对不对(不对就 401) ②这个请求属于哪个租户(塞进 context)。
// 它【做不到】第三件事:过滤响应里的数据 —— 那要在业务层按 tenantID 查,
// 中间件看不懂响应体里哪条记录属于谁。

type ctxKey int

const ctxTenant ctxKey = 0

// tokenOf 从请求里取 token:?token= 或 Authorization: Bearer。
// 两种都收是为了兼容:WS 只能带 query,而 fetch 用 header 更干净(不进日志、不留在 URL 里)。
func tokenOf(r *http.Request) string {
	if t := r.URL.Query().Get("token"); t != "" {
		return t
	}
	if a := r.Header.Get("Authorization"); strings.HasPrefix(a, "Bearer ") {
		return strings.TrimPrefix(a, "Bearer ")
	}
	return ""
}

// tenantOf 从 context 取当前租户 id。中间件保证它一定有值。
func tenantOf(ctx context.Context) string {
	return identityOf(ctx).TenantID
}

// identityOf 从 context 取完整身份。
//
// 【三条入口共用同一个身份结构】—— HTTP 走这里,WS 在握手时解析一次钉在连接上,
// MCP 的 ctx 派生自 HTTP 请求所以也走这里。它们最终都问 perm 包的同一组函数,
// 所以规则只有一份(PEP 分散、PDP 集中)。
//
// 取不到时返回零值,而零值的 Can() 一律为 false —— 默认拒绝,不是默认放行。
func identityOf(ctx context.Context) perm.Identity {
	id, _ := ctx.Value(ctxTenant).(perm.Identity)
	return id
}

// sessionCookie 浏览器登录态的 cookie 名。
const sessionCookie = "autogov_session"

// sessionOf 取请求里的会话 id(浏览器那条路)。
func sessionOf(r *http.Request) string {
	if c, err := r.Cookie(sessionCookie); err == nil {
		return c.Value
	}
	return ""
}

// credOf 取一个【服务端内部能拿去再发一次请求】的凭证。
//
// 和 tokenOf 的区别:tokenOf 只看 ?token=/Bearer,而浏览器登录的人那两处都是空的
// —— 他的身份在 cookie 里,cookie 只对浏览器自己有效,服务端内部回连带不上。
//
// 【为什么必须有这个函数】。brain 跑 AI 任务时要以"发起任务的那个人"的身份回连 /mcp
// (见 handleClient 的钉凭证、brain.NewMCPBridge)。原来钉的是 tokenOf(r):
//   - 桌面客户端正常 —— 它把会话 id 放在 Authorization 头里(跨站 cookie 存不住)
//   - 浏览器 401 —— 握手靠 cookie 过了,但钉上去的是空串,于是 brain 那一跳成了匿名请求,
//     严格模式下必被拒。表现极具误导性:界面一切正常、设备能点,只有 AI 任务报 401。
//
// 会话 id 当凭证是安全的,不是权宜之计:authTenant 本来就认它当 bearer
// (同一张 sessions 表、同样能被踢下线),所以这里不引入任何新的绕过 ——
// 只是把浏览器那条路缺的那截补上。
func credOf(r *http.Request) string {
	if t := tokenOf(r); t != "" {
		return t
	}
	return sessionOf(r)
}

// authTenant 把请求解析成租户 id。【两条路,一个出口】:
//
//	人   → cookie 里的会话 → 账号 → 租户
//	机器 → Authorization/?token= 的卡 → 租户
//
// 下游(store/hub/mcp)只拿得到一个 tenantID,完全不知道调用方是浏览器还是手机 ——
// 这是整套多租户能只在一处收口的原因,加账号层时下游一行都没改。
//
// 顺序上先认会话:同一个浏览器里可能既登录了、设置里又留着旧卡,
// 此时"当前登录的人"才是他的真实意图。
func authTenant(r *http.Request) (perm.Identity, bool) {
	if db == nil { // 库还没就绪(不该发生),一律拒绝,别让请求裸奔
		return perm.Identity{}, false
	}
	if sid := sessionOf(r); sid != "" {
		if id, err := db.IdentityBySession(r.Context(), sid); err == nil {
			return id, true
		}
		// 会话过期了不要在这里直接拒:下面还有卡这条路(设备/脚本会带卡来),
		// 拒了会把它们一起误伤。
	}
	// 【会话 id 也能当 bearer 用】—— 这是给桌面客户端的。
	//
	// 客户端的页面跑在 tauri://localhost,访问服务端属于跨站;而跨站 cookie
	// 必须 SameSite=None + Secure,明文 http 的局域网部署根本存不住它。
	// 于是客户端登录后把会话 id 当 token 带在 Authorization 头里,
	// WebSocket 那边走 ?token=(WS 也带不了跨站 cookie)。
	//
	// 安全性和 cookie 那条路【完全一样】:同一个随机串、同一张 sessions 表、
	// 同样能被"踢下线"删掉。区别只是放在哪个头里。
	if tok := tokenOf(r); tok != "" {
		if id, err := db.IdentityBySession(r.Context(), tok); err == nil {
			return id, true
		}
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	remoteIP := net.ParseIP(host)
	localAnonymous := allowAnonymous && remoteIP != nil && remoteIP.IsLoopback()
	id, err := db.IdentityByToken(r.Context(), tokenOf(r), localAnonymous)
	if err != nil {
		return perm.Identity{}, false
	}
	return id, true
}

// withAuth 认证:解析身份并注入 context。【只管你是谁,不管你能做什么】——
// 后者是 withPerm 的事,两层分开是为了让"哪条路要什么权限"能集中 review。
func withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := authTenant(r)
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		touchPresence(id) // 在线/日活：节流后写库，见 presence.go
		next(w, r.WithContext(context.WithValue(r.Context(), ctxTenant, id)))
	}
}

// ---- 在线状态（user_presence / user_activity）----
//
// 【为什么在这里做节流】控制台一个页面会打十来个接口，用户点一下就是几十次
// 认证。每次都写库的话，这张"在线表"会成为整个系统写入量最大的一张表。
// 按 userID 记一个进程内时间戳，同一用户 OnlineWindow/3 内只写一次。
//
// 多实例部署时各进程各节流一次 —— 在线表只是"最近活动时间"，
// 被不同实例各写一次是幂等的（值都是 now），不影响判定。
var (
	presenceMu   sync.Mutex
	presenceLast = map[string]time.Time{}
)

// presenceMinGap 同一用户两次写库的最小间隔。
const presenceMinGap = store.OnlineWindow / 3

func touchPresence(id perm.Identity) {
	if id.UserID == "" {
		return // 卡身份/匿名：没有"用户"可记
	}
	now := time.Now()
	presenceMu.Lock()
	if last, ok := presenceLast[id.UserID]; ok && now.Sub(last) < presenceMinGap {
		presenceMu.Unlock()
		return
	}
	presenceLast[id.UserID] = now
	presenceMu.Unlock()

	// 异步写：在线状态不该拖慢任何一次 API 响应，也不该因为写失败而让请求报错。
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := db.TouchPresence(ctx, id.UserID, id.TenantID, now); err != nil {
			log.Printf("[presence] 写入失败 user=%s: %v", id.Username, err)
		}
	}()
}

// flowStoreAdapter 在创建时绑定租户，不通过请求间切换全局变量隔离数据。
// 空租户视图仅供启动时维护内置模板，云端业务入口必须使用租户视图。
type flowStoreAdapter struct {
	db     *store.DB
	tenant string
}

func (a flowStoreAdapter) SaveFlow(name, platform, intent, body, status, source string) error {
	return a.db.SaveFlow(context.Background(), a.tenant, name, platform, intent, body, status, source, "", "")
}

func (a flowStoreAdapter) SaveFlowExpected(ctx context.Context, name, platform, intent, body, status, source, expected string) error {
	return a.db.SaveFlowExpected(ctx, a.tenant, name, platform, intent, body, status, source, "", "", expected)
}
func (a flowStoreAdapter) GetFlow(name string) (string, error) {
	b, err := a.db.GetFlow(context.Background(), a.tenant, name)
	if err == store.ErrFlowNotFound {
		return "", flows.ErrFlowNotFound
	}
	return b, err
}
func (a flowStoreAdapter) ListFlowBodies() ([]string, error) {
	return a.db.ListFlowBodies(context.Background(), a.tenant)
}
func (a flowStoreAdapter) DeleteFlow(name string) error {
	return a.db.DeleteFlow(context.Background(), a.tenant, name)
}
func (a flowStoreAdapter) FindFlowByIntent(platform, intent string) (string, error) {
	b, err := a.db.FindFlowByIntent(context.Background(), a.tenant, platform, intent)
	if err == store.ErrFlowNotFound {
		return "", flows.ErrFlowNotFound
	}
	return b, err
}

// withAuthH 同上,用于 /mcp 这类 http.Handler。
func withAuthH(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := authTenant(r)
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxTenant, id)))
	})
}

// route 是 HTTP 这条路的【执行点(PEP)】。
//
// 所有接口都从这里注册,权限点是必填参数 —— 想加一个不带权限的接口,
// 得先绕过这个函数,而那在 review 时一眼可见。
//
// 之所以做成"注册时必须给",而不是"handler 里自己判断":
// 后者依赖每个作者记得写,而我们已经吃过一次亏 —— MCP 那 77 个工具里
// tap_by_vision 就是漏了守卫,任何人猜中设备 id 就能点别人的手机。
func route(path string, p perm.Point, h http.HandlerFunc) {
	http.HandleFunc(path, withAuth(func(w http.ResponseWriter, r *http.Request) {
		if !identityOf(r.Context()).Can(p) {
			http.Error(w, "当前角色无权执行此操作", http.StatusForbidden)
			return
		}
		h(w, r)
	}))
}

// routeRW 给"同一路径读写权限不同"的接口用:GET 要读权限,写方法要写权限。
//
// 设备接口是典型:看列表只要 device:view,改备注要 device:edit,移除要 device:remove。
// 拆成三个路径反而会让前端记三个地址,不如在这里按方法分。
func routeRW(path string, read, write, del perm.Point, h http.HandlerFunc) {
	http.HandleFunc(path, withAuth(func(w http.ResponseWriter, r *http.Request) {
		need := read
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			need = write
		case http.MethodDelete:
			need = del
		}
		if !identityOf(r.Context()).Can(need) {
			http.Error(w, "当前角色无权执行此操作", http.StatusForbidden)
			return
		}
		h(w, r)
	}))
}

// staticCache 给静态资源加缓存头(见调用处注释:防发版后白屏)。
func staticCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
			w.Header().Set("Pragma", "no-cache") // 老浏览器只认这个
			w.Header().Set("Expires", "0")
		}
		next.ServeHTTP(w, r)
	})
}

// ---- 任务状态推送 ----
//
// 任务每推进一步都会触发 OnChange,几十台设备同时跑时频率很高。
// 直接广播会把控制端刷爆,所以做了合并:100ms 内的多次变化只发最后一次。

var taskPushPending int32

func pushTasksTo(c *hub.Client) {
	data, err := json.Marshal(rtr.TaskManager().JobsFor(c.Identity(), hub.DeviceScopeResolver))
	if err != nil {
		return
	}
	h.SendTo(c, proto.ServerMsg{Type: "tasks", Jobs: data})
}

func broadcastTasks() {
	if !atomic.CompareAndSwapInt32(&taskPushPending, 0, 1) {
		return // 已有一次待发,合并掉
	}
	time.AfterFunc(100*time.Millisecond, func() {
		atomic.StoreInt32(&taskPushPending, 0)
		h.BroadcastFor(func(c *hub.Client) proto.ServerMsg {
			data, _ := json.Marshal(rtr.TaskManager().JobsFor(c.Identity(), hub.DeviceScopeResolver))
			return proto.ServerMsg{Type: "tasks", Jobs: data}
		})
	})
}

func Run() {
	addr := flag.String("addr", ":9091", "监听地址")
	webDir := flag.String("web", "./web", "控制端静态文件目录")
	flag.Parse()

	rtr.TaskManager().OnChange = broadcastTasks

	// 派发成功才记发布记录 —— 失败也记的话,那条素材会被当成"已派发",
	// 界面上标着发过了、再也不会重发,而它其实根本没发出去。
	dispatchQ.OnDone = func(it *dispatch.Item) {
		if it.MaterialID == "" {
			return
		}
		lib, err := materials.ForTenant(it.Tenant())
		if err != nil {
			return
		}
		if err := lib.AddPublication(materials.Publication{
			MaterialID: it.MaterialID, DeviceID: it.DeviceID, Status: "done", Note: it.Flow, RunID: it.ID,
		}); err != nil {
			log.Printf("发布记录保存失败: %v", err)
		}
	}
	dispatchQ.OnChange = broadcastDispatch

	// 载入模型配置(llm.env)供 MCP 执行(brain)用;并把环回 MCP 地址告诉 brain。
	loadLLMEnv()
	if os.Getenv("MCP_URL") == "" {
		// tools=agent:brain 只要 core+app+vision 这 24 个工具,而不是全量 76 个。
		// 实测全量工具定义 36KB / 约 16,500 token,且**每一轮决策都要重发一遍**;
		// 精简到 24 个后降到约 5,300(-68%)。工具越多模型选得越差是有共识的
		// (接 MCP 平均掉 9.5% 效果,主因就是上下文被工具定义占满、注意力被稀释)。
		// 外部宿主不带 ?tools= 时仍是全量,行为不变。
		u := "http://127.0.0.1" + *addr + "/mcp?tools=agent"
		// brain 自己调 MCP 时不带 token:它走的是环回地址,而且请求里没有"人"的身份 ——
		// 真正的租户身份来自【发起任务的那个客户端】,由 brain 在调用时逐次传下去
		// (见 mcp 工具层的归属校验)。在这里塞一个固定 token 等于给它开了后门。
		_ = os.Setenv("MCP_URL", u)
	}

	// UDP 自动发现:agent 广播即可找到本服务端(免配 IP),回复 WS 端口。
	if _, portStr, e := net.SplitHostPort(*addr); e == nil {
		if wsPort, e2 := strconv.Atoi(portStr); e2 == nil {
			serverWSPort = wsPort // 供注册后给 agent 下发本机 LAN 端点用(B 方案:免写死 IP)
			go discovery.Serve(9092, wsPort)
		}
	}

	// WebRTC SFU 网关(方案 A2:agent 发布 → server 转发 → 观看端)。
	// 公网 IP(AUTOGO_V2_WEBRTC_IP)+ 单 UDP 端口(AUTOGO_V2_WEBRTC_UDP)从 env 读:
	// VPS 部署时填公网 IP + 放行这个 UDP 端口,免 STUN/TURN;不填则只出本地/局域网 host 候选。
	{
		wcfg := webrtc.Config{PublicIP: strings.TrimSpace(os.Getenv("AUTOGO_V2_WEBRTC_IP"))}
		if p := strings.TrimSpace(os.Getenv("AUTOGO_V2_WEBRTC_UDP")); p != "" {
			if n, e := strconv.Atoi(p); e == nil {
				wcfg.UDPPort = n
			}
		}
		// SFU 自己也用 TURN(和浏览器 /api/rtcconfig、agent video_start 同一套来源 ICEServersFromEnv)。
		// 【必须给服务端也配】frp/NAT 后端只会广播内网 host 候选,远端 agent 够不到 → 发布腿超时失败;
		// 给 SFU 配 TURN 后它在 coturn 上也拿一个 relay 候选,两条腿都经中继就能接上。
		wcfg.ICEServers = hub.ICEServersFromEnv()
		if gw, err := webrtc.NewGateway(wcfg, h); err != nil {
			log.Printf("  WebRTC 网关未启用: %v(投屏退化为纯 WS)", err)
		} else {
			h.SetRTC(gw)
			if len(wcfg.ICEServers) > 0 {
				urls := make([]string, 0, len(wcfg.ICEServers))
				for _, s := range wcfg.ICEServers {
					urls = append(urls, strings.Join(s.URLs, ","))
				}
				log.Printf("  WebRTC SFU: 公网IP=%q UDP=%d  ✅TURN中继=%d个 [%s](浏览器/agent/SFU 三端可用)",
					wcfg.PublicIP, wcfg.UDPPort, len(wcfg.ICEServers), strings.Join(urls, " | "))
			} else {
				log.Printf("  WebRTC SFU: 公网IP=%q UDP=%d  ⚠️未配 TURN 中继!封 UDP 的客户端会连不上(设 AUTOGO_V2_TURN_URL/USER/PASS)",
					wcfg.PublicIP, wcfg.UDPPort)
			}
		}
	}

	// 运行时数据目录(脚本模板 / 设备档案 / 素材 + 图片 + 发布记录)。
	//
	// 必须能独立于程序目录:线上更新是"覆盖二进制和 web/",数据要是也躺在同一个目录里,
	// 哪天部署脚本多写一句 rm -rf 就全没了 —— 素材图和发布记录是攒出来的,丢了补不回来。
	// 独立之后备份/迁移也只针对这一个目录,还能单独挂盘。
	// 默认 ./data 保持本地开发原样,线上由 install-server.sh 设成 /var/lib/autogo-server。
	dataDir := os.Getenv("AUTOGO_V2_DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}
	flows.SetDir(filepath.Join(dataDir, "flows"))
	materials.SetDir(filepath.Join(dataDir, "materials"))
	artifacts = artifact.Service{Blobs: artifactstore.Files{Root: filepath.Join(dataDir, "artifacts")}}
	kernel.SetDir(filepath.Join(dataDir, "kernels")) // 内核包(agent 自更新用)
	log.Printf("  数据目录: %s(脚本/设备档案/素材;AUTOGO_V2_DATA_DIR 可改)", dataDir)

	// 卡密加密密钥。【必须在开库之前】—— 发卡时要用它。
	// 失败只警告不退出:显示不了卡只是不方便,而整个服务端起不来是真的不能用。
	if err := store.InitSecretKey(dataDir); err != nil {
		log.Printf("  卡密加密: 未启用(%v)—— 新发的卡仍然只能在生成时看一次", err)
	}

	// 持久层:租户 / token / 设备档案。和其它数据同一个目录,备份迁移一起走。
	//
	// 放在这么靠前的位置是因为鉴权中间件依赖它 —— 库没开,任何请求都会被拒
	// (authTenant 里 db==nil 时直接返回 false,不让请求裸奔)。
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("建数据目录失败: %v", err)
	}
	// 数据库是 MySQL,连接串必填。
	//
	// 【DSN 只从环境变量取,不做成命令行参数】—— 参数会完整出现在 ps 输出、
	// systemd 的 status、shell history 里,而它里面带着数据库密码。
	// 环境变量至少不会被随手 ps 一下就看见。
	dsn := os.Getenv("AUTOGO_V2_MYSQL_DSN")
	if dsn == "" {
		// 这里要给能照做的指引,不是一句"缺配置"。启动失败是运维最常撞的一堵墙,
		// 而他手上往往只有这一屏输出。
		log.Println("缺少数据库配置。服务端使用 MySQL,请设置环境变量:")
		log.Println(`  AUTOGO_V2_MYSQL_DSN="用户:密码@tcp(主机:3306)/autogov"`)
		log.Println("")
		log.Println("库还没建的话,先跑一次 dbinit(它只需要连到服务器,不需要库先存在):")
		log.Println(`  dbinit -dsn "用户:密码@tcp(主机:3306)/" -db autogov`)
		log.Fatal("启动中止")
	}
	var dbErr error
	db, dbErr = store.Open(dsn)
	if dbErr != nil {
		log.Fatalf("打开数据库失败: %v", dbErr)
	}
	defer db.Close()
	if err := db.InitRuns(context.Background()); err != nil {
		log.Fatalf("初始化运行记录失败: %v", err)
	}
	// 仅在运维明确保证独占执行时恢复；共享数据库部署不能误伤其他实例。
	if os.Getenv("AUTOGO_V2_RUN_RECOVERY") == "exclusive" {
		if err := db.RecoverScheduleOccurrences(context.Background()); err != nil {
			log.Fatalf("恢复定时触发记录失败: %v", err)
		}
		if err := db.RecoverPendingDeviceCommands(context.Background()); err != nil {
			log.Fatalf("恢复未核对设备命令失败: %v", err)
		}
		if err := db.InterruptRuns(context.Background()); err != nil {
			log.Fatalf("恢复中断运行失败: %v", err)
		}
	}
	dispatchQ.Journal = db
	rtr.Queue = dispatchQ
	rtr.TaskManager().Journal = db
	rtr.BrainManager().Journal = db
	materials.UseRepository(db)
	if entries, err := os.ReadDir(filepath.Join(dataDir, "materials", "tenants")); err == nil && len(entries) > 0 {
		log.Printf("检测到旧文件素材目录；新版只读取共享数据库，请先使用 material-import 查看并迁入，源文件不会自动删除")
	}
	if err := initOperations(); err != nil {
		log.Fatalf("初始化工具服务失败: %v", err)
	}
	// 打出用的是哪个后端 —— 配错环境变量时最容易出现的误会就是
	// "数据怎么全没了",而真相是它连到了另一个库。
	log.Printf("  存储: %s", db.Driver())

	// 流程库进库:注入后 flows 的 Get/Save/List/Delete/FindByIntent 走 DB(见 flows.UseStore)。
	// 原来每台服务端各自磁盘一份,现在共享+持久——AI 学出的 flow 处处可见、重部署不丢。
	flows.UseStore(flowStoreAdapter{db: db})
	flows.UseTenantStores(func(tenant string) flows.Store { return flowStoreAdapter{db: db, tenant: tenant} })

	// 模型配置:库优先,llm.env 兜底。
	//
	// 【为什么要有导入这一步】:升级到多模型之前,所有部署都靠 llm.env。
	// 不导入的话,升上来一重启就变成"还没有配置任何模型",AI 执行全线不可用,
	// 而管理员完全不知道要去哪儿重配 —— 配置文件明明还在原地躺着。
	// 导入成【公共模型】(不属于任何租户)意味着所有人立刻能用,行为和升级前一致。
	// 只在库里一条都没有时导入,否则每次重启都会多出一条重复的。
	if c := brain.ConfigFromEnv(); c.APIKey != "" {
		if done, err := db.ImportEnvModel(context.Background(), "默认模型(llm.env)", c.BaseURL, c.Model, c.APIKey); err != nil {
			log.Printf("  [警告] llm.env 导入模型库失败: %v", err)
		} else if done {
			log.Printf("  ★ 已把 llm.env 导入成公共模型「默认模型(llm.env)」,以后在控制台「模型」页里管理")
		}
	}
	// brain 不认识数据库(命令行版根本没有库),按 id 查配置这件事由这里注入。
	brain.ResolveModel = func(tenantID, modelID string) (brain.ModelRef, error) {
		cred, err := db.ResolveLLMCred(context.Background(), tenantID, modelID)
		if err != nil {
			return brain.ModelRef{}, err
		}
		return brain.ModelRef{ID: cred.ID, Name: cred.Name,
			APIKey: cred.APIKey, BaseURL: cred.BaseURL, Model: cred.Model}, nil
	}
	// 视觉工具和流程自愈均使用当前租户身份，不隐式借用其他租户或环境凭据。
	mcp.ResolveVisionContext = func(ctx context.Context) (base, key, model string, ok bool) {
		tenant := identityOf(ctx).TenantID
		if principal, exists := operation.PrincipalFromContext(ctx); exists {
			actor, err := currentPrincipal(ctx, principal)
			if err != nil {
				return "", "", "", false
			}
			tenant = actor.TenantID
		}
		if tenant == "" {
			return "", "", "", false
		}
		cred, err := db.ResolveLLMCred(ctx, tenant, "")
		if err != nil {
			return "", "", "", false
		}
		return cred.BaseURL, cred.APIKey, cred.Model, true
	}

	// 回放引擎的【AI 兜底层】:确定性控件步卡住时,让视觉模型看屏幕关掉挡路弹窗、
	// 或按语义找到目标点它(见 flows/assist.go、mcp/flowassist.go)。没这行则 flows
	// 退回"控件找不到就报错"的老行为。复用上面同一套视觉模型配置。
	flows.Assist = mcp.NewFlowAssist(h)
	installDeviceHolds()
	installInteractionAudit()
	installRuntimeLogs()
	installLocalAIBridge()
	rtr.AuthorizeClient = func(ctx context.Context, c *hub.Client) bool {
		fresh, ok := freshClientIdentity(ctx, c)
		return ok && c.SameIdentity(fresh)
	}

	h.ValidateClient = rtr.AuthorizeClient
	// 【内核自动升级的即时比对】设备每次上线(含重连)都会走到这里。
	// 挂在这一处就覆盖了"注册"和"重连"两条路径,不会漏。
	h.OnDeviceOnline = noteDeviceKernel
	h.ValidateDevice = func(ctx context.Context, d *hub.Device) bool {
		fresh, err := currentPrincipal(ctx, d.AuthIdentity.OperationPrincipal())
		if err != nil || fresh.TenantID != d.AuthTenant || !fresh.Can(perm.DeviceControl) {
			return false
		}
		profile, err := db.GetDevice(ctx, d.AuthTenant, d.ID)
		return err == nil && fresh.CanTouchDevice(d.AuthTenant, profile.Group)
	}

	// 把代码里的权限矩阵(perm.Matrix)同步进库。每次启动都跑,幂等。
	//
	// 【必须每次都跑】而不是"首次建库时写一遍":矩阵改了就该立刻生效。
	// 只在首次写的话,以后调整权限得手工改库 —— 那种"代码给了权限、实际没有"
	// 的不一致最难查,因为代码看上去完全正确。
	if err := db.SeedRoles(context.Background()); err != nil {
		log.Fatalf("同步角色权限失败: %v", err)
	}

	// 空库时建出首个租户和一个 token。没有这一步会死锁:要 token 才能进控制台,
	// 而 token 要在控制台里生成。明文只打印这一次,库里只有哈希。
	if card, err := db.Bootstrap(context.Background(), "默认租户"); err != nil {
		log.Fatalf("初始化租户失败: %v", err)
	} else if card != "" {
		log.Printf("  ★ 已创建默认租户,初始 token: %s", card)
		log.Printf("    (只显示这一次。控制台【设置→token】填它;手机端 agent 用 -token 传它)")
	}

	// 库里一个账号都没有时,给首个租户配一个 admin。
	//
	// 这是【老库升级】的入口:多租户先上线、账号层后加,所以已经在跑的部署里
	// 有租户有卡有设备,却没有任何账号 —— 不补一个的话,管理员自己也登不进去。
	// 新装的库同理(Bootstrap 刚建完租户)。密码只打印这一次,和 token 同样的规矩。
	if pw, name, err := ensureAdmin(context.Background()); err != nil {
		log.Printf("  [警告] 创建 admin 账号失败: %v(仍可用 token 进控制台)", err)
	} else if pw != "" {
		log.Printf("  ★ 已创建账号 %s,密码: %s", name, pw)
		log.Printf("    (只显示这一次。控制台用它登录;忘了就用 token 命令重置)")
	}

	flows.SeedDefaults() // 首次启动写入内置脚本模板(小红书发文等)

	// 设备档案解析器:快照里用备注名覆盖显示名、补分组/备注(重连不丢)。
	// 数据已经在库里,不再从 devices 包读文件。
	hub.ProfileResolver = func(id string) (string, string, string, bool) {
		p, err := db.DeviceByID(context.Background(), id)
		if err != nil || p == nil {
			return "", "", "", false
		}
		return p.Name, p.Group, p.Note, true
	}
	// 设备归属解析器:hub 广播时据此判断"这条消息该发给哪个租户的客户端"。
	hub.TenantResolver = func(deviceID string) string {
		return db.OwnerOf(context.Background(), deviceID)
	}
	// 设备花名册解析器:控制台的设备列表据此把【掉线】的设备也列出来标灰(见 hub.deviceListFor)——
	// 掉线设备从 h.devices 移除后不再从界面消失,而是变灰留着,重连再变回在线。
	hub.RosterResolver = func(tenantID string) []proto.DeviceInfo {
		devs, err := db.ListDevices(context.Background(), tenantID)
		if err != nil {
			return nil
		}
		out := make([]proto.DeviceInfo, 0, len(devs))
		for _, d := range devs {
			out = append(out, proto.DeviceInfo{
				ID: d.ID, Name: d.Name, Model: d.Model,
				Group: d.Group, Note: d.Note, Online: false,
			})
		}
		return out
	}
	// MCP 侧的两个注入点。mcp 包不该知道 context key 长什么样、也不该依赖 store,
	// 所以把"取租户"和"能不能操作这台设备"都用回调解开。
	//
	// TenantGuard 是【MCP 层唯一的授权点】:76 个工具全部经 withDevice,
	// 在那一处校验就全覆盖。不做的话,拿到任意一个合法 token 就能点击、输入、
	// 下发 shell 操作别人的手机 —— 前面所有隔离都白做。
	mcp.TenantFromCtx = tenantOf

	// deviceScope 查设备的归属租户和分组。数据范围判断要用它。
	//
	// 查不到时返回空租户 —— 而空租户在 CanTouchDevice 里一律不通过。
	// 这是刻意的默认拒绝:设备没档案通常意味着它还在半初始化状态,
	// 那种时候更不该让人操作它。
	deviceScope := func(deviceID string) (string, string) {
		p, err := db.DeviceByID(context.Background(), deviceID)
		if err != nil {
			return "", ""
		}
		return p.TenantID, p.Group
	}
	router.DeviceScope = deviceScope
	hub.DeviceScopeResolver = deviceScope

	// MCP 这条路的授权:工具名 → 权限点 → 判角色,再判数据范围。
	//
	// 中间件本身在 mcp 包里(覆盖全部 77 个工具,包括没包 withDevice 的),
	// 这里只提供"怎么判"—— mcp 包不该知道 perm 和 store 长什么样。
	mcp.Authorize = func(ctx context.Context, toolName, deviceID string) (bool, string) {
		id := identityOf(ctx)
		current, err := currentPrincipal(ctx, id.OperationPrincipal())
		if err != nil {
			return false, "身份已失效或权限已变更"
		}
		id = current
		need, ok := perm.Tool[toolName]
		if !ok {
			// 正常到不了这里:注册时就自检过了(见 mcp/tools.go 的 add)。
			// 留着是因为默认拒绝比"信任上游检查过"更可靠。
			return false, "该工具未开放"
		}
		if !id.Can(need) {
			return false, "当前角色无权执行此操作"
		}
		if deviceID != "" {
			tid, grp := deviceScope(deviceID)
			if !id.CanTouchDevice(tid, grp) {
				// 不区分"没这台设备"和"有但不是你的"—— 后者等于告诉对方
				// 这台设备确实存在,而设备 id 本来就好猜。
				return false, "设备不存在或无权访问: " + deviceID
			}
		}
		return true, ""
	}

	http.HandleFunc("/agent", withAuth(handleAgent))
	http.HandleFunc("/client", withAuth(handleClient))
	// 试用【不套 withAuth】:申请的人还没有 token,套上就成了"要有票才能领票"。
	// 限流是它自带的(每天封顶 + 到期自动失效),见 store/trial.go。
	http.HandleFunc("/api/trial", handleTrial)
	// 账号:同样【不套 withAuth】—— 还没有身份的人才需要它们。
	// 注册的门槛是邀请码(AUTOGO_V2_INVITE_CODE),登录的门槛是密码。
	http.HandleFunc("/api/register", handleRegister)
	http.HandleFunc("/api/login", handleLogin)
	http.HandleFunc("/api/logout", handleLogout)
	// /api/me 只报"我是谁",任何登录身份都该看得到自己,所以只认证不鉴权。
	http.HandleFunc("/api/me", withAuth(handleMe))
	http.HandleFunc("/healthz", handleHealth)
	http.HandleFunc("/readyz", handleReady)
	http.HandleFunc("/metrics", withAuth(func(w http.ResponseWriter, r *http.Request) {
		if !identityOf(r.Context()).PlatformAdmin {
			http.Error(w, "无权访问实例指标", 403)
			return
		}
		httpTelemetry.ServeHTTP(w, r)
	}))
	http.HandleFunc("/api/menus", withAuth(handleMenus)) // 按角色返回可见菜单,同上
	// WebRTC 的 STUN/TURN 配置(浏览器建 PeerConnection 前拉一次)。只认证不鉴权:
	// 任何登录身份都要看画面,而这就是看画面的前置。凭证来自 env(见 hub.ICEServersFromEnv)。
	http.HandleFunc("/api/rtcconfig", withAuth(handleRTCConfig))
	// 运营看板数据：只给平台管理员。租户管理员即使拿到 URL 也是 403。
	route("/api/admin/stats", perm.PlatformAdmin, handleAdminStats)

	// 以下全部经 route/routeRW 注册 —— 权限点是必填参数,漏了写不出来。
	routeRW("/api/tokens", perm.TokenView, perm.TokenIssue, perm.TokenRevoke, handleTokens)
	// 单独一条路,权限比"看列表"更高一档(TokenIssue)——
	// 这是把一个凭证读出来,不是普通查询。而且每次都记审计。
	route("/api/tokens/reveal", perm.TokenIssue, handleTokenReveal)
	// 重新生成 = 发一张 + 吊销一张,所以要 TokenIssue(发卡权比看列表高一档)。
	route("/api/tokens/regenerate", perm.TokenIssue, handleTokenRegenerate)
	// 续期：试用到期后再给 7/30 天。和发卡同一道权限（TokenIssue）。
	route("/api/tokens/extend", perm.TokenIssue, handleTokenExtend)
	// 试用转正式：只平台管理员能做（要新开账号，属于跨租户动作）。
	route("/api/trials/promote", perm.PlatformAdmin, handleTrialPromote)
	// 邀请码只有能管人的角色看得到 —— 拿到它就能注册出一个新客户。
	route("/api/invite", perm.MemberManage, handleInvite)
	// 开客户 = 卖额度,【只有平台管理员(卖家自己)能做】。
	//
	// 原来挂在 member:manage 上,而客户注册出来就是自己租户的 owner、天生带这个权限 ——
	// 于是客户能无限开下级,每个下级又能再开下级。实测确认过。
	// 标平台管理员:token -db <DSN> -platform-admin <账号>
	route("/api/customers", perm.PlatformAdmin, handleCustomers)
	// 装机归属查询只读；变更使用 POST，跨租户额外要求平台管理员身份。
	route("/api/devices/claim", perm.DeviceRemove, handleDeviceClaim)
	// 恢复已移除的设备。权限和移除同一档(device:remove)——
	// 它会重新占一个名额,是移除的反向操作,不该比移除更容易做到。
	route("/api/devices/restore", perm.DeviceRemove, handleDeviceRestore)
	// 停/起这台的内核。和 restart_agent 同一档(device:admin)——
	// 停下来的机器要靠守护 sh 轮询才叫得醒,不是随手点的按钮。
	route("/api/devices/pause", perm.DeviceAdmin, handleDevicePause)
	// 【这条是给设备端的,不是给人的】守护 sh 停机期间每分钟来问一句"能起了吗"。
	// 它带的是卡(和 agent 连 /agent 用的同一张),所以给最低要求的读权限,
	// 和内核包下载那条一个道理。
	route("/api/agent/wake/", perm.DeviceView, handleAgentWake)
	routeRW("/api/devices", perm.DeviceView, perm.DeviceEdit, perm.DeviceRemove, handleDevices)
	routeRW("/api/flows", perm.FlowView, perm.FlowEdit, perm.FlowEdit, handleFlows)
	route("/api/audit/events", perm.AuditView, handleInteractionAudit)
	route("/api/logs", perm.AuditView, handleRuntimeLogs)
	routeRW("/api/materials", perm.MaterialView, perm.MaterialEdit, perm.MaterialEdit, handleMaterials)
	route("/api/materials/upload", perm.MaterialEdit, handleMaterialUpload)
	// 模型管理。【读的门槛比写低一档】:能跑 AI 的人都要在对话框里选模型,
	// 而改配置(等于改所有人用的 key)属于设置。列表本来就不含完整 key。
	routeRW("/api/models", perm.FlowRun, perm.SettingsEdit, perm.SettingsEdit, handleModels)
	route("/api/models/test", perm.SettingsEdit, handleModelTest)
	route("/api/models/default", perm.SettingsEdit, handleModelDefault)
	route("/api/dispatch", perm.DeviceControl, handleDispatch) // 派发 = 对设备下发操作
	route("/api/dispatch/status", perm.DeviceView, handleDispatchStatus)
	route("/api/runs", perm.DeviceView, handleRuns)
	route("/api/devices/hold", perm.DeviceAdmin, handleDeviceHold)
	// 强制释放设备的控制权。
	//
	// 【为什么需要它】控制会话没有 TTL：持有者（工具/流程/接管）异常退出时，
	// 会话会一直挂在内存里，之后所有写命令都回"设备正在被其他控制会话使用"，
	// 只能重启服务才能恢复。真机踩过：AI 执行进入"人工接管"后退出，
	// 会话留在那儿，紧接着的定时任务全部失败。
	route("/api/devices/release-control", perm.DeviceAdmin, handleDeviceReleaseControl)
	route("/api/devices/receipt", perm.DeviceAdmin, handleDeviceReceipt)
	route("/api/credentials", perm.SettingsEdit, handleCredentials)
	route("/api/result-categories", perm.ResultView, handleResultCategories)
	route("/api/results", perm.ResultView, handleResults)
	artifacts.Repository = db
	artifacts.Blobs = artifactstore.SharedWithLegacy{Primary: store.ArtifactBlobs{DB: db}, Legacy: artifacts.Blobs}
	route("/api/artifacts", perm.AuditView, handleArtifacts)
	route("/api/runs/verifications", perm.AuditView, handleRunVerifications)
	route("/api/runs/verifications/automatic", perm.AuditView, handleAutomaticVerifications)
	route("/api/runs/verifications/jobs", perm.AuditView, handleVerificationJobs)
	route("/api/runs/cancel", perm.DeviceControl, handleRunCancel)
	route("/api/runs/stream", perm.DeviceView, handleRunStream)
	route("/api/workflow/waits", perm.DeviceView, handleWorkflowWaits)
	http.HandleFunc("/api/callbacks/workflow", handleWorkflowCallback)
	route("/api/schedules", perm.ToolView, handleSchedules)
	route("/api/control-sessions", perm.DeviceView, handleControlSessions)
	route("/api/capabilities", perm.ToolView, handleCapabilities)
	route("/api/script-templates", perm.ToolView, handleScriptTemplates)
	routeRW("/api/operations", perm.ToolView, perm.ToolInvoke, perm.ToolInvoke, handleOperations)
	route("/api/operations/reconcile", perm.ToolReconcile, handleOperationReconcile)
	route("/api/dispatch/stop", perm.DeviceControl, handleDispatchStop)
	http.HandleFunc("/api/kernels/download", handleKernelDownload)
	route("/api/kernels", perm.DeviceView, handleKernels)
	route("/api/kernels/push", perm.DeviceAdmin, handleKernelPush)
	route("/api/kernels/updates", perm.DeviceAdmin, handleKernelUpdates)
	// 全局目标版本 + 每台设备的内核状态(自动升级的配置与看板)。
	route("/api/kernels/policy", perm.DeviceAdmin, handleKernelPolicy)
	route("/api/kernels/devices", perm.DeviceView, handleKernelDevices)
	// 设备侧(APK 壳)查"我该是哪一版":只要读权限,回一个字段。
	route("/api/kernels/target", perm.DeviceView, handleKernelTarget)
	route("/api/shell", perm.DeviceAdmin, handleShell)
	route("/api/members", perm.MemberManage, handleMembers)
	route("/api/audit", perm.AuditView, handleAudit)
	// 内核包下载是【设备】来取的,不是人 —— 它带的是卡,给最低要求的读权限。
	route("/api/kernels/file/", perm.DeviceView, handleKernelFile)
	// 版本更新日志(只读)。页面不加按钮,后续要展示直接调它;作者流程=改代码时在
	// server/CHANGELOG.md 追加一段(见该文件)。给最低读权限即可。
	route("/api/changelog", perm.DeviceView, handleChangelog)
	// 素材图片静态服务。单独挂而不是塞进 webDir:素材是运行时数据,
	// 和前端构建产物混在一起会被下次发版覆盖掉。
	//
	// 【必须鉴权】—— 改之前这里是裸的 FileServer:不用登录、不用 token,
	// 知道文件名就能下载任意租户的图。素材名是可枚举的(时间戳/序号),
	// 等于整个素材库对外公开。
	//
	// 注意 <img> 标签发不了 Authorization 头,所以浏览器侧有两条路:
	// 已登录走 cookie(自动带),用 token 的走 ?token=(前端会给 src 追加)。
	// 两者都由 withAuth 统一识别,这里不用特殊处理。
	//
	// 【当前的局限】:素材文件还没按租户分目录,所以这一层只能做到"必须是本站用户",
	// 做不到"只能看自己租户的图"。真正的隔离要等素材改造(路径带租户 id)。
	http.Handle("/materials/img/", withAuthH(http.HandlerFunc(handleMaterialImage)))
	http.Handle("/mcp", withAuthH(mcp.Handler(h))) // MCP 工具端点(与 /client 并存,供 LLM 宿主驱动)
	// 静态控制台页不鉴权(没 token 也只是空壳)。
	// 缓存策略必须区分对待,否则每次发版用户都会白屏:
	//   assets/*  文件名带内容 hash,内容永不变 → 可以长缓存
	//   index.html 每次发版都变(引用新 hash),而旧 hash 文件已被删除 ——
	//              一旦被缓存,浏览器就拿旧 HTML 去请求不存在的 JS,404 → 整页空白,
	//              而且连报错都看不到。实测踩过,必须 no-cache。
	// 静态根:/ 是官网首页,/console/ 是控制台后台。
	//
	// 【这里不需要任何路由代码】—— 目录摆对就够了,由打包脚本组装成:
	//     <root>/index.html        官网首页
	//     <root>/downloads.json    下载列表
	//     <root>/console/index.html 控制台入口
	//     <root>/assets/…          控制台资源(vite 产物,留在根)
	// http.FileServer 天然把 /console/ 解析成 console/index.html,
	// 而那份 index.html 引用的是绝对路径 /assets/xxx.js —— 正好命中根下的 assets。
	//
	// 【为什么不改 vite 的 base】base 改成 '/console/' 的话 Tauri 客户端当场废掉:
	// 它加载 exe 内 bundle 根目录的 index.html,会去找 /console/assets/…,
	// 而 exe 里没有这层目录。保持 base='/' 就能一份产物同时供服务端和客户端用。
	//
	// 【不能动 /agent】那是设备端 WebSocket(见上面 handleAgent)。已部署的每台手机都连它,
	// 改它等于所有设备同时离线,而且没有远程修复通道 —— 它们就是靠这条连回来的。
	http.Handle("/", staticCache(http.FileServer(http.Dir(*webDir))))

	log.Printf("AutoGo 云控服务端启动: %s", *addr)
	log.Printf("  Agent  连接: ws://<ip>%s/agent", *addr)
	log.Printf("  Client 连接: ws://<ip>%s/client", *addr)
	log.Printf("  MCP    端点: http://<ip>%s/mcp (StreamableHTTP)", *addr)
	// 【这两行是运维唯一的入口提示,地址必须和实际部署一致】。
	// 控制台已从 / 挪到 /console/(根让给官网首页,见上面静态根那段注释)。
	// 打的还是老地址的话,人照着去开 / 会看到官网,以为控制台挂了。
	log.Printf("  官网首页: http://<ip>%s/", *addr)
	log.Printf("  控制台:   http://<ip>%s/console/", *addr)
	if allowAnonymous {
		log.Printf("  鉴权: token 可留空(本地开发,落到首个租户);公网部署请设 AUTOGO_V2_STRICT=1")
	} else {
		log.Printf("  鉴权: 严格模式(AUTOGO_V2_STRICT);所有连接必须带有效 token")
	}
	// 把模型配置有没有加载上打出来 —— 否则要等到点了「AI 执行」才知道没配,
	// 而那时报的错看不出到底是没配、key 不对,还是模型名写错。
	if n, err := db.ListLLMModels(context.Background(), ""); err == nil && len(n) > 0 {
		if c, err := db.ResolveLLMCred(context.Background(), "", ""); err == nil {
			log.Printf("  模型: 共 %d 个公共模型,默认「%s」(%s @ %s)", len(n), c.Name, c.Model, c.BaseURL)
		} else {
			log.Printf("  模型: 共 %d 个公共模型,但取默认失败: %v", len(n), err)
		}
	} else {
		wd, _ := os.Getwd()
		log.Printf("  模型: 没有公共模型 —— 各租户可在控制台「模型」页自行配置;")
		log.Printf("        也可以把 llm.env 放到二进制同目录(当前工作目录 %s),启动时会自动导入成公共模型", wd)
	}
	startScheduleWorker()
	if err := serveApplication(*addr, withCORS(http.DefaultServeMux)); err != nil {
		log.Fatal("服务端启动失败: ", err)
	}
}

// clientOrigins 是【桌面/手机客户端】页面的来源。
//
// Tauri 把打进包里的前端用自定义协议托管,来源固定是这几个之一
// (Windows 上是 http://tauri.localhost,macOS/Linux 上是 tauri://localhost)。
// 网页版不在此列 —— 它由本服务端托管,同源,压根不走 CORS。
var clientOrigins = map[string]bool{
	"http://tauri.localhost":  true,
	"https://tauri.localhost": true,
	"tauri://localhost":       true,
}

// withCORS 只给客户端壳放行跨域。
//
// 【白名单,不是 *】。客户端的页面和服务端不同源,不放行的话它每个接口
// 都会被 webview 拦掉 —— 现象是"连不上服务端",很容易误判成地址填错。
//
// 【不发 Allow-Credentials】:客户端不靠 cookie,它把会话 id 放在
// Authorization 头里(见 authTenant)。不开这一项,就算有人诱导浏览器
// 带着 cookie 来打这些接口,响应也拿不走。
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if clientOrigins[origin] {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Add("Vary", "Origin") // 别让缓存把某个来源的响应发给另一个来源
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Access-Control-Max-Age", "86400") // 预检缓存一天,别每个请求都来一次
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// loadLLMEnv 找并载入 llm.env。
//
// 只用相对路径太脆:进程的工作目录取决于谁拉起它 —— systemd 的 WorkingDirectory、
// 手动 cd 到别处再跑、面板类工具托管,都会让 "llm.env" 指向意料之外的地方,
// 现象是文件明明装好了却一直报"缺 LLM_API_KEY"(线上踩过)。
// 二进制同目录才是稳的:install-server.sh 正是把两者放在一起的。
// LoadEnvFile 不覆盖已存在的环境变量,所以靠前的来源优先(systemd Environment= 最高)。
func loadLLMEnv() {
	tried := []string{"llm.env", "../llm.env"}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		tried = append(tried, filepath.Join(d, "llm.env"), filepath.Join(d, "..", "llm.env"))
	}
	for _, p := range tried {
		_ = brain.LoadEnvFile(p)
	}
}

// forwardedAddr 取反向代理转发过来的真实客户端地址:优先 X-Forwarded-For 的第一个 IP,
// 否则 X-Real-IP;都没有(直连,无代理)返回空 → 调用方回退用 WS 远端地址。
func forwardedAddr(r *http.Request) string {
	xff := r.Header.Get("X-Forwarded-For")
	if xff == "" {
		return strings.TrimSpace(r.Header.Get("X-Real-IP"))
	}
	if i := strings.IndexByte(xff, ','); i >= 0 {
		xff = xff[:i]
	}
	return strings.TrimSpace(xff)
}

// handleAgent 设备端连接:首帧 register,之后持续收心跳/结果/二进制流。
func handleAgent(w http.ResponseWriter, r *http.Request) {
	if !identityOf(r.Context()).Can(perm.DeviceControl) {
		http.Error(w, "无权接入设备执行器", 403)
		return
	}
	raw, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("agent 升级失败: %v", err)
		return
	}
	conn := hub.NewSafeConn(raw)
	defer conn.Close()

	mt, data, err := conn.ReadMessage()
	if err != nil || mt != websocket.TextMessage {
		log.Printf("agent 未发送 register 文本帧, 断开")
		return
	}
	var reg proto.AgentMsg
	if err := json.Unmarshal(data, &reg); err != nil || reg.Type != "register" || reg.DeviceID == "" {
		log.Printf("agent register 无效: %v", err)
		return
	}
	if protocol.ValidateRegistration(reg) != nil || tenantOf(r.Context()) == "" {
		conn.CloseReason(4003, "设备注册身份或协议元数据无效")
		return
	}

	actor := identityOf(r.Context())
	profile, profileErr := db.GetDevice(r.Context(), actor.TenantID, reg.DeviceID)
	if profileErr == nil && !actor.CanTouchDevice(actor.TenantID, profile.Group) {
		conn.CloseReason(4003, "设备不在当前身份范围内")
		return
	}
	if profileErr != nil && !errors.Is(profileErr, store.ErrNotFound) {
		conn.CloseReason(1011, "设备范围暂不可核对")
		return
	}
	if errors.Is(profileErr, store.ErrNotFound) && actor.Scope != perm.ScopeAll && !actor.PlatformAdmin {
		conn.CloseReason(4003, "当前身份不能注册新设备")
		return
	}

	// 认领设备:用这台 agent 带的 token 解出的租户登记档案,并在这张卡的额度上占一个名额。
	//
	// 设备归属看租户(跟着账号走),名额记在卡上 —— 换卡重装不改主人,只是名额挪个位置。
	// 已经属于【别人】的设备抢不走(EnsureDevice 规则 2),额度再多也不行。
	if tid := tenantOf(r.Context()); tid != "" {
		th := ""
		if tok := tokenOf(r); tok != "" {
			th = store.HashToken(tok)
		}
		err := db.EnsureDevice(r.Context(), tid, th, reg.DeviceID, reg.Name, reg.Model)
		switch {
		case err == store.ErrQuotaFull:
			// 【名额满了要当场断开】,不能放它进来。
			//
			// 放进来的话现象极其难查:设备连着、日志正常,但档案不存在,
			// 于是 hub 那边谁也看不到它(visibleTo 查不到归属就一律拦)——
			// 用户看到的是"装成功了却不在线",完全猜不到是名额问题。
			//
			// 这里不给 agent 发说明消息:ServerMsg 是发给控制台的类型,agent 不认它,
			// 发了也只是白发。原因留在服务端日志,并且【在装之前】就告诉用户 ——
			// /api/me 会带上这张卡的名额,安装器在写配置前就把"还剩几个"摆出来。
			used, max, _ := db.TokenQuota(r.Context(), th)
			log.Printf("[拒绝] %s 名额已满(%d/%d),这张卡不能再接入新设备", reg.DeviceID, used, max)
			conn.CloseReason(4002, fmt.Sprintf("名额已满(%d/%d):这张卡不能再接入新设备,去控制台换有空位的卡或释放名额", used, max))
			return
		case err == store.ErrRemoved:
			// 【移除必须挡在这里才算数】。少了这条,移除就只是"消失几秒钟":
			// 手机上的 agent 一重连就被当成新设备重新登记,名额也被抢回去。
			//
			// 拒绝的话说清楚是哪一种拒绝 —— 这台机器的日志会一直刷这条,
			// 而"已被移除"和"名额满了""是别人的机器"的处理方式完全不同。
			log.Printf("[拒绝] %s 已被主人移除,不允许自己连回来(去控制台点「恢复接入」,或重新装机)", reg.DeviceID)
			conn.CloseReason(4001, "已被主人移除:去控制台点「恢复接入」,或重新装机")
			return
		case err == store.ErrForbidden:
			log.Printf("[拒绝] %s 已登记在另一个账号下,不能用这张卡接入", reg.DeviceID)
			conn.CloseReason(4003, "这台设备已登记在另一个账号下:换回原账号的卡,或先在原账号里移除它")
			return
		case err != nil:
			log.Printf("登记设备档案失败 %s: %v", reg.DeviceID, err)
			conn.CloseReason(1011, "设备档案暂不可写入，请稍后重连")
			return
		}
		// 连上来了就说明它没停 —— 把停机位清掉。
		//
		// 【少了这一句会很难查】:用 adb 手动删闸文件、或者重装了一次机的设备,
		// 库里那个 paused=1 会一直留着。它自己跑得好好的,可只要哪天被 LMK 杀一次、
		// 守护重启前扫到闸(或者用户再点一次停止),这条陈旧记录就把它按死 ——
		// 而用户记忆里"我早就唤醒过了"。以连接为准,连接是最硬的事实。
		if err == nil {
			if e := db.SetDevicePaused(r.Context(), tid, reg.DeviceID, false); e != nil {
				log.Printf("清除停机位失败 %s: %v", reg.DeviceID, e)
			}
		}
	}

	dev := hub.NewDevice(reg, conn)
	// 只有 TLS 或可信回环反代连接才允许发放模型凭据；公网明文不可借转发头伪装。
	peerHost, _, _ := net.SplitHostPort(r.RemoteAddr)
	peerIP := net.ParseIP(peerHost)
	dev.InferenceSecure = r.TLS != nil || (peerIP != nil && peerIP.IsLoopback() && (r.Header.Get("X-Forwarded-Proto") == "" || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")))
	dev.AuthTenant = tenantOf(r.Context())
	dev.AuthIdentity = identityOf(r.Context())
	// 经反向代理(nginx/frp)转发时,WS 远端地址是回环(127.0.0.1)→ 会被误判成 adb。
	// nginx 已传 X-Forwarded-For/X-Real-IP(见 deploy-server/nginx-autogov.conf),用它重判真实连接类型。
	if a := forwardedAddr(r); a != "" {
		dev.Addr = a
		dev.Conn = hub.ClassifyConn(a)
	}
	if protocol.WantsRegistrationAck(reg) {
		if err := conn.WriteJSONTimeout(protocol.RegistrationAck{Type: "register_ack", DeviceID: reg.DeviceID, SessionID: reg.SessionID, ServerTimeMS: time.Now().UnixMilli()}, 5*time.Second); err != nil {
			return
		}
	}
	h.AddDevice(dev)
	defer h.RemoveDevice(dev)

	// B 方案:把本机 LAN 端点下发给 agent,拔 USB / 换网也能自己连回来(APK 不写死 IP)。
	//
	// 【按对端地址筛一遍】不筛的话,公网上的手机会拿到我们的内网地址(如 10.0.16.8),
	// 还会把它持久化下来,以后每次重连都要先在那条死地址上等 32 秒 TCP 超时 ——
	// 真机上表现为"公网时好时坏"(实际是大半时间在等超时)。见 endpointsFor。
	//
	// dev.Addr 已经在上面被反代头(X-Forwarded-For)校正过,比 conn 的远端地址准。
	if eps := endpointsFor(dev.Addr, lanAgentEndpoints()); len(eps) > 0 {
		_ = conn.WriteJSON(map[string]any{"type": "cmd", "cmd": "server_endpoints", "text": strings.Join(eps, ",")})
	}

	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		// 收到任何一帧都算"设备还活着":存活判定不依赖那一种业务心跳(它可能被 shell 卡),
		if !h.CurrentDevice(dev) {
			return
		}
		// 视频/缩略图/结果回执都续命。见 hub.Touch / reaper。
		h.Touch(dev.ID)
		switch mt {
		case websocket.BinaryMessage:
			if len(data) < 1 {
				continue
			}
			switch data[0] { // [type][payload]
			case proto.BinVideo:
				h.RelayVideo(dev.ID, data[1:])
			case proto.BinThumbnail:
				h.RelayThumbnail(dev.ID, data[1:])
			case proto.BinScreenshot:
				h.OnScreenshot(dev.ID, data[1:])
			}
		case websocket.TextMessage:
			var m proto.AgentMsg
			if err := json.Unmarshal(data, &m); err != nil {
				continue
			}
			switch m.Type {
			case "heartbeat":
				h.UpdateDeviceStatus(dev.ID, m.Battery, m.FgApp)
			case "result":
				h.ForwardResult(dev.ID, &m)
			case "findtap_result":
				h.ForwardFindtap(dev.ID, &m)
			case "op_result":
				// 先看是不是某个查询往返(Query)在等的回执(按 id 配对);是则交付,不再落日志。
				if !h.DeliverOpResult(dev, m.ID, m.OK, m.Msg, m.Data, m.State) {
					// video_key 是【系统自愈】命令(新观众加入/硬解丢帧后催关键帧,fire-and-forget,
					// 服务端不带 id 下发)。它的回执不是用户动作,不该进日志 ——
					// 尤其 screenrecord 源出不了按需关键帧,会每丢一帧就回一次"不支持",把日志刷爆
					// (多设备时:一台走桥支持→安静,一台走 screenrecord→狂刷)。这里直接吞掉。
					if m.Msg == "当前视频源不支持按需关键帧" || m.Msg == "已请求关键帧" {
						continue
					}
					lvl := "ok"
					if !m.OK {
						lvl = "warn"
					}
					h.LogFromDevice(dev, lvl, m.Msg)
				}
			case "yolo_result":
				h.ForwardYolo(dev.ID, &m)
			case "ocr_result":
				h.ForwardOCR(dev.ID, &m)
			case "ui_result":
				// 固定 JS 经 Operation 查询时等待 opWaiters；控件树的实际回执是 ui_result。
				// 先按本次来源连接与请求 ID 交付，不能让已返回的查询一直等到超时。
				if h.DeliverOpResult(dev, m.ID, m.OK, m.Msg, m.Nodes, "returned") {
					continue
				}
				// 先看是不是 agentv2/brain/MCP 内部请求的控件树(按 id 精确配对);不是才广播给控制台。
				// 动作类 ui_result(ui_click/ui_scroll/ui_long_click)无 id → 一律走广播,不会误消费 dump 等待者。
				if !h.OnUITree(dev.ID, m.ID, m.Nodes) {
					h.ForwardUI(dev.ID, &m)
				}
			case "webrtc_offer":
				// WebRTC 发布腿:agent 出 offer,server 建发布 PC 并回 answer。
				h.WebRTCAgentOffer(dev, m.SDP)
			case "webrtc_ice":
				h.WebRTCAgentICE(dev, m.ICE)
			}
		}
	}
}

// handleClient 控制端连接:读消息 → router 分发。视频/设备列表由 hub 主动下发。
func handleClient(w http.ResponseWriter, r *http.Request) {
	raw, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("client 升级失败: %v", err)
		return
	}
	conn := hub.NewSafeConn(raw)
	defer conn.Close()

	// 租户身份来自握手时的 token(withAuth 已校验并塞进 context),之后整条连接不变。
	// WS 是长连接,中间件只在握手时跑一次 —— 所以必须在这里把身份"钉"在 Client 上,
	// 后续所有广播、订阅、命令都据此过滤。
	// 可回连的凭证也一起钉上:brain 跑 AI 任务时要以这个用户的身份回连 /mcp,
	// 那条链路没有请求头可取,而库里只存 hash、反推不出明文。
	//
	// 【用 credOf 而不是 tokenOf】—— 浏览器登录的人 ?token=/Bearer 两处都是空的
	// (身份在 cookie 里),钉空串的后果是 AI 任务 401 而界面其它一切正常。见 credOf。
	c := hub.NewClient(conn, identityOf(r.Context()), credOf(r))
	identityDone := make(chan struct{})
	defer close(identityDone)
	go watchClientIdentity(c, identityDone, func() { conn.Close() })
	h.AddClient(c)
	log.Printf("[client诊断] WS 上线 remote=%s", r.RemoteAddr)
	defer h.RemoveClient(c)
	pushTasksTo(c) // 新控制端接上先补一份任务快照,不然要等下次状态变化才看得到

	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			log.Printf("[client诊断] WS 断开 remote=%s: %v", r.RemoteAddr, err)
			return
		}
		if mt != websocket.TextMessage {
			continue
		}
		var m proto.ClientMsg
		if err := json.Unmarshal(data, &m); err != nil {
			continue
		}
		fresh, ok := freshClientIdentity(r.Context(), c)
		if !ok || !c.SameIdentity(fresh) {
			conn.Close()
			return
		}
		rtr.Dispatch(c, &m)
	}
}

// handleFlows 脚本管理 CRUD(REST):
//
//	GET  /api/flows            列出全部
//	GET  /api/flows?name=X     取一个
//	POST /api/flows            保存(body=Flow JSON)
//	DELETE /api/flows?name=X   删除
func handleFlows(w http.ResponseWriter, r *http.Request) {
	lib, libErr := flows.ForTenant(tenantOf(r.Context()))
	if libErr != nil {
		http.Error(w, libErr.Error(), http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		if name := r.URL.Query().Get("name"); name != "" {
			if r.URL.Query().Get("versions") == "1" {
				versions, err := db.ListFlowRevisions(r.Context(), tenantOf(r.Context()), name, 100)
				if err != nil {
					http.Error(w, "版本读取失败", 503)
					return
				}
				_ = json.NewEncoder(w).Encode(versions)
				return
			}
			if revision := r.URL.Query().Get("revision"); revision != "" {
				version, err := db.GetFlowRevision(r.Context(), tenantOf(r.Context()), name, revision)
				if err != nil {
					http.Error(w, "流程版本不存在或无权访问", 404)
					return
				}
				w.Header().Set("Cache-Control", "private, no-store")
				_ = json.NewEncoder(w).Encode(version)
				return
			}
			f, err := lib.Get(name)
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			w.Header().Set("ETag", strconv.Quote(f.Revision))
			_ = json.NewEncoder(w).Encode(f)
			return
		}
		list, err := lib.List()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var f flows.Flow
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		expected := strings.Trim(r.Header.Get("If-Match"), "\"")
		if expected == "" {
			expected = f.Revision
		}
		ctx := operation.WithPrincipal(r.Context(), identityOf(r.Context()).OperationPrincipal())
		if err := lib.SaveContext(ctx, &f, expected); err != nil {
			if errors.Is(err, workflow.ErrRevisionConflict) {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}
			http.Error(w, "流程保存失败", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	case http.MethodDelete:
		if err := db.DeleteFlowExpected(r.Context(), tenantOf(r.Context()), r.URL.Query().Get("name"), strings.Trim(r.Header.Get("If-Match"), "\"")); err != nil {
			if errors.Is(err, workflow.ErrRevisionConflict) {
				http.Error(w, err.Error(), 409)
				return
			}
			http.Error(w, "流程删除失败", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleMaterials 素材库 CRUD:
//
//	GET    /api/materials              列出(?platform=xhs 只看适用该平台的)
//	GET    /api/materials?id=X         取一条
//	POST   /api/materials              保存(body=Material JSON;id 为空则新建)
//	DELETE /api/materials?id=X         删除
//
// 返回列表时一并带上「已派发」统计,前端要用它显示 N 并在派发面板里灰掉重复组合 ——
// 分两个请求拿会出现列表和统计不同步的瞬间。
func handleMaterials(w http.ResponseWriter, r *http.Request) {
	lib, libErr := materials.ForTenantContext(operation.WithPrincipal(r.Context(), identityOf(r.Context()).OperationPrincipal()), tenantOf(r.Context()))
	if libErr != nil {
		http.Error(w, libErr.Error(), http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		if id := r.URL.Query().Get("id"); id != "" {
			m, err := lib.Get(id)
			if err != nil {
				materialError(w, err)
				return
			}
			_ = json.NewEncoder(w).Encode(m)
			return
		}
		list, err := lib.List(r.URL.Query().Get("platform"))
		if err != nil {
			materialError(w, err)
			return
		}
		sent, sentTo, err := lib.SentCount()
		if err != nil {
			materialError(w, err)
			return
		}
		// 汇总只显示当前可见设备，按一次范围查询过滤，避免每条发布记录再查数据库。
		actor := identityOf(r.Context())
		visibleDevices := map[string]bool{}
		if actor.Can(perm.DeviceView) {
			profiles, err := db.ListDevicesFor(r.Context(), actor)
			if err != nil {
				http.Error(w, "设备范围暂不可核对", 503)
				return
			}
			for _, profile := range profiles {
				if profile.TenantID == actor.TenantID {
					visibleDevices[profile.ID] = true
				}
			}
		}
		for id, devices := range sentTo {
			visible := []string{}
			for _, device := range devices {
				if visibleDevices[device] {
					visible = append(visible, device)
				}
			}
			sentTo[id] = visible
			sent[id] = len(visible)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"items": list, "sent": sent, "sentTo": sentTo})
	case http.MethodPost:
		var m materials.Material
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&m); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		saved, err := lib.Save(&m)
		if err != nil {
			materialError(w, err)
			return
		}
		_ = json.NewEncoder(w).Encode(saved)
	case http.MethodDelete:
		revision, _ := strconv.ParseInt(r.URL.Query().Get("revision"), 10, 64)
		if err := lib.DeleteRevision(r.URL.Query().Get("id"), revision); err != nil {
			materialError(w, err)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// defaultModelName 这个租户默认会用哪个模型(给界面当标题)。
//
// 取不到就返回空串,不返回错误 —— /api/me 是"我是谁",不该因为
// 没配模型就整个失败:那会让人连不上控制台,而真正的问题只是少配了一项。
func defaultModelName(ctx context.Context, tenantID string) string {
	cred, err := db.ResolveLLMCred(ctx, tenantID, "")
	if err != nil {
		// 【"没配模型"以外的失败必须留痕】。静默吞掉的话,界面上只是显示"模型未配置",
		// 而真实原因可能是 key 解不开(换了台服务端、钥匙不一样)——
		// 那种情况下用户会去反复重配模型,而配几次都还是这个样子。
		if !errors.Is(err, store.ErrNoModel) {
			log.Printf("[模型] 取租户 %q 的默认模型失败: %v", tenantID, err)
		}
		return ""
	}
	return cred.Model
}

// handleModels 模型配置 CRUD:
//
//	GET    /api/models              列出(自己的 + 平台公共的)
//	POST   /api/models              保存(body 见 modelReq;id 为空则新建)
//	DELETE /api/models?id=X         删除
//
// 【返回的列表里永远没有完整 API Key】—— 只有尾四位(keyTail)。
// 存进去就再也读不出来,和卡密那套一个规矩。
func handleModels(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	ctx := r.Context()
	id := identityOf(ctx)

	switch r.Method {
	case http.MethodGet:
		list, err := db.ListLLMModels(ctx, id.TenantID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": list,
			// canEdit 决定界面上显不显示「新增/编辑」。不给的话,只读角色会看到
			// 一堆点了就 403 的按钮 —— 那比看不见更让人困惑。
			"canEdit": id.Can(perm.SettingsEdit),
			// canShare 只有平台管理员有:公共模型是给所有租户兜底用的,
			// 让客户能建公共模型等于让他改别人的配置。
			"canShare": id.Can(perm.PlatformAdmin),
		})

	case http.MethodPost:
		var in modelReq
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if in.Shared && !id.Can(perm.PlatformAdmin) {
			http.Error(w, "只有平台管理员能配置公共模型", http.StatusForbidden)
			return
		}
		saved, err := db.SaveLLMModel(ctx, id.TenantID, store.LLMModel{
			ID: in.ID, Name: in.Name, BaseURL: in.BaseURL, Model: in.Model, Note: in.Note,
		}, in.APIKey, in.Shared)
		if err != nil {
			// 名称为空/地址填错属于用户输入问题,给 400,前端才能如实提示
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// 审计只记"改了哪条",【绝不记 key】—— 审计日志的可见范围比模型配置更广。
		db.Audit(ctx, id, "model:save", saved.Name,
			fmt.Sprintf("%s @ %s", saved.Model, saved.BaseURL), clientIP(r))
		_ = json.NewEncoder(w).Encode(saved)

	case http.MethodDelete:
		mid := r.URL.Query().Get("id")
		shared := r.URL.Query().Get("shared") == "1"
		if shared && !id.Can(perm.PlatformAdmin) {
			http.Error(w, "只有平台管理员能删除公共模型", http.StatusForbidden)
			return
		}
		if err := db.DeleteLLMModel(ctx, id.TenantID, mid, shared); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		db.Audit(ctx, id, "model:delete", mid, "", clientIP(r))
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// modelReq 保存模型的请求体。APIKey 留空 = 保留原来那把(见 store.SaveLLMModel)。
type modelReq struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"baseUrl"`
	Model   string `json:"model"`
	APIKey  string `json:"apiKey"`
	Note    string `json:"note"`
	Shared  bool   `json:"shared"`
}

// handleModelDefault 设默认模型:POST /api/models/default?id=X
func handleModelDefault(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := identityOf(r.Context())
	if err := db.SetDefaultLLMModel(r.Context(), id.TenantID, r.URL.Query().Get("id")); err != nil {
		// 公共模型设不成"我的默认"—— 它不属于这个租户,SetDefault 的 WHERE 会落空。
		// 这不是 bug:公共模型本来就只是兜底,想让它当默认就先复制一份到自己名下。
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	db.Audit(r.Context(), id, "model:default", r.URL.Query().Get("id"), "", clientIP(r))
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

// handleModelTest 自检一个模型配置:POST /api/models/test
//
// 两种用法:
//   - body 带完整的 baseUrl/model/apiKey → 测【还没保存】的配置(先试再存)
//   - body 只带 id → 测【已保存】的那条(key 从库里解出来,前端本来就拿不到)
//
// 【为什么必须有这个按钮】:配错模型的四种原因(连不上/key 错/模型名错/不认图片)
// 在业务日志里长得一模一样,都是"AI 执行失败"。没有自检的话,用户只能靠
// 反复真机试错来排除,而每次试错都要占一台设备几分钟。
func handleModelTest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var in modelReq
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id := identityOf(r.Context())

	cfg := brain.Config{
		BaseURL: strings.TrimSpace(in.BaseURL),
		Model:   strings.TrimSpace(in.Model),
		APIKey:  strings.TrimSpace(in.APIKey),
	}
	// 编辑已有条目时,界面上 key 是空的(看不到就没法回填)。这时从库里取原来那把 ——
	// 否则"改个模型名再测一下"会被迫重新粘贴 key,而用户手上多半已经没有了。
	if cfg.APIKey == "" && in.ID != "" {
		cred, err := db.ResolveLLMCred(r.Context(), id.TenantID, in.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		cfg.APIKey = cred.APIKey
		if cfg.BaseURL == "" {
			cfg.BaseURL = cred.BaseURL
		}
		if cfg.Model == "" {
			cfg.Model = cred.Model
		}
	}
	_ = json.NewEncoder(w).Encode(brain.Probe(r.Context(), cfg))
}

// handleMaterialUpload 图片上传(multipart,字段名 file,可多选)。
// 返回 {urls:[...]},前端把它填进素材的 images。
func handleMaterialUpload(w http.ResponseWriter, r *http.Request) {
	lib, libErr := materials.ForTenantContext(operation.WithPrincipal(r.Context(), identityOf(r.Context()).OperationPrincipal()), tenantOf(r.Context()))
	if libErr != nil {
		http.Error(w, libErr.Error(), http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// 32MB 内存上限,超出落临时文件;素材图通常几百 KB,够用
	r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()
	files := r.MultipartForm.File["file"]
	if len(files) == 0 || len(files) > 100 {
		http.Error(w, "每次需要上传1到100张图片", 400)
		return
	}
	var urls []string
	for _, fh := range files {
		f, err := fh.Open()
		if err != nil {
			http.Error(w, "上传文件暂不可读取", 503)
			return
		}
		data, err := io.ReadAll(io.LimitReader(f, (10<<20)+1))
		_ = f.Close()
		if len(data) > 10<<20 {
			http.Error(w, "单张素材图片不能超过10MiB", http.StatusRequestEntityTooLarge)
			return
		}
		if err != nil {
			http.Error(w, "图片上传不完整", 400)
			return
		}
		url, err := lib.SaveImage(fh.Filename, data)
		if err != nil {
			materialError(w, err)
			return
		}
		urls = append(urls, url)
	}
	if len(urls) == 0 {
		http.Error(w, "没有收到文件(字段名应为 file)", http.StatusBadRequest)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"urls": urls})
}

// handleDevices 设备档案(重命名/分组/备注):
//
//	GET  /api/devices    列出全部档案
//	POST /api/devices    保存一台(body=Profile JSON),存后立即重广播设备列表
func handleDevices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	tid := tenantOf(r.Context()) // 中间件保证有值
	switch r.Method {
	case http.MethodGet:
		// ?removed=1 → 已移除的那些(可恢复)。同一条路而不是新开一个接口:
		// 它回的是同一种对象、同一套租户隔离,只是换了一个 WHERE。
		var list []*store.Device
		var err error
		if r.URL.Query().Get("removed") == "1" {
			list, err = db.ListRemovedDevices(r.Context(), tid)
		} else {
			list, err = db.ListDevicesFor(r.Context(), identityOf(r.Context()))
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if list == nil {
			list = []*store.Device{} // 前端要数组,别给 null
		}
		_ = json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var p store.Device
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.ID == "" {
			http.Error(w, "bad profile", http.StatusBadRequest)
			return
		}
		// 只能改自己名下的设备:SaveDevice 的 upsert 带 tenant_id 条件,
		// 改别人的会静默不生效 —— 这里先查一次,好给出明确的 404。
		if _, err := db.GetDevice(r.Context(), tid, p.ID); err != nil {
			http.Error(w, "设备不存在", http.StatusNotFound)
			return
		}
		if err := db.SaveDevice(r.Context(), tid, &p); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		h.BroadcastDeviceList() // 立即让控制台看到新名字/分组
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})

	case http.MethodDelete:
		// 移除设备 = 释放它占的那个卡名额 + 让这台机器连不回来。
		//
		// 【这是名额唯一的回收途径】(我们选的是手动移除,不做离线自动回收),
		// 所以它必须存在 —— 否则卡一旦装满就永久锁死,换台手机都不行。
		//
		// 三件事要一起做,少一件这个功能就是假的:
		//   ① 库里改成"无主行"(store.RemoveDevice)—— 名额释放、控制台看不见、
		//      而且下次重连会被 ErrRemoved 拒掉。原来这里是 DELETE,于是设备
		//      几秒后自己回来、把名额抢回去,"腾名额换手机"根本做不成。
		//   ② 断开当前连接(h.Kick)—— 不断的话它是"看不见但还连着"的僵尸,
		//      继续上传缩略图和心跳,而界面上谁也看不到。
		//   ③ 记审计 —— 这是有后果的动作,将来一定会有人问"谁移的"。
		//
		// 手机本身不动:agent 还在跑,只是连不上了。真要它彻底停,得在手机上卸载。
		id := r.URL.Query().Get("id")
		if id == "" {
			http.Error(w, "缺 id", http.StatusBadRequest)
			return
		}
		// ?wipe=1 → 顺手把手机也清干净(卸 AutoAgent + 删内核文件)。
		//
		// 【顺序不能反,这是这段代码唯一的陷阱】必须【先】把卸载命令发下去、
		// 再解绑 + 断连。反过来的话:解绑之后 Kick 断了连接,而卸载命令再也发不出去 ——
		// 手机上留着一个连不上服务端、却还在后台跑着耗电的 agent,永远清不掉
		// (它也不会自己回来,因为无主行拦着)。
		//
		// 【为什么由 agent 自己卸而不是 adb】移除最常用的场景是"那台机器不在手边"。
		// 只做 adb 卸载,这个功能对远程机器等于不存在;而 agent 就在设备上、是 root/shell 身份,
		// 卸 APK + 删文件它全干得了。adb 那条路留给桌面客户端做兜底(agent 已经连不上时)。
		actor := identityOf(r.Context())
		profile, readErr := db.GetDevice(r.Context(), tid, id)
		if readErr != nil || !actor.CanTouchDevice(tid, profile.Group) {
			http.Error(w, "设备不存在或无权访问", 404)
			return
		}
		wipe := r.URL.Query().Get("wipe") == "1"
		wiped, wipeMsg := false, ""
		if wipe {
			// 等回执:拿到回执才说明清理脚本真的起来了。
			// 【离线就清不了】—— 这是物理事实,不是 bug:命令要有连接才发得出去。
			// 如实告诉前端,让它显示"手机上的软件没清掉,等它上线再清或用 USB 清",
			// 而不是假装成功 —— 那样用户会以为手机干净了。
			if !actor.Can(perm.DeviceAdmin) {
				http.Error(w, "清理手机需要设备管理权限", 403)
				return
			}
			principalCtx := operation.WithPrincipal(r.Context(), actor.OperationPrincipal())
			controlled, release, claimErr := h.Controls.AcquireWithin(principalCtx, id, tid, "device-remove:"+id, "tool", 5*time.Second)
			if claimErr != nil {
				http.Error(w, "设备仍在执行或存在未核对结果，请先停止并核对", 409)
				return
			}
			rep, err := h.CommandContext(controlled, id, &proto.Cmd{Cmd: "self_uninstall"}, 10*time.Second)
			release()
			switch {
			case err != nil:
				wipeMsg = "手机未清空(" + err.Error() + ")"
			case !rep.OK:
				wipeMsg = "手机未清空(设备回执:" + rep.Msg + ")"
			default:
				wiped, wipeMsg = false, "已请求清理 v2 内核；完成情况需要核对，旧版 APK 保留"
			}
			log.Printf("[device] %s 清空手机: %s", id, wipeMsg)
		}
		if wipe {
			deadline := time.NewTimer(2 * time.Second)
			releaseTick := time.NewTicker(100 * time.Millisecond)
		waitRelease:
			for {
				checkCtx, checkCancel := context.WithTimeout(r.Context(), 200*time.Millisecond)
				idleErr := db.CheckDispatchAccess(checkCtx, id)
				checkCancel()
				if idleErr == nil {
					break
				}
				select {
				case <-r.Context().Done():
					break waitRelease
				case <-deadline.C:
					break waitRelease
				case <-releaseTick.C:
				}
			}
			deadline.Stop()
			releaseTick.Stop()
		}
		if err := db.RemoveDevice(r.Context(), tid, id); err != nil {
			if errors.Is(err, devices.ErrDeviceHeld) {
				http.Error(w, "设备仍有控制会话、任务或未核对结果；若已请求清理，请核对完成后再移除", 409)
				return
			}
			if err == store.ErrNotFound {
				http.Error(w, "设备不存在", http.StatusNotFound)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		db.Audit(r.Context(), identityOf(r.Context()), "device:remove", id, wipeMsg, clientIP(r))
		wasOnline := h.Kick(id, "已被移除")
		log.Printf("[device] %s 已从租户 %s 移除(当时在线=%v,清空手机=%v),名额已释放", id, tid, wasOnline, wiped)
		h.BroadcastDeviceList()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true, "wasOnline": wasOnline, "wiped": wiped, "wipeMsg": wipeMsg,
		})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleDeviceRestore 把移除掉的设备放回来(POST /api/devices/restore?id=xxx)。
//
// 【为什么移除要可恢复】。移除的正当用途是"这台不用了,把名额腾给别的机器",
// 但点错一下的代价原来是:要么扛着 USB 线去手机跟前重装一遍,要么这台机器就废了。
// 一个每天都可能被点到的按钮,不该有这种量级的后果 —— 所以移除留了行(见 store.RemoveDevice),
// 备注名/分组/备注都还在,恢复就是把主人写回去。
//
// 权限用 device:remove 而不是 device:edit:恢复会【重新占一个名额】,
// 和移除是同一件事的两个方向,该由同一个人拍板。
func handleDeviceRestore(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tid := tenantOf(r.Context())
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		http.Error(w, "缺 id", http.StatusBadRequest)
		return
	}
	switch err := db.RestoreDevice(r.Context(), tid, id); {
	case err == nil:
	case err == store.ErrNotFound:
		http.Error(w, "没有这台已移除的设备(可能已被恢复或已重新装机)", http.StatusNotFound)
		return
	case err == store.ErrQuotaFull:
		// 【409 而不是 500】。这不是服务端出错,是名额在移除之后被别的机器占掉了 ——
		// 用户要先移除另一台才能把这台放回来,得让界面能说出这句话。
		http.Error(w, "名额已满:移除它之后你已经装了别的机器,先腾一个名额再恢复", http.StatusConflict)
		return
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	db.Audit(r.Context(), identityOf(r.Context()), "device:restore", id, "", clientIP(r))
	log.Printf("[device] %s 已恢复到租户 %s(等它自己重连即可上线)", id, tid)
	h.BroadcastDeviceList()
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

// handleDevicePause 停/起这台设备的内核。
//
//	/api/devices/pause?id=xxx&on=1&token=yyy   停:落库 + 下发 pause_kernel,agent 自己退出
//	/api/devices/pause?id=xxx&on=0&token=yyy   起:落库,守护 sh 最迟 60 秒后把它拉回来
//
// 【GET 也放行,虽然它有副作用】。按 REST 的规矩这该是 POST-only —— 但控制台上
// 不做这个开关(明确砍掉了),那"人怎么用它"就只剩浏览器地址栏一条路,而地址栏
// 只会发 GET。为一个用不上的教条把唯一的入口堵死,不值得。
//
// 代价是知道的:浏览器/聊天软件的链接预加载有可能替你点一下。所以
// 【on 必须显式写】—— 原来缺省是"停",一个手滑少打 &on=1 就把机器停了。
// 【为什么停和起不对称】停的时候设备还在线,一条命令就够;起的时候它已经下线了,
// 服务端够不着 —— 只能改库,等设备上那个守护 sh 自己回来问(见 handleAgentWake)。
// 这个不对称是物理事实,不是实现偷懒:agent 停了,连接就没了。
//
// 【停止只对在线设备开放】离线设备的真实状态没人知道:它可能是没电了、可能是
// 网断了、也可能守护根本没起来。这时候写一个 paused=1 进去,等它某天重连上来
// 反而会被这条陈旧的记录停掉 —— 用户早忘了自己点过。所以离线直接拒绝,说清原因。
func handleDevicePause(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tid := tenantOf(r.Context())
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		http.Error(w, "缺 id", http.StatusBadRequest)
		return
	}
	// 参数名叫 paused 不叫 on:这条链接是给人手输、手贴的,
	// "on=1" 到底是"开着"还是"停止开着"要想一下,而 paused=1 只有一个读法。
	//
	// 【必须显式给】。缺省值在这里是个陷阱 —— 少打一截就变成"停"。
	//
	// 【参数校验排在查设备之前】:手贴 URL 最常见的错就是漏了 &paused=1,
	// 而先查设备的话报出来的是"设备不存在" —— 把人往完全错误的方向指。
	var on bool
	switch strings.TrimSpace(r.URL.Query().Get("paused")) {
	case "0":
		on = false
	case "1":
		on = true
	default:
		http.Error(w, "缺 paused 参数:paused=1 停内核,paused=0 唤醒", http.StatusBadRequest)
		return
	}
	if !db.BelongsTo(r.Context(), tid, id) {
		http.Error(w, "设备不存在", http.StatusNotFound)
		return
	}

	if !on { // ---- 唤醒 ----
		// 【记成"有人按过唤醒"而不是简单的"没停"】。两者对设备端是不同的答案:
		// 手机上亲手勾停的机器只认前者,后者会被它当成"没人管我,继续停着"。
		if err := db.RequestWake(r.Context(), tid, id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		db.Audit(r.Context(), identityOf(r.Context()), "device:wake", id, "", clientIP(r))
		h.Logf(id, "info", "已唤醒:设备最迟 %d 秒后自己起来", wakePollSeconds)
		log.Printf("[device] %s 已唤醒(等守护轮询,最迟 %d 秒)", id, wakePollSeconds)
		// msg 是给【浏览器地址栏】看的:这条接口没有界面,回一坨裸 JSON
		// 等于让人自己翻译 paused:false 是什么意思。
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true, "paused": false, "etaSeconds": wakePollSeconds,
			"msg": fmt.Sprintf("已唤醒 %s,它最迟 %d 秒后自己起来", id, wakePollSeconds),
		})
		return
	}

	// ---- 停止 ----
	//
	// 【先落库再下发】。反过来的话,agent 收到命令立刻退出、连带把连接断掉,
	// 而库还没写 —— 这中间它的守护要是刚好来问一句,会拿到 "run",
	// 于是刚停下来的机器 2 秒后自己又起来了。
	if err := db.SetDevicePaused(r.Context(), tid, id, true); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// 等回执:agent 是先回执、再 sleep 500ms、才退出的(见 agent/commands/pause_cmds.go),
	// 所以这条 Query 拿得到结果。拿不到就说明它压根不在线。
	rep, err := h.Query(id, &proto.Cmd{Cmd: "pause_kernel"}, 8*time.Second)
	if err != nil || !rep.OK {
		// 命令没送到 → 把库改回去。留着 paused=1 的话,这台设备下次正常重连
		// 会被守护当成"该停",而用户看到的是"我什么都没干,它自己停了"。
		_ = db.SetDevicePaused(r.Context(), tid, id, false)
		msg := "设备不在线,停不了(它本来也没在跑)"
		if err == nil {
			msg = "设备回执:" + rep.Msg
		}
		http.Error(w, msg, http.StatusConflict)
		return
	}
	db.Audit(r.Context(), identityOf(r.Context()), "device:pause", id, "", clientIP(r))
	log.Printf("[device] %s 内核已停止(守护空转,等唤醒)", id)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok": true, "paused": true,
		"msg": "内核已停止。要恢复:把这条地址的 paused=1 改成 paused=0",
	})
}

// wakePollSeconds 守护 sh 停机期间的轮询间隔,和装机脚本里烧进去的那个数【必须一致】。
//
// 它就是"点唤醒到它真起来"的全部延迟。放在这里只为了让界面/日志能说出这个数,
// 服务端本身不依赖它 —— 真正生效的是设备上那一行 sleep。
const wakePollSeconds = 60

// handleAgentWake 设备端问:"我还要停着吗?"
//
//	GET /api/agent/wake/<deviceID>?token=<卡密>         →  纯文本 run | stop
//	GET /api/agent/wake/<deviceID>/local?token=<卡密>   →  同上,但语义不同(见下)
//
// 【/local 是什么】设备端在说:"这一闸是人在【我这台手机上】亲手落的
// (APK 勾选框,见 agent.paused.local)。" 服务端并不知道这件事 —— 库里记的是"没停"。
//
// 于是同一个"没停"要分开答:
//   - 普通问法:没停 → run。这是远程停止之后被唤醒的正常路径。
//   - /local 问法:只有【有人真按过唤醒】(PauseWakeAsked)才答 run;
//     单纯的"没停"要答 stop —— 否则手机上刚勾的停止,60 秒后自己就复活了。
//
// 【为什么把标记放在路径里而不是 &local=1】URL 里不能出现 &:整条守护命令在
// sh -c '...' 里,& 在解析期就是后台运算符,会把命令拦腰截断(见装机脚本注释)。
//
// 【为什么不新增一个回复词(比如 wake)】老设备上已经装好的守护只认 run/stop,
// 多一个词它一个都不匹配 —— 远程唤醒会在【已经装出去的机器】上静默失效。
// 把区分放在【问法】上,回复词永远只有两个,新老守护都读得懂。
//
// 【三个都不像 Go 服务的设计,都是被 sh 逼的】:
//
//  1. 回纯文本不回 JSON。问的人是装机脚本种下的一行 `sh` + curl,
//     在那里解 JSON 要 grep/sed,而每个 ROM 的 toybox 都差一点。
//     `[ x$R = xrun ]` 这种判断不会因为 ROM 不同而失效。
//  2. 设备 id 走【路径段】不走 query。整条守护命令是 `sh -c '...'` 一行,
//     URL 里出现 `&`(比如 ?id=x&token=y)会在【解析期】被当成后台运算符,
//     整条命令当场断掉 —— 而且断得毫无痕迹。只留一个 `?` 就安全。
//  3. 任何异常都回 stop。这条路的猜错代价不对称:误答 run 会把用户手动停掉的
//     机器叫醒(而他就在旁边看着),误答 stop 顶多晚一分钟。
func handleAgentWake(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	id := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/api/agent/wake/"))
	// 尾巴上的 /local = "这一闸是人在手机上亲手落的"。
	local := false
	if rest, ok := strings.CutSuffix(id, "/local"); ok {
		id, local = rest, true
	}
	if id == "" {
		_, _ = w.Write([]byte("stop"))
		return
	}
	state, err := db.DevicePauseState(r.Context(), tenantOf(r.Context()), id)
	if err != nil {
		// 查不到 = 不是这张卡名下的设备,或者已被移除。别把它叫醒。
		log.Printf("[wake] %s 问了但查不到(可能已移除或换了卡): %v", id, err)
		_, _ = w.Write([]byte("stop"))
		return
	}
	switch {
	case state == store.PauseStopped:
		_, _ = w.Write([]byte("stop"))
	case local && state != store.PauseWakeAsked:
		// 人在手机上停的,而控制台这边没人按过唤醒 —— 让它继续停着。
		_, _ = w.Write([]byte("stop"))
	default:
		if local {
			log.Printf("[wake] %s 可以起来了(覆盖手机上勾的停止)", id)
		} else {
			log.Printf("[wake] %s 可以起来了", id)
		}
		_, _ = w.Write([]byte("run"))
	}
}

// handleDispatch 素材派发:选素材 + 选流程 + 选设备 → 展开 → 下发回放。
//
//	POST /api/dispatch            真派发
//	POST /api/dispatch?preview=1  只返回展开后的步骤,不下发(界面拿去预览)
//
// 预览和执行走【同一条展开路径】。做成两套实现的话,界面上看到的步骤
// 和真正跑的步骤迟早会不一致 —— 那种偏差极难发现,因为两边看起来都"对"。
func handleDispatch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req campaign.Request
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求解析失败: "+err.Error(), http.StatusBadRequest)
		return
	}
	if r.URL.Query().Get("preview") == "1" {
		req.Preview = true
	}
	actor := identityOf(r.Context())
	if actor.TenantID == "" || hub.DeviceScopeResolver == nil {
		http.Error(w, "无权派发", http.StatusForbidden)
		return
	}
	for _, deviceID := range req.DeviceIDs {
		tenant, group := hub.DeviceScopeResolver(deviceID)
		if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
			http.Error(w, "设备不存在或无权访问", http.StatusForbidden)
			return
		}
	}

	// AI 学/回放模式(B):挂了意图就不走固定 Flow 派发 —— 按 平台+意图 查库,
	// 命中已学流程就回放(+自愈),没学过就让 AI 现场做一遍、编译成 flow 入库。
	if strings.TrimSpace(req.Intent) != "" {
		handleAIPublish(w, r, req)
		return
	}

	// 图片 URL 要补成设备够得着的绝对地址。手机上的 agent 连的是本机的
	// 局域网地址,不是 127.0.0.1 —— 用请求里的 Host 拼(用户从哪个地址打开
	// 控制台,设备多半也能从那个地址下载)。
	base := "http://" + r.Host
	if fw := r.Header.Get("X-Forwarded-Proto"); fw == "https" {
		base = "https://" + r.Host
	}

	// credOf 而非 tokenOf:浏览器 cookie 登录的人 tokenOf 是空的,拼不出设备下载图要带的
	// ?token=,真素材图会 401(见 absURL)。credOf 会退到会话 id,cookie 用户也给得出。
	plan, err := campaign.BuildPlanForContext(r.Context(), actor.TenantID, req, base, credOf(r))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Preview {
		_ = json.NewEncoder(w).Encode(plan)
		return
	}

	// 校验全部通过后才开跑,每台独立回放互不阻塞。
	// 交给队列,不再各起各的 goroutine。
	//
	// 裸 goroutine 的问题:选了 3 条素材发给同一台手机,就是 3 条流程同时操作
	// 同一块屏幕 —— 一条在勾图、另一条在点发布,状态互相踩,而事后看日志
	// 每一步都"成功"。队列保证同设备一条接一条,不同设备之间照旧并行。
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(idempotencyKey) > 96 {
		http.Error(w, "幂等键过长", http.StatusBadRequest)
		return
	}
	requestBytes, _ := json.Marshal(req)
	digest := sha256.Sum256(requestBytes)
	batch, err := dispatchQ.SubmitForKey(actor, hub.DeviceScopeResolver, plan.Flow, plan.Jobs, idempotencyKey, hex.EncodeToString(digest[:]))
	if err != nil {
		if errors.Is(err, execution.ErrMaterialBusy) {
			http.Error(w, "同一素材和设备已有未结束任务，请先核对原任务", 409)
		} else if errors.Is(err, execution.ErrConflict) {
			http.Error(w, "幂等键已用于不同请求，请核对原批次", http.StatusConflict)
		} else if errors.Is(err, dispatch.ErrOverloaded) {
			w.Header().Set("Retry-After", "3")
			http.Error(w, "任务队列已满，请稍后重试", http.StatusTooManyRequests)
		} else {
			log.Printf("派发持久化失败: %v", err)
			http.Error(w, "任务提交失败，请先查询任务记录再重试", http.StatusServiceUnavailable)
		}
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok": true, "jobCount": len(plan.Jobs), "batchId": batch.ID,
	})
}

// aiDownloadImages 清空 flowImage 相簿并把素材图下载进去(入库,相册可见)。
//
// token 同 dispatch.absURL 的道理:我们自己服务器的图要带 ?token= 才下得动(/materials/img
// 鉴权、设备裸 GET 带不了 Authorization 头);公网直链不是我们的服务器,原样放行。
func aiDownloadImages(ctx context.Context, deviceID string, imgs []string, baseURL, token string) error {
	if len(imgs) == 0 {
		return nil
	}
	if flows.AuthorizeRun != nil {
		if err := flows.AuthorizeRun(ctx, deviceID); err != nil {
			return err
		}
	}
	cleared, err := h.CommandContext(ctx, deviceID, &proto.Cmd{Cmd: "clear_dir", Path: "/sdcard/Pictures/flowImage"}, 20*time.Second)
	if err != nil {
		return err
	}
	if !cleared.OK {
		return fmt.Errorf("素材目录清理未成功，停止下载")
	}
	for i, src := range imgs {
		if flows.AuthorizeRun != nil {
			if err := flows.AuthorizeRun(ctx, deviceID); err != nil {
				return err
			}
		}
		u := src
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			u = strings.TrimSuffix(baseURL, "/") + "/" + strings.TrimPrefix(src, "/")
			if token != "" {
				sep := "?"
				if strings.Contains(u, "?") {
					sep = "&"
				}
				u += sep + "token=" + url.QueryEscape(token)
			}
		}
		rep, err := h.CommandContext(ctx, deviceID, &proto.Cmd{
			Cmd: "download", Val: u, Path: fmt.Sprintf("/sdcard/Pictures/flowImage/p%d.jpg", i+1),
			On: true, Value: 50,
		}, 65*time.Second)
		if err != nil {
			return err
		}
		if !rep.OK {
			return fmt.Errorf("第%d张图片下载失败", i+1)
		}
	}
	return nil
}

//go:embed CHANGELOG.md
var changelogMD string

// changelogEntry 一段版本记录。正文是 Markdown 原文,由前端渲染(标题/加粗/有序无序/代码块…)。
type changelogEntry struct {
	Version string `json:"version"`
	Date    string `json:"date"`
	Body    string `json:"body"` // 该版本的 Markdown 正文(## 与下一个 ## 之间的全部内容)
}

// parseChangelog 把 CHANGELOG.md 拆成一段段版本记录。
// 格式约定:`## <版本> (<日期>)` 起一段,其下到下一个 `## ` 之前的全部内容是该版本的
// Markdown 正文(原样保留,前端渲染)。文件顶部 `## ` 之前的说明文字忽略。
func parseChangelog(md string) []changelogEntry {
	var out []changelogEntry
	var body []string
	flush := func() {
		if len(out) > 0 {
			out[len(out)-1].Body = strings.TrimSpace(strings.Join(body, "\n"))
		}
		body = body[:0]
	}
	for _, raw := range strings.Split(md, "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.HasPrefix(line, "## ") {
			flush()
			head := strings.TrimSpace(line[3:])
			ver, date := head, ""
			if i := strings.Index(head, "("); i >= 0 {
				ver = strings.TrimSpace(head[:i])
				date = strings.Trim(head[i:], "() ")
			}
			out = append(out, changelogEntry{Version: ver, Date: date})
			continue
		}
		if len(out) > 0 { // 只收 ## 之后的内容;顶部说明文字丢弃
			body = append(body, line)
		}
	}
	flush()
	return out
}

// handleChangelog 只读返回版本更新日志(结构化 entries + 原始 markdown)。
// 页面无需按钮;要展示直接调它。作者流程见 server/CHANGELOG.md。
func handleChangelog(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"entries":  parseChangelog(changelogMD),
		"markdown": changelogMD,
	})
}

// handleKernels 内核包分发。
//
//	GET /api/kernels                列出所有包(控制台展示可选版本)
//	GET /api/kernels?arch=arm64     该架构的最新包
//	GET /api/kernels/file/<文件名>   下载包本体(设备来取)
func handleKernels(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	arch := r.URL.Query().Get("arch")
	if arch != "" {
		k, ok := kernel.Latest(arch)
		if !ok {
			http.Error(w, "没有 "+arch+" 架构的内核包", http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(kernelJSON(r, k))
		return
	}
	all, err := kernel.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := make([]map[string]any, 0, len(all))
	for _, k := range all {
		out = append(out, kernelJSON(r, k))
	}
	_ = json.NewEncoder(w).Encode(out)
}

// kernelJSON 补上设备可访问的下载地址。
//
// 地址必须用请求里的 Host 拼:agent 在手机上跑,127.0.0.1 对它是它自己。
// 这跟素材图那边同一个道理 —— 那次漏补全,现象是"下载失败"却看不出根因在地址。
func kernelJSON(r *http.Request, k kernel.Info) map[string]any {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return map[string]any{
		"version": k.Version, "arch": k.Arch, "size": k.Size, "sha256": k.SHA256,
		"url": scheme + "://" + r.Host + "/api/kernels/file/" + filepath.Base(k.File),
	}
}

func handleKernelFile(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(strings.TrimPrefix(r.URL.Path, "/api/kernels/file/"))
	if name == "" || name == "." || name == "/" {
		http.Error(w, "bad name", http.StatusBadRequest)
		return
	}
	// 只认 kernel.Dir() 下的文件,并且经过 Base() 去掉了任何路径成分 ——
	// 否则 ../../ 就能把服务端上的任意文件读走。
	http.ServeFile(w, r, filepath.Join(kernel.Dir(), name))
}

// handleKernelPush 把更新推给指定设备。
//
//	POST /api/kernels/push {"deviceIds":["phone"],"version":"1.2.3","arch":"arm64"}
//
// 版本留空 = 推该架构的最新包。
func handleKernelPush(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor := identityOf(r.Context())
	if !actor.Can(perm.DeviceAdmin) || actor.TenantID == "" || hub.DeviceScopeResolver == nil {
		http.Error(w, "无权更新设备内核", 403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req struct {
		Devices []string `json:"deviceIds"`
		Version string   `json:"version"`
		Arch    string   `json:"arch"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求解析失败: "+err.Error(), http.StatusBadRequest)
		return
	}
	if len(req.Devices) == 0 {
		http.Error(w, "没选设备", http.StatusBadRequest)
		return
	}
	if len(req.Devices) > 100 {
		http.Error(w, "单次最多100台设备", 400)
		return
	}
	seen := map[string]bool{}
	for _, device := range req.Devices {
		tenant, group := hub.DeviceScopeResolver(device)
		if seen[device] || tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
			http.Error(w, "设备重复、不存在或无权访问", 403)
			return
		}
		seen[device] = true
	}
	if req.Arch == "" {
		req.Arch = "arm64"
	}
	var k kernel.Info
	var ok bool
	if req.Version == "" {
		k, ok = kernel.Latest(req.Arch)
	} else {
		k, ok = kernel.Get(req.Version, req.Arch)
	}
	if !ok {
		http.Error(w, "找不到对应的内核包", http.StatusNotFound)
		return
	}
	if k.Size < 1 || k.Size > 128<<20 {
		http.Error(w, "内核制品必须大于0且不超过128MiB", 400)
		return
	}
	if _, err := protocol.CompareKernelVersions(k.Version, k.Version); err != nil {
		http.Error(w, "制品版本格式不受支持，请使用时间版本或语义版本", 400)
		return
	}
	info := kernelJSON(r, k)
	url, _ := info["url"].(string)
	batch, err := enqueueKernelUpdate(actor, req.Devices, k, url, r.Header.Get("Idempotency-Key"))
	if err != nil {
		status := 503
		if errors.Is(err, dispatch.ErrOverloaded) {
			status = 429
		}
		http.Error(w, "更新任务预约失败或队列容量不足", status)
		return
	}
	db.Audit(r.Context(), identityOf(r.Context()), "kernel:push",
		strings.Join(req.Devices, ","), k.Version, clientIP(r))
	_ = json.NewEncoder(w).Encode(map[string]any{
		"version": k.Version, "count": len(req.Devices), "batchId": batch.ID, "status": "queued",
	})
}

// handleShell 把一段 shell 脚本下发给指定设备执行,并把输出原样带回。
//
//	POST /api/shell {"deviceIds":["phone"],"script":"...","timeoutSec":60}
//
// 用 Query 而不是 SendCmd:运维要看的就是输出,即发不等回执等于什么都没做。
// 多台设备并发跑,各自的输出分开返回 —— 合并成一坨的话,排查时根本分不清是哪台。
func handleShell(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor := identityOf(r.Context())
	if !actor.Can(perm.DeviceAdmin) || hub.DeviceScopeResolver == nil {
		http.Error(w, "没有设备管理权限", 403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req struct {
		Devices []string `json:"deviceIds"`
		Script  string   `json:"script"`
		Timeout int      `json:"timeoutSec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求解析失败: "+err.Error(), http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Script) == "" {
		http.Error(w, "脚本为空", http.StatusBadRequest)
		return
	}
	if len(req.Devices) == 0 {
		http.Error(w, "没选设备", http.StatusBadRequest)
		return
	}
	if len(req.Devices) > 100 {
		http.Error(w, "单次最多100台设备", 400)
		return
	}
	seen := map[string]bool{}
	for _, device := range req.Devices {
		if seen[device] {
			http.Error(w, "设备不能重复", 400)
			return
		}
		seen[device] = true
		tenant, group := hub.DeviceScopeResolver(device)
		if tenant != actor.TenantID || !actor.CanTouchDevice(tenant, group) {
			http.Error(w, "设备不存在或无权访问", 403)
			return
		}
	}
	if req.Timeout <= 0 {
		req.Timeout = 60
	}
	if req.Timeout > 120 {
		http.Error(w, "脚本超时最多120秒", 400)
		return
	}

	type result struct {
		Device string `json:"deviceId"`
		OK     bool   `json:"ok"`
		Output string `json:"output"`
		Err    string `json:"error,omitempty"`
	}
	out := make([]result, len(req.Devices))
	var wg sync.WaitGroup
	for i, id := range req.Devices {
		wg.Add(1)
		go func(i int, id string) {
			defer wg.Done()
			out[i] = result{Device: id}
			ctx := operation.WithPrincipal(r.Context(), actor.OperationPrincipal())
			controlled, release, controlErr := h.Controls.AcquireWithin(ctx, id, actor.TenantID, "shell:"+actor.UserID, "tool", 5*time.Second)
			if controlErr != nil {
				out[i].Err = "设备正在被其他控制会话使用"
				return
			}
			defer release()
			fresh, authErr := currentPrincipal(controlled, actor.OperationPrincipal())
			tenant, group := hub.DeviceScopeResolver(id)
			if authErr != nil || !fresh.Can(perm.DeviceAdmin) || tenant != fresh.TenantID || !fresh.CanTouchDevice(tenant, group) {
				out[i].Err = "设备权限已变化，未执行脚本"
				return
			}
			if err := recordDeviceInteraction(controlled, id, "shell", "requested"); err != nil {
				out[i].Err = "操作审计不可写入，未执行脚本"
				return
			}
			fresh, authErr = currentPrincipal(controlled, actor.OperationPrincipal())
			tenant, group = hub.DeviceScopeResolver(id)
			if authErr != nil || !fresh.Can(perm.DeviceAdmin) || tenant != fresh.TenantID || !fresh.CanTouchDevice(tenant, group) {
				out[i].Err = "等待审计期间权限已变化，未执行脚本"
				return
			}
			phase := "unknown"
			defer func() {
				if err := recordDeviceInteraction(controlled, id, "shell", phase); err != nil {
					_ = h.HoldDevice(controlled, id)
					out[i].OK = false
					out[i].Err = "脚本结果审计未保存，请核对设备状态"
				}
			}()
			// 等待上限比脚本超时多给 15s:设备侧超时后还要把结果发回来,
			// 这边卡得一样紧的话,超时脚本的输出永远拿不到。
			rep, err := h.CommandContext(controlled, id, &proto.Cmd{Cmd: "shell", Text: req.Script, Value: req.Timeout},
				time.Duration(req.Timeout+15)*time.Second)
			if err != nil {
				if !errors.Is(err, hub.ErrExecutionUnknown) {
					phase = "failed"
				}
				out[i].Err = err.Error()
				return
			}
			var d struct {
				Output string `json:"output"`
				Error  string `json:"error"`
			}
			if err := json.Unmarshal(rep.Data, &d); err != nil && rep.OK {
				_ = h.HoldDevice(controlled, id)
				out[i].Err = "设备返回格式不完整，执行结果需核对"
				return
			}
			phase = "returned"
			if !rep.OK {
				phase = "failed"
			}
			out[i].OK = rep.OK
			out[i].Output = d.Output
			if !rep.OK {
				if d.Error != "" {
					out[i].Err = d.Error
				} else {
					out[i].Err = rep.Msg
				}
			}
		}(i, id)
	}
	wg.Wait()
	// shell 是后果最大的一个动作:它能在设备上跑任意命令。必须留痕。
	db.Audit(r.Context(), identityOf(r.Context()), "shell:run",
		strings.Join(req.Devices, ","), fmt.Sprintf("脚本长度%d字节，正文未记录", len(req.Script)), clientIP(r))
	_ = json.NewEncoder(w).Encode(map[string]any{"results": out})
}

// ---- 派发队列状态推送 ----
//
// 和任务推送同一套合并策略:一份活 39 步、每步都会触发一次变更,
// 几台设备同时跑时频率很高,直接广播会把控制台刷爆。

var dispatchPushPending int32

func broadcastDispatch() {
	if !atomic.CompareAndSwapInt32(&dispatchPushPending, 0, 1) {
		return // 已有一次待发,合并掉
	}
	time.AfterFunc(150*time.Millisecond, func() {
		atomic.StoreInt32(&dispatchPushPending, 0)
		h.BroadcastFor(func(c *hub.Client) proto.ServerMsg {
			data, _ := json.Marshal(dispatchQ.BatchesFor(c.Identity(), hub.DeviceScopeResolver))
			return proto.ServerMsg{Type: "dispatch", Jobs: data}
		})
	})
}

// handleDispatchStatus 派发队列快照(任务页轮询/首次加载用;实时更新走 WS 推送)。
func handleDispatchStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(dispatchQ.BatchesFor(identityOf(r.Context()), hub.DeviceScopeResolver))
}

func handleDispatchStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var request struct {
		BatchID string `json:"batchId"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&request); err != nil || request.BatchID == "" {
		http.Error(w, "缺少有效批次", http.StatusBadRequest)
		return
	}
	if err := dispatchQ.CancelFor(identityOf(r.Context()), hub.DeviceScopeResolver, request.BatchID); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "cancelRequested": true})
}

// handleMe 返回当前身份。前端启动时调它:200 → 进主界面;401 → 显示 token 输入页。
//
// 单独一个轻接口而不是让前端拿 /api/devices 试探:那个要查库、可能返回一大坨数据,
// 而这里只回答"你是谁",顺带把租户名给前端显示("当前账号:默认租户")。
//
// 匿名标记要如实告诉前端 —— 本地开发不填 token 也能进,界面上得能看出来
// "现在是没有鉴权的状态",否则公网忘了开 STRICT 也没人察觉。
// handleRTCConfig 返回 WebRTC 的 STUN/TURN 配置(浏览器建 PeerConnection 用)。
// 凭证来自 env(AUTOGO_V2_TURN_*);未配置时 iceServers 为空,浏览器只走直连。
func handleRTCConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"iceServers": hub.ICEServersFromEnv()})
}

func handleMe(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	tid := tenantOf(r.Context())
	name := tid
	if ts, err := db.ListTenants(r.Context()); err == nil {
		for _, t := range ts {
			if t.ID == tid {
				name = t.Name
				break
			}
		}
	}
	id := identityOf(r.Context())
	// 权限点列表给前端做按钮显隐用。
	//
	// 【它只是体验,不是安全】—— 前端拿它决定"显示还是灰掉",
	// 而真正拦住人的是三个执行点(HTTP route / WS Dispatch / MCP 中间件)。
	// 把这两件事分清楚很重要:前端少判一处只是按钮多显示了一个,点了会 403;
	// 后端少判一处才是越权。
	perms := make([]string, 0, 20)
	for _, p := range id.Perms() {
		perms = append(perms, string(p))
	}
	out := map[string]any{
		"tenant":    tid,
		"name":      name,
		"anonymous": id.Anonymous, // 既没登录也没带卡却进来了 = 本地开发后门
		"role":      string(id.Role),
		"roleName":  perm.RoleName[id.Role],
		"perms":     perms,
		"scope":     string(id.Scope),
		// 到期时间给试用账号用:界面上显示"试用中,还剩 42 分钟"。
		// 永久 token 是 0,前端据此不显示倒计时。
		"expiresAt": db.TokenExpiry(r.Context(), tokenOf(r)),
		// 当前【这个租户】默认用的大模型名,给会话面板当标题(像聊天窗那样显示模型)。
		//
		// 【必须从配置读,不能在前端写死】换个默认模型,界面就该跟着变;
		// 写死的话会出现"界面写着 autoglm-phone、实际在调另一个模型"这种最误导的状态。
		// 未配置时给空串 —— 前端据此显示"模型未配置",而不是假装有一个。
		"model": defaultModelName(r.Context(), id.TenantID),
	}
	// 登录的话把账号名给出去,界面上显示"当前账号:xxx"。
	//
	// 【按 Identity 判断,不要按 cookie 判断】。桌面客户端把会话 id 放在
	// Authorization 头里(跨站 cookie 存不住,见 authTenant),按 cookie 判断的话
	// 客户端里账号名永远是空的 —— 而那正是"看不出自己是谁"这类事故的温床。
	// UserID 非空 = 这是个人;卡密和匿名都没有 UserID。
	if id.UserID != "" {
		out["username"] = id.Username
		out["loggedIn"] = true
	}
	// 带卡来的(安装器、设备)顺带把这张卡的名额报出来。
	//
	// 【在这里给,是为了让安装器在装之前就能拦住】—— 名额满了才在设备注册时拒绝的话,
	// 用户看到的是"装完了却不在线",猜不到原因;装之前显示"还剩 0/3",他当场就明白了。
	if tok := tokenOf(r); tok != "" {
		if used, max, err := db.TokenQuota(r.Context(), store.HashToken(tok)); err == nil {
			out["maxDevices"] = max // 999 = 不限(库里的历史 0 也是不限,见 store.IsUnlimited)
			out["usedSlots"] = used
		}
	}
	// 【租户配额一律给】—— 这是上级卖给他的那个总数(tenants.max_devices),
	// 客户自己改不了。上面那两个字段说的是"我进来用的这张卡"还剩几个名额,
	// 而登录进来的人根本没带卡,于是界面上什么都看不到 —— 发卡时也就不知道
	// 总共几台、还能发几台,只能一头撞在"超出配额"上才反应过来。
	//
	//   tenantMax    总共能装几台(999 = 不限)
	//   tenantUsed   已经装了几台(真实设备数)
	//   issuedSlots  已经发出去的卡加起来占了多少名额 —— 发新卡的上限是 tenantMax - issuedSlots
	//
	// 注意 tenantUsed 和 issuedSlots 是两个数,不要混:发了一张 7 台的卡但只装了 2 台,
	// 前者 2、后者 7,而"还能发几台"看的是后者。
	if used, max, err := db.TenantQuota(r.Context(), tid); err == nil {
		out["tenantMax"] = max
		out["tenantUsed"] = used
		if issued, err := db.IssuedSlots(r.Context(), tid); err == nil {
			out["issuedSlots"] = issued
		}
	}
	_ = json.NewEncoder(w).Encode(out)
}

// handleTokens 自助管理【本租户】的 token:列出 / 新发 / 吊销。
//
// 只能管自己的 —— tenantID 来自中间件,不接受前端传参。想管别人的租户
// 就得先有别人的 token,那本身就已经是那个租户了。
//
// 开新租户【不在这里】:那是运营动作(发卡给客户),走服务器上的 token 命令。
// 放进客户界面等于让任何人都能凭空造账号。
// tokenOwnerTenant 决定一次"按指纹操作卡"该落到哪个租户：
//   · 平台管理员：列表是跨租户的，按指纹反查真实归属
//   · 其他人：固定自己租户（传别人的指纹会查不到，退化成 404）
func tokenOwnerTenant(ctx context.Context, ownTenant, fingerprint string) (string, error) {
	id := identityOf(ctx)
	if !id.PlatformAdmin {
		return ownTenant, nil
	}
	return db.TenantOfToken(ctx, fingerprint)
}

func handleTokens(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	tid := tenantOf(r.Context())
	switch r.Method {
	case http.MethodGet:
		// 平台管理员看全部租户的卡（前端多一列"租户"）；租户管理员只看自己的。
		var list []*store.Token
		var err error
		if id := identityOf(r.Context()); id.PlatformAdmin {
			list, err = db.ListAllTokens(r.Context())
		} else {
			list, err = db.ListTokens(r.Context(), tid)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if list == nil {
			list = []*store.Token{}
		}
		_ = json.NewEncoder(w).Encode(list)

	case http.MethodPost:
		var req struct {
			Label      string `json:"label"`
			Days       int    `json:"days"`
			MaxDevices int    `json:"maxDevices"` // 999 = 不限
			// TenantID 只对平台管理员有效：给指定客户发卡。
			// 租户管理员传了别人的租户会被下面挡成 403 —— 不能靠前端不传。
			TenantID string `json:"tenantId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		// 归一化:0 和负数一律当"不限"存成 999。
		// 不归一的话库里会同时存在 0 和 999 两种"不限",
		// 以后写 SQL 统计的人只会想到其中一种。
		if req.MaxDevices <= 0 || req.MaxDevices > store.Unlimited {
			req.MaxDevices = store.Unlimited
		}

		// 目标租户：默认自己；平台管理员可指定给别人（给客户发卡）。
		targetTenant := tid
		if req.TenantID != "" && req.TenantID != tid {
			if !identityOf(r.Context()).PlatformAdmin {
				http.Error(w, "只有平台管理员能给其他租户发卡", http.StatusForbidden)
				return
			}
			// 校验租户真实存在，避免把卡发进一个不存在的 tenant（之后谁也查不到）。
			tenants, terr := db.ListTenants(r.Context())
			if terr != nil {
				http.Error(w, terr.Error(), http.StatusInternalServerError)
				return
			}
			found := false
			for _, tn := range tenants {
				if tn.ID == req.TenantID {
					found = true
					break
				}
			}
			if !found {
				http.Error(w, "目标租户不存在", http.StatusNotFound)
				return
			}
			targetTenant = req.TenantID
		}

		tok, err := store.NewToken()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var exp int64
		if req.Days > 0 {
			exp = time.Now().AddDate(0, 0, req.Days).Unix()
		}
		if err := db.AddTokenWithQuota(r.Context(), targetTenant, tok, req.Label, exp, req.MaxDevices); err != nil {
			// 超配额【不是服务端出错】,是用户要发的比他买的多。回 409 而不是 500 ——
			// 前端据此把这句话原样摆给用户看,而 500 会被当成"系统坏了"去查日志。
			if errors.Is(err, store.ErrQuotaExceeded) {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		db.Audit(r.Context(), identityOf(r.Context()), "token:issue", req.Label,
			fmt.Sprintf("名额 %d", req.MaxDevices), clientIP(r))
		// 明文只在这一次响应里出现,库里存的是 hash。前端必须提示用户立刻保存。
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "token": tok})

	case http.MethodDelete:
		// 两种吊销方式:
		//   ?id=<指纹>   界面用。指纹是 ListTokens 给出的 key_hash 前 10 位。
		//   ?token=<明文> 手上还有明文时用(命令行、脚本)。
		//
		// 【指纹这条路必须限定租户】—— 指纹是显示在界面上的,
		// 不限定的话,拿到别人截图里的一串指纹就能吊销别人的卡。
		if id := r.URL.Query().Get("id"); id != "" {
			// 平台管理员按指纹反查租户（列表是跨租户的），其他人固定自己租户。
			owner, terr := tokenOwnerTenant(r.Context(), tid, id)
			if terr != nil {
				http.Error(w, "这张卡不存在", http.StatusNotFound)
				return
			}
			if err := db.RevokeTokenByID(r.Context(), owner, id); err != nil {
				http.Error(w, "这张卡不存在或不属于当前账号", http.StatusNotFound)
				return
			}
			db.Audit(r.Context(), identityOf(r.Context()), "token:revoke", id, "", clientIP(r))
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
			return
		}
		tok := r.URL.Query().Get("token")
		if tok == "" {
			http.Error(w, "缺少 id 或 token 参数", http.StatusBadRequest)
			return
		}
		// 先确认这个 token 确实属于本租户,否则就成了"拿自己的号吊销别人的 token"
		if got, err := db.VerifyToken(r.Context(), tok, false); err != nil || got != tid {
			http.Error(w, "token 不存在或不属于当前账号", http.StatusNotFound)
			return
		}
		if err := db.RevokeToken(r.Context(), tok); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		db.Audit(r.Context(), identityOf(r.Context()), "token:revoke", "", "", clientIP(r))
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleTokenReveal 按指纹取回卡密明文,供运营复制给别人。
//
// 【每一次都记审计】。这是把凭证读出来 —— 将来真出了"卡怎么泄露的"这种事,
// 日志里得能查到谁在什么时候看过哪张。不记的话这个功能就是个无痕后门。
func handleTokenReveal(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r.Context())
	fp := r.URL.Query().Get("id")
	owner, terr := tokenOwnerTenant(r.Context(), id.TenantID, fp)
	if terr != nil {
		http.Error(w, "这张卡不存在", http.StatusNotFound)
		return
	}
	plain, err := db.RevealToken(r.Context(), owner, fp)
	if err != nil {
		// 三种失败的处置完全不同,别糊成一句"失败":
		//   老卡没存过 -> 只能重新生成
		//   钥匙不对   -> 多台服务端各用各的钥匙(运维问题)
		//   不存在     -> 指纹错了或不是你的卡
		switch {
		case errors.Is(err, store.ErrNoSecret):
			http.Error(w, "这张卡是旧版发的,没有存过明文 —— 只能重新生成一张", http.StatusGone)
		case errors.Is(err, store.ErrWrongKey):
			http.Error(w, "这张卡是用另一把密钥加密的,当前服务端看不了(多台服务端要共用同一把 AUTOGO_V2_TOKEN_KEY)", http.StatusConflict)
		default:
			http.Error(w, "这张卡不存在或不属于当前账号", http.StatusNotFound)
		}
		return
	}
	db.Audit(r.Context(), id, "token:reveal", fp, "", clientIP(r))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// 【不要缓存】。凭证进了磁盘缓存就等于多了一份副本。
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{"token": plain})
}

// handleTokenRegenerate 换一张新卡:同备注/同名额/同到期,旧的当场吊销。
//
// 【为什么要有服务端这条路】。前端原来是"先调发卡、再调吊销"两步做的,
// 中间那一瞬间两张卡同时有效,名额加起来超过配额 —— 于是名额刚好用满的账号
// (配额 7 台 + 手里一张 7 台的卡)点「重新生成」永远失败,报的还是"超出配额",
// 而用户根本没想多要名额。挪到服务端一个事务里做,见 store.RegenerateToken。
func handleTokenRegenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store") // 响应里带着明文
	id := identityOf(r.Context())
	fp := r.URL.Query().Get("id")
	tok, err := store.NewToken()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	owner, terr := tokenOwnerTenant(r.Context(), id.TenantID, fp)
	if terr != nil {
		http.Error(w, "这张卡不存在", http.StatusNotFound)
		return
	}
	label, err := db.RegenerateToken(r.Context(), owner, fp, tok)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "这张卡不存在、已吊销,或不属于当前账号", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// 两条审计都要记:对旧卡是吊销,对新卡是发放。只记一条的话
	// 日志里会出现"卡凭空多了一张"或"凭空少了一张"。
	db.Audit(r.Context(), id, "token:revoke", fp, "重新生成", clientIP(r))
	db.Audit(r.Context(), id, "token:issue", label, "重新生成", clientIP(r))
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "token": tok})
}

// handleCustomers 直接开一个【客户】:独立租户、自己的设备和卡,和你互不可见。
//
// 【为什么必须有这个入口】。系统里原来只有两条路,都不对:
//
//	加成员   -> 建的是同租户的员工,他一登录就看到你全部设备(误用过)
//	邀请注册 -> 要把链接发给对方、由他自己填账号密码;而且注册页只在【没登录】时
//	            才出现,你想自己代注册就得先把自己登出去
//
// 卖卡这门生意里"给客户开个号"是最高频的动作,不该绕这么大一圈。
//
// GET  列出所有客户(租户 + 他的账号 + 卡/设备数)
// POST {username, password, maxDevices} -> 建账号(自带租户和 owner 角色)
//
//	maxDevices > 0 时顺手发一张卡,明文只在这次响应里给一遍。
//
// 权限暂时用 member:manage(能管人的就能开客户)。等真的有了多个客户租户,
// 这里该收紧成平台管理员 —— 否则客户 A 也能开出客户 B。
func handleCustomers(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r.Context())
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	switch r.Method {
	case http.MethodGet:
		// 【只列我开的】。早先这里是"列出全部、排除自己",看着差不多,
		// 实际把其它所有租户的名字都端了出去 —— 而租户名往往就是客户名。
		// 实测:新开的客户登录后,在自己的客户列表里看到了上级的租户。
		ts, err := db.ListChildTenants(ctx, id.TenantID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		us, _ := db.ListUsers(ctx)
		out := make([]map[string]any, 0, len(ts))
		for _, t := range ts {
			names := []string{}
			for _, u := range us {
				if u.TenantID == t.ID {
					names = append(names, u.Username)
				}
			}
			cards, _ := db.ListTokens(ctx, t.ID)
			slots, used := 0, 0
			for _, c := range cards {
				if c.Status == "active" {
					slots += c.MaxDevices
					used += c.UsedSlots
				}
			}
			// 【配额和"已发名额"是两个数,都要给】。原来只给 slots(他名下几张卡
			// 加起来的名额),于是客户把卡吊销掉之后这一列显示 0 ——
			// 看起来像"他的额度没了",而实际卖给他的 7 台一直在 tenants.max_devices 里。
			// 卖出去多少台以配额为准,slots 只说明他自己怎么分的。
			quota := 0
			if _, max, err := db.TenantQuota(ctx, t.ID); err == nil {
				quota = max
			}
			out = append(out, map[string]any{
				"tenant": t.ID, "name": t.Name, "status": t.Status,
				"users": names, "cards": len(cards), "slots": slots, "used": used,
				"quota": quota, "createdAt": t.CreatedAt,
			})
		}
		_ = json.NewEncoder(w).Encode(out)

	case http.MethodPost:
		var in struct {
			Username   string `json:"username"`
			Password   string `json:"password"`
			MaxDevices int    `json:"maxDevices"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "请求格式不对", http.StatusBadRequest)
			return
		}
		// CreateUser 会【自带一个租户】并赋 owner 角色 —— 这正是"客户"的定义:
		// 他是自己那一套的主人。和 CreateUserForTenant(加成员)是两个函数,别混。
		u, err := db.CreateUserWithParent(ctx, strings.TrimSpace(in.Username), in.Password, id.TenantID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		out := map[string]any{"username": u.Username, "tenant": u.TenantID}

		// 【配额写在租户上,这才是你卖出去的那个数】。
		//
		// 只发一张卡是不够的:客户是自己租户的 owner,天生能发卡,
		// 他给自己再开一张就突破了。租户配额他没有任何接口碰得到,
		// 而发卡和装机两处都会拿它来卡(见 AddTokenWithQuota / EnsureDevice)。
		if in.MaxDevices > 0 {
			if err := db.SetTenantQuota(ctx, u.TenantID, in.MaxDevices); err != nil {
				log.Printf("[account] 设配额失败 %s: %v", u.TenantID, err)
			}
			out["quota"] = in.MaxDevices
		}

		// 顺手发一张卡。开客户和给额度本来就是同一件事,分两步做只会让人漏掉第二步,
		// 然后客户拿着账号却装不了任何设备。
		if in.MaxDevices > 0 {
			tok, err := store.NewToken()
			if err == nil {
				if err = db.AddTokenWithQuota(ctx, u.TenantID, tok, u.Username+" 的卡", 0, in.MaxDevices); err == nil {
					out["token"] = tok
					out["maxDevices"] = in.MaxDevices
				}
			}
			if err != nil {
				// 账号已经建好了,卡没发出来 —— 说清楚,别让人以为整件事失败了
				out["cardError"] = "账号已创建,但发卡失败: " + err.Error()
			}
		}
		db.Audit(ctx, id, "customer:add", u.Username, u.TenantID, clientIP(r))
		log.Printf("[account] 开客户 %s (租户 %s) by %s", u.Username, u.TenantID, id.Username)
		_ = json.NewEncoder(w).Encode(out)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleInvite 给管理员看的邀请注册链接。
//
// 【为什么要有这个】:系统里"加人"有两个入口,产出的东西完全不同 ——
//
//	成员管理 -> 团队里的同事,和你共享【同一批设备和卡】
//	邀请注册 -> 一个【独立客户】,自己的租户、自己的设备,互相看不见
//
// 而邀请码原来只存在于服务端的环境变量里,管理员在界面上根本无从得知,
// 于是只剩"加成员"一条看得见的路 —— 想开客户的人就会误用它,
// 结果是新人一登录就看到别人的全部设备。把码露出来,两条路才都走得通。
func handleInvite(w http.ResponseWriter, r *http.Request) {
	// 注册链接直接给完整的:带上 ?code= 打开就是填好码的注册页(见 TokenGate)。
	// 用请求里的 Host 拼,而不是配置项 —— 部署在哪个域名下就给哪个,不会发错。
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	code := inviteCode()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"code": code,
		"url":  fmt.Sprintf("%s://%s/?code=%s", scheme, r.Host, code),
	})
}

// ensureAdmin 库里没有任何账号时,给【首个租户】建一个 admin,返回明文密码(只此一次)。
// 已有账号则返回空串,什么都不做。
//
// 关键在于它接管的是首个租户而不是新建一个:老部署里设备、卡、素材全挂在那个租户下,
// 新建租户的话 admin 登进去会看到一个空界面,而他的东西都在另一个"看不见的"租户里。
func ensureAdmin(ctx context.Context) (password, username string, err error) {
	us, err := db.ListUsers(ctx)
	if err != nil {
		return "", "", err
	}
	if len(us) > 0 {
		return "", "", nil
	}
	ts, err := db.ListTenants(ctx)
	if err != nil {
		return "", "", err
	}
	if len(ts) == 0 {
		return "", "", nil // 连租户都没有,Bootstrap 会先建;下次启动再补
	}
	pw, err := store.NewToken() // 32 位随机十六进制当初始密码,足够强
	if err != nil {
		return "", "", err
	}
	pw = pw[:12] // 截短一点,人还要手输一次
	if err := db.CreateUserForTenant(ctx, "admin", pw, ts[0].ID); err != nil {
		return "", "", err
	}
	// 【首个账号必须同时是平台管理员】。否则新装的库里没人能开客户、看运营看板、
	// 给别的租户发卡 —— 只能 SSH 上去敲 token 命令加标记，而新用户根本不知道有这一步。
	// 老库升级时这里会跳过（上面 len(us)>0 直接返回），不会把已有账号提权。
	if err := db.SetPlatformAdmin(ctx, "admin", true); err != nil {
		log.Printf("  [警告] 未能把 admin 设为平台管理员: %v", err)
	}
	// 【必须给角色】。建了账号不给角色 = 建了个登得进去但什么都干不了的号:
	// 侧栏一项菜单都没有、每个接口都 403,而现象看起来像"系统坏了"。
	// 这个坑真的踩过一次(admin 是 RBAC 之前建的,没人给它补角色)。
	u, err := db.UserByUsername(ctx, "admin")
	if err != nil {
		return "", "", err
	}
	if err := db.AssignRole(ctx, u.ID, perm.RoleOwner); err != nil {
		return "", "", err
	}
	return pw, "admin", nil
}

// menuItem 侧栏的一项。
type menuItem struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Icon  string `json:"icon"`
}

// menuDefs 菜单及其所需权限。顺序就是侧栏顺序。
//
// 【菜单不写在前端】—— 写在前端的话,"这个角色能看到什么"就有了两个来源
// (前端的判断 + 后端的拦截),两边迟早不一致;而不一致的表现是
// "菜单点得进去但里面全是 403",用户会以为系统坏了。
var menuDefs = []struct {
	menuItem
	Need perm.Point
}{
	// 【菜单 key 不跟着改名】。"devices" 这个 key 串着前端路由、store 的 view、
	// 权限点和多处判断;改文案是改文案,改 key 是改协议 —— 后者一旦漏改一处,
	// 表现是"点了没反应"或"菜单点得进去但里面是空的",而这类问题很难联想到改名上。
	{menuItem{"devices", "AI员工", "🤖"}, perm.DeviceView},
	{menuItem{"scripts", "工作流", "🔀"}, perm.FlowView},
	{menuItem{"content", "素材库", "🗂"}, perm.MaterialView},
	{menuItem{"tasks", "任务", "📋"}, perm.DeviceView},
	{menuItem{"results", "成果中心", "📚"}, perm.ResultView},
	// 成员和客户【必须分成两项】。它们产出的东西完全不同(团队里的人 vs 独立客户),
	// 挤在一起的话,想开客户的人只会看到"添加成员"然后建错 —— 已经发生过一次,
	// 后果是新账号一登录就看到了别人的全部设备。名字本身就是最好的说明。
	{menuItem{"members", "成员", "👥"}, perm.MemberManage},
	{menuItem{"customers", "客户", "🏢"}, perm.PlatformAdmin},
	// 运营看板是【平台方自己看数据】用的，所以权限点用 PlatformAdmin：
	// 租户管理员（tenant_owner）与操作员都看不到，也不会在菜单里出现。
	{menuItem{"ops", "运营看板", "📈"}, perm.PlatformAdmin},
	{menuItem{"tokens", "卡密", "🎫"}, perm.TokenView},
	// 模型单列一项而不是塞进「系统设置」:它是每天要碰的东西(换模型、看哪个更稳),
	// 埋在设置里等于每次都多两步。而且它有自己的列表形态,和设置那种表单不是一类。
	{menuItem{"models", "模型", "🧠"}, perm.SettingsEdit},
	{menuItem{"audit", "操作日志", "📜"}, perm.AuditView},
	{menuItem{"settings", "系统设置", "⚙"}, perm.SettingsEdit},
}

// handleMenus 返回当前身份可见的菜单。前端拿到什么就渲染什么。
func handleMenus(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r.Context())
	out := make([]menuItem, 0, len(menuDefs))
	for _, m := range menuDefs {
		if id.Can(m.Need) {
			out = append(out, m.menuItem)
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}

// handleMembers 成员管理:列出 / 加人 / 改角色和范围 / 移除。
func handleMembers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	id := identityOf(r.Context())
	ctx := r.Context()

	switch r.Method {
	case http.MethodGet:
		// 平台管理员看【全部租户】的用户（带租户列）；租户管理员只看本租户。
		// 这是"客户下面有谁"唯一的入口，别在别处再开一条只读旁路。
		var list []*store.Member
		var err error
		if id.PlatformAdmin {
			list, err = db.ListAllMembers(ctx)
		} else {
			list, err = db.ListMembers(ctx, id.TenantID)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		for _, m := range list {
			m.IsSelf = m.UserID == id.UserID
		}
		// 在线状态：一次查完再配对（见 LastSeenMap 注释里的 N+1 说明）。
		uids := make([]string, 0, len(list))
		for _, m := range list {
			if m.UserID != "" {
				uids = append(uids, m.UserID)
			}
		}
		if seen, err := db.LastSeenMap(ctx, uids); err == nil {
			now := time.Now()
			for _, m := range list {
				if ts, ok := seen[m.UserID]; ok {
					m.LastSeenAt = ts
					m.Online = now.Sub(time.Unix(ts, 0)) < store.OnlineWindow
				}
			}
		}
		_ = json.NewEncoder(w).Encode(list)

	case http.MethodPost:
		var in struct {
			Username string   `json:"username"`
			Password string   `json:"password"`
			Role     string   `json:"role"`
			Scope    string   `json:"scope"`
			Groups   []string `json:"groups"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "请求格式不对", http.StatusBadRequest)
			return
		}
		role := perm.Role(in.Role)
		if _, ok := perm.Matrix[role]; !ok {
			http.Error(w, "未知角色", http.StatusBadRequest)
			return
		}
		// 【建到当前租户下】,不是新建租户 —— 成员是"同一个账号空间里的另一个人"。
		if err := db.CreateUserForTenant(ctx, in.Username, in.Password, id.TenantID); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		u, err := db.UserByUsername(ctx, in.Username)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := db.AssignRole(ctx, u.ID, role); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		scope := perm.Scope(in.Scope)
		if scope != perm.ScopeGroup {
			scope = perm.ScopeAll
		}
		if err := db.SetScope(ctx, u.ID, scope, in.Groups); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		db.Audit(ctx, id, "member:add", in.Username, string(role), clientIP(r))
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})

	case http.MethodPut:
		var in struct {
			UserID string   `json:"id"`
			Role   string   `json:"role"`
			Scope  string   `json:"scope"`
			Groups []string `json:"groups"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.UserID == "" {
			http.Error(w, "请求格式不对", http.StatusBadRequest)
			return
		}
		// 只能改本租户的人。不查这一步的话,拿到别的租户的 user_id 就能改他的角色。
		if !db.UserInTenant(ctx, in.UserID, id.TenantID) {
			http.Error(w, "成员不存在", http.StatusNotFound)
			return
		}
		// 【不能改自己的角色】—— 否则唯一的管理员可以把自己降级,
		// 之后这个租户再也没人能管成员和卡密了,只能找我们从命令行救。
		if in.UserID == id.UserID {
			http.Error(w, "不能修改自己的角色", http.StatusBadRequest)
			return
		}
		if role := perm.Role(in.Role); in.Role != "" {
			if _, ok := perm.Matrix[role]; !ok {
				http.Error(w, "未知角色", http.StatusBadRequest)
				return
			}
			if err := db.AssignRole(ctx, in.UserID, role); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		scope := perm.Scope(in.Scope)
		if scope != perm.ScopeGroup {
			scope = perm.ScopeAll
		}
		if err := db.SetScope(ctx, in.UserID, scope, in.Groups); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// 角色/范围变了,把他的会话踢掉 —— 身份是在登录时解析的,
		// 不踢的话新权限要等他下次登录才生效,而"改了没生效"最容易被当成 bug。
		invalidateUser(id.TenantID, in.UserID)
		db.Audit(ctx, id, "member:update", in.UserID, in.Role+"/"+in.Scope, clientIP(r))
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})

	case http.MethodDelete:
		uid := r.URL.Query().Get("id")
		if uid == "" {
			http.Error(w, "缺 id", http.StatusBadRequest)
			return
		}
		if uid == id.UserID {
			http.Error(w, "不能移除自己", http.StatusBadRequest)
			return
		}
		if err := db.RemoveMember(ctx, id.TenantID, uid); err != nil {
			if err == store.ErrNotFound {
				http.Error(w, "成员不存在", http.StatusNotFound)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		db.Audit(ctx, id, "member:remove", uid, "", clientIP(r))
		invalidateUser(id.TenantID, uid)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleAudit 操作日志查询。
func handleAudit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	id := identityOf(r.Context())
	list, err := db.ListAudit(r.Context(), id.TenantID, 200)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(list)
}

// clientIP 取真实来源 IP。经 nginx/frp 转发时 RemoteAddr 是回环,要看转发头。
func clientIP(r *http.Request) string {
	if a := forwardedAddr(r); a != "" {
		return a
	}
	return r.RemoteAddr
}

// inviteCode 注册邀请码。默认值是给自己人开局用的,公网部署【务必】用环境变量改掉 ——
// 不改的话等于开放注册,谁读过这份代码谁就能建号。
func inviteCode() string {
	if c := os.Getenv("AUTOGO_V2_INVITE_CODE"); c != "" {
		return c
	}
	return "tcodev"
}

// handleRegister 注册账号。需要邀请码,否则任何人都能刷出一堆空账号。
//
// 【故意不套 withAuth】—— 来注册的人还没有身份,套上就是"要有账号才能建账号"。
// 这和 /api/trial 是同一类接口,所以同样要自带门槛(那边是每日配额,这边是邀请码)。
func handleRegister(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Code     string `json:"inviteCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "请求格式不对", http.StatusBadRequest)
		return
	}
	// 邀请码也接受从地址栏传(?code=xxx),方便直接发一条带码的注册链接出去。
	if in.Code == "" {
		in.Code = r.URL.Query().Get("code")
	}
	if in.Code != inviteCode() {
		// 不说"邀请码错了"还是"没填",两者都是同一句 —— 不给试探的人任何反馈差异。
		http.Error(w, "邀请码无效", http.StatusForbidden)
		return
	}
	u, err := db.CreateUser(r.Context(), in.Username, in.Password)
	if err != nil {
		// 这里的错误是给人看的("用户名已被占用"/"密码至少 6 位"),原样透出。
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("[account] 新账号 %s (租户 %s)", u.Username, u.TenantID)

	// 注册完直接登录,省一步 —— 刚建好账号还要再填一次密码是没道理的。
	sid, err := db.CreateSession(r.Context(), u.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	setSessionCookie(w, r, sid)
	// 登录那一刻就算"在线"：控制台登录后未必马上打别的接口，
	// 不在这里记一次的话，刚登录的用户会短暂显示离线。
	touchPresence(perm.Identity{UserID: u.ID, Username: u.Username, TenantID: u.TenantID})
	_ = json.NewEncoder(w).Encode(map[string]any{"username": u.Username, "ok": true})
}

// handleLogin 登录。
func handleLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "请求格式不对", http.StatusBadRequest)
		return
	}
	u, err := db.Authenticate(r.Context(), in.Username, in.Password)
	if err != nil {
		// 用户名不存在和密码错误回同一句:分开报等于把"这个用户名存在"送给爆破的人。
		http.Error(w, "用户名或密码不对", http.StatusUnauthorized)
		return
	}
	sid, err := db.CreateSession(r.Context(), u.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	setSessionCookie(w, r, sid)
	_ = json.NewEncoder(w).Encode(map[string]any{"username": u.Username, "ok": true})
}

// handleLogout 退出登录:删库里的会话 + 让 cookie 立刻过期。
// 两件事都要做 —— 只删 cookie 的话那个会话 id 还能被别处继续用。
func handleLogout(w http.ResponseWriter, r *http.Request) {
	if sid := sessionOf(r); sid != "" {
		_ = db.DeleteSession(r.Context(), sid)
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true,
	})
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

// setSessionCookie 下发会话 cookie。
//
// HttpOnly:JS 读不到,XSS 偷不走会话。
// SameSite=Lax:防 CSRF,同时不影响正常的页面跳转。
// Secure 只在 https 下加 —— 本地开发走 http,加了浏览器会直接丢掉这个 cookie。
func setSessionCookie(w http.ResponseWriter, r *http.Request, sid string) {
	https := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		Secure:   https,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   30 * 24 * 3600,
	})
}

// handleTrial 试用账号:GET 查名额,POST 领一个。
//
// 【故意不套 withAuth】—— 来申请的人手里还没有 token,套上鉴权就成了死循环。
// 代价是这是全站唯一一个匿名可写的接口,所以限流必须在 store 层做死
// (每天封顶 + token 自带过期),不能指望调用方守规矩。
func handleTrial(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		used, total, err := db.TrialQuota(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"used": used, "total": total, "remaining": total - used, "hours": store.TrialHours,
		})

	case http.MethodPost:
		// 用户名只作试用标识(可空):前端填的用户名,服务端拿来给试用租户/ token 命名,
		// 不建可登录账号(见 store.CreateTrial)。解析失败也不拦,当没填处理。
		var body struct {
			Username string `json:"username"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		tok, exp, err := db.CreateTrial(r.Context(), body.Username)
		if err == store.ErrForbidden {
			// 429 而不是 403:名额用尽是"稍后再来",不是"你没权限"。
			// 前端据此显示"今日名额已发完,明天再来",而不是"被拒绝"。
			http.Error(w, "今日试用名额已发完", http.StatusTooManyRequests)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		used, total, _ := db.TrialQuota(r.Context())
		log.Printf("[trial] 发放试用账号「%s」,今日 %d/%d", body.Username, used, total)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"token": tok, "expiresAt": exp, "remaining": total - used,
		})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// firstLine 取脚本第一行做审计摘要。
//
// 不存整段:脚本可能几百行,而日志表是会长得最快的那张。
// 第一行通常就能认出"这是干什么的",要看全文去查当时的操作记录。
func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i] + " …"
	}
	if len(s) > 120 {
		s = s[:120] + "…"
	}
	return s
}
