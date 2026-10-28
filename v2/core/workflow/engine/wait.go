package flows

import (
	hub "autogov1/v2/core/devices"
	"autogov1/v2/core/operation"
	"context"
	"errors"
	"time"
)

// 等【条件】而不是等【时间】。
//
// 原来的做法是"等 3 秒 → 查一次控件 → 查不到就靠外层重试"。这在两头都不对:
//   - 快机上白等,一条流程 40 步能白白多花半分钟
//   - 慢机(低配机、后台压力大、冷启动)上 3 秒根本不够,而重试间隔只有 1s/2s,
//     加起来撑不过 6 秒 —— 页面还在转圈,流程就判失败了
//
// 成熟 UI 自动化(Selenium WebDriverWait / Appium 显式等待)一律是轮询条件:
// 满足就立刻往下走,不满足就等到超时。快机更快,慢机更稳,这不是取舍。

// waitTimeout 轮询等待的默认上限。
//
// 取 15 秒是照着实测来的:小米 A14 冷启小红书到控件树可用约 5~7 秒,
// 低配机按两倍留余量。再长就没意义了 —— 那种情况多半是页面根本没到,
// 继续等只会把失败推迟,不如早点报错让重试从头来过(重试会重新拉起页面)。
const waitTimeout = 15 * time.Second

// pollInterval 轮询间隔。
//
// 每次轮询要拉一次控件树(几十到几百个节点),太密会给设备和链路添压;
// 400ms 在"响应够快"和"不打扰设备"之间,人眼也感知不到这点延迟。
const pollInterval = 400 * time.Millisecond

// waitFor 轮询 fn 直到它返回 nil 或超时。
//
// 返回的是【最后一次】的错误,不是笼统的"超时" —— 排查时要看见的是
// "未找到控件 [text=下一步](共 216 个控件)"这种具体原因,
// 而不是一句"等待超时"让人再去猜到底在等什么。
func waitFor(timeout time.Duration, fn func() error) error {
	return waitForContext(context.Background(), timeout, fn)
}

func waitForContext(ctx context.Context, timeout time.Duration, fn func() error) error {
	if timeout <= 0 {
		timeout = waitTimeout
	}
	deadline := time.Now().Add(timeout)
	var last error
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		last = fn()
		if last == nil {
			return nil
		}
		if errors.Is(last, hub.ErrExecutionUnknown) || errors.Is(last, operation.ErrDenied) {
			return last
		}
		if time.Now().After(deadline) {
			return last
		}
		timer := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// optionalTimeout 可选步骤的等待上限。
//
// 可选步骤是个两难:它等的东西【可能出现也可能不出现】。
//   - 等太久:大多数时候是在等一个不存在的弹窗,纯浪费。真机实测过 25 秒 ×
//     3 次重试的版本,一条流程从 100 秒涨到 190 秒,多出来的全花在这上面。
//   - 等太短:慢机上弹窗晚渲染几秒就漏了,而漏掉权限框/草稿提示的后果是
//     它一直挡着,后面每一步都点不到 —— 整条流程崩掉,还看不出根因在这里。
//
// 取 6 秒:比普通步骤(15s)短得多,又足够覆盖低配机上弹窗延迟渲染的情况。
// 弹窗不像整页那样要拉数据,基本是随页面一起出来的,超过几秒还没有,
// 多半就是真的没有。配合下面的一次重试,总上限约 12 秒 —— 可以接受的保险费。
const optionalTimeout = 6 * time.Second

// optionalTries 可选步骤的尝试次数(含首次)。
//
// 保留一次重试而不是干脆不重试:弹窗有时会被前一个动作的动画盖住,
// 或者在页面二次渲染时才挂上来 —— 隔几秒再看一眼,成本很低,
// 而漏判的代价是整条流程被一个弹窗堵死。
const optionalTries = 2

// stepTimeout 取一步的等待上限。
//
// 优先级:步骤自己写的「等待」> 可选步骤的短超时 > 默认值。
// 显式写了就听它的 —— 可选步骤里也有真需要久等的(比如偶发的加载页)。
func stepTimeout(s Step) time.Duration {
	if s.Wait > 0 {
		return time.Duration(s.Wait * float64(time.Second))
	}
	if s.Opt {
		return optionalTimeout
	}
	return waitTimeout
}
