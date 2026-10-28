// token —— token 管理:生成、吊销、查看。
//
// token 明文【只在生成时打印一次】,库里只存 sha256。忘了就吊销旧的、重发一张,
// 而不是"找回"—— 找得回来就说明我们存了明文,那是这套设计要避免的第一件事。
//
// 用法:
//
//	token -db ./data/autogov.db -list                       列出租户和 token
//	token -db ./data/autogov.db -new -tenant t_default      给现有租户发卡
//	token -db ./data/autogov.db -new -tenant t_b -name "B号" 新建租户并发卡
//	token -db ./data/autogov.db -new -tenant t_x -days 30   30 天后过期
//	token -db ./data/autogov.db -revoke <token 明文>           吊销
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"autogov1/v2/adapters/persistence/sqlstore"
	"autogov1/v2/core/identity/access"
)

func main() {
	dbPath := flag.String("db", "./data/autogov.db", "数据库文件路径")
	list := flag.Bool("list", false, "列出租户及其 token")
	newToken := flag.Bool("new", false, "生成一张新 token")
	tenant := flag.String("tenant", "", "租户 id(配合 -new;不存在则新建)")
	name := flag.String("name", "", "新建租户时的名称(默认同 id)")
	label := flag.String("label", "", "token 备注,如「我的手机」")
	days := flag.Int("days", 0, "有效期天数,0=永久")
	maxDev := flag.Int("devices", store.Unlimited, "这张卡最多能激活几台设备(999=不限)")
	// 指定明文:自用环境里想要一张【固定的、记得住的】卡,省得每次去翻。
	//
	// 【代价要认清】:随机 token 是 128 bit 熵、穷举不可行;自己起的短串
	// (xx123code 这类)基本等于弱口令,公网上被撞开只是时间问题。
	// 所以它只适合自己可控的环境;对外发的卡一律让它随机生成。
	value := flag.String("value", "", "指定 token 明文(留空=随机生成);固定卡密只适合自用环境")
	revoke := flag.String("revoke", "", "吊销这个 token(填明文)")
	// 账号是用户名+密码,不收邮箱手机,所以【没有自助找回】——
	// 管理员在服务器上重置是唯一的补救途径,这个口子必须留。
	resetUser := flag.String("reset", "", "重置这个账号的密码")
	newPass := flag.String("password", "", "配合 -reset:新密码(至少 6 位)")
	users := flag.Bool("users", false, "列出所有账号")
	// 角色只能在命令行改到这个程度,是【故意的】:
	// 界面上改角色要先有 member:manage,而这条路是给"界面进不去了"准备的
	// (唯一的管理员被误降级、或者老库里的账号没有角色)。
	setRole := flag.String("role", "", "改这个账号的角色,配合 -as")
	roleCode := flag.String("as", "", "角色代码:tenant_owner | tenant_operator | tenant_viewer")
	// 平台管理员跨租户,【界面上不给开关】—— 能点出来的权限迟早会被点。
	platAdmin := flag.String("platform-admin", "", "把这个账号设为平台管理员(跨租户)")
	platOff := flag.Bool("off", false, "配合 -platform-admin:取消而不是授予")
	flag.Parse()

	db, err := store.Open(*dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "打开数据库失败:", err)
		os.Exit(1)
	}
	defer db.Close()
	ctx := context.Background()

	switch {
	case *users:
		us, err := db.ListUsers(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if len(us) == 0 {
			fmt.Println("还没有账号。启动服务端会自动给首个租户创建 admin 并打印密码。")
			return
		}
		for _, u := range us {
			last := "从未登录"
			if u.LastLoginAt > 0 {
				last = time.Unix(u.LastLoginAt, 0).Format("2006-01-02 15:04")
			}
			// 角色要一起列出来:排查"登进去什么都看不到"时,
			// 第一个要确认的就是这个人到底有没有角色。
			role := "(没有角色)"
			if id, err := db.IdentityByUsername(ctx, u.Username); err == nil && id.Role != "" {
				role = string(id.Role)
				if id.PlatformAdmin {
					role += " +平台管理员"
				}
			}
			fmt.Printf("账号 %-16s 租户 %-14s 角色 %-22s [%s]  最近登录:%s\n",
				u.Username, u.TenantID, role, u.Status, last)
		}

	case *setRole != "":
		role := perm.Role(*roleCode)
		if _, ok := perm.Matrix[role]; !ok {
			fmt.Fprintf(os.Stderr, "用 -as 指定角色,只能是:%s | %s | %s\n",
				perm.RoleOwner, perm.RoleOperator, perm.RoleViewer)
			os.Exit(1)
		}
		u, err := db.UserByUsername(ctx, *setRole)
		if err != nil {
			fmt.Fprintf(os.Stderr, "没有这个账号: %s(用 -users 看看都有谁)\n", *setRole)
			os.Exit(1)
		}
		if err := db.AssignRole(ctx, u.ID, role); err != nil {
			fmt.Fprintln(os.Stderr, "改角色失败:", err)
			os.Exit(1)
		}
		fmt.Printf("已把 %s 设为 %s(%s)。\n", *setRole, perm.RoleName[role], role)
		fmt.Println("已登录的会话要重新登录才生效 —— 身份是在登录时装配的。")

	case *platAdmin != "":
		if err := db.SetPlatformAdmin(ctx, *platAdmin, !*platOff); err != nil {
			fmt.Fprintln(os.Stderr, "设置失败:", err)
			os.Exit(1)
		}
		if *platOff {
			fmt.Printf("已取消 %s 的平台管理员。\n", *platAdmin)
		} else {
			fmt.Printf("已把 %s 设为平台管理员 —— 他能看到并操作【所有租户】的设备。\n", *platAdmin)
		}
		fmt.Println("已登录的会话要重新登录才生效。")

	case *resetUser != "":
		if *newPass == "" {
			fmt.Fprintln(os.Stderr, "请用 -password 指定新密码(至少 6 位)")
			os.Exit(1)
		}
		us, err := db.ListUsers(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var uid string
		for _, u := range us {
			if u.Username == *resetUser {
				uid = u.ID
				break
			}
		}
		if uid == "" {
			fmt.Fprintf(os.Stderr, "没有这个账号: %s(用 -users 看看都有谁)\n", *resetUser)
			os.Exit(1)
		}
		if err := db.ChangePassword(ctx, uid, *newPass); err != nil {
			fmt.Fprintln(os.Stderr, "重置失败:", err)
			os.Exit(1)
		}
		fmt.Printf("已重置 %s 的密码。\n", *resetUser)
		// ChangePassword 会顺手踢掉该账号所有会话 —— 重置密码的常见动机就是
		// "怀疑被别人登了",不踢的话对方那条会话还能继续用 30 天。
		fmt.Println("该账号已登录的会话全部失效,需要重新登录。")

	case *revoke != "":
		if err := db.RevokeToken(ctx, *revoke); err != nil {
			fmt.Fprintln(os.Stderr, "吊销失败:", err)
			os.Exit(1)
		}
		fmt.Println("已吊销。该租户的数据不受影响 —— 再发一个新 token 即可继续用。")

	case *newToken:
		if *tenant == "" {
			fmt.Fprintln(os.Stderr, "请用 -tenant 指定租户 id")
			os.Exit(1)
		}
		// 租户不存在就顺手建一个:发 token 和建租户本来就是同一件事的两面
		if !hasTenant(ctx, db, *tenant) {
			n := *name
			if n == "" {
				n = *tenant
			}
			if _, err := db.CreateTenant(ctx, *tenant, n); err != nil {
				fmt.Fprintln(os.Stderr, "建租户失败:", err)
				os.Exit(1)
			}
			fmt.Printf("已新建租户 %s(%s)\n", *tenant, n)
		}
		card := *value
		if card == "" {
			var err error
			if card, err = store.NewToken(); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else if len(card) < 6 {
			fmt.Fprintln(os.Stderr, "自定义 token 至少 6 位")
			os.Exit(1)
		}
		var exp int64
		if *days > 0 {
			exp = time.Now().AddDate(0, 0, *days).Unix()
		}
		if err := db.AddTokenWithQuota(ctx, *tenant, card, *label, exp, *maxDev); err != nil {
			// 同一个明文再发一次会撞主键(key_hash 是主键)。这不是故障,
			// 而是"这张卡已经有了" —— 说清楚,别让人以为是别的问题。
			if strings.Contains(err.Error(), "UNIQUE") || strings.Contains(err.Error(), "PRIMARY") {
				fmt.Fprintln(os.Stderr, "这张 token 已经存在了(同一个明文只能发一次)。")
				fmt.Fprintln(os.Stderr, "要改额度就先 -revoke 再重发,或者换一个明文。")
				os.Exit(1)
			}
			fmt.Fprintln(os.Stderr, "发 token 失败:", err)
			os.Exit(1)
		}
		fmt.Println()
		fmt.Println("  token:", card)
		fmt.Println()
		fmt.Println("  ↑ 只显示这一次,库里只存哈希。请立刻保存。")
		fmt.Println("  控制台【设置 → token】填它;手机端 agent 用 -token 传它。")

	case *list:
		ts, err := db.ListTenants(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if len(ts) == 0 {
			fmt.Println("还没有租户。启动服务端会自动创建首个租户并打印 token。")
			return
		}
		for _, t := range ts {
			fmt.Printf("租户 %s  %s  [%s]\n", t.ID, t.Name, t.Status)
			cards, err := db.ListTokens(ctx, t.ID)
			if err != nil {
				fmt.Fprintln(os.Stderr, "  读 token 失败:", err)
				continue
			}
			for _, c := range cards {
				used := "从未使用"
				if c.LastUsedAt > 0 {
					used = time.Unix(c.LastUsedAt, 0).Format("2006-01-02 15:04")
				}
				exp := "永久"
				if c.ExpiresAt > 0 {
					exp = time.Unix(c.ExpiresAt, 0).Format("2006-01-02")
				}
				// 名额要显示出来:卖出去的是"N 台设备的接入权",
				// 运营最常问的就是"这张卡还能再装几台"。
				quota := "不限"
				if !store.IsUnlimited(c.MaxDevices) {
					quota = fmt.Sprintf("%d/%d", c.UsedSlots, c.MaxDevices)
				}
				fmt.Printf("  · [%s] %-12s 设备:%-7s 到期:%s  最近使用:%s\n",
					c.Status, c.Label, quota, exp, used)
			}
		}

	default:
		flag.Usage()
	}
}

func hasTenant(ctx context.Context, db *store.DB, id string) bool {
	ts, err := db.ListTenants(ctx)
	if err != nil {
		return false
	}
	for _, t := range ts {
		if t.ID == id {
			return true
		}
	}
	return false
}
