package flows

import (
	"fmt"
	"testing"
	"time"
)

// 条件一满足就走,不能傻等满超时 —— 一条流程 40 步,每步多等几秒就是几分钟。
// "换成等待"的收益一半在这里:快机应该比原来的固定等待更快,而不是更慢。
func TestWaitForReturnsImmediatelyWhenReady(t *testing.T) {
	start := time.Now()
	err := waitFor(5*time.Second, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if el := time.Since(start); el > 100*time.Millisecond {
		t.Errorf("条件已满足却等了 %v —— 快机上会被白白拖慢", el)
	}
}

// 慢机的典型情形:页面过几百毫秒才渲染好。这种"慢半拍"必须能等到,
// 原来查一次就判失败的做法,在低配机上就是稳定失败。
func TestWaitForSucceedsAfterDelay(t *testing.T) {
	n := 0
	start := time.Now()
	err := waitFor(5*time.Second, func() error {
		n++
		if n < 3 { // 前两次还没好
			return fmt.Errorf("控件还没出现")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("等几轮就该成功,却失败了: %v", err)
	}
	if n != 3 {
		t.Errorf("应轮询 3 次,实际 %d", n)
	}
	if el := time.Since(start); el > 3*time.Second {
		t.Errorf("轮询太慢: %v", el)
	}
}

// 超时后返回的必须是【最后一次的真实错误】,不是笼统的"超时"。
// 排查时要看见"未找到控件 [text=下一步](共 216 个控件)",
// 而不是一句"等待超时"让人再去猜在等什么。
func TestWaitForKeepsLastError(t *testing.T) {
	want := "未找到控件 [text=\"下一步\"](共 216 个控件)"
	err := waitFor(600*time.Millisecond, func() error { return fmt.Errorf("%s", want) })
	if err == nil {
		t.Fatal("超时应返回错误")
	}
	if err.Error() != want {
		t.Errorf("应保留最后一次的具体原因,实际 %q", err)
	}
}

// 超时不能无限拖:真失败要及时暴露,否则一步卡住整条流程陪着等。
func TestWaitForRespectsTimeout(t *testing.T) {
	start := time.Now()
	_ = waitFor(700*time.Millisecond, func() error { return fmt.Errorf("永远不好") })
	el := time.Since(start)
	if el > 2*time.Second {
		t.Errorf("超时 700ms 却等了 %v", el)
	}
	if el < 500*time.Millisecond {
		t.Errorf("还没到超时就放弃了(%v),慢机上会误杀", el)
	}
}

// 单步可以放宽等待时间:个别步骤天然更慢(冷启后的首个控件、图片处理页),
// 给它们单独加时,好过把全局值调大 —— 全局调大会让每个真失败都多拖十几秒。
func TestStepTimeoutOverride(t *testing.T) {
	if got := stepTimeout(Step{}); got != waitTimeout {
		t.Errorf("没写「等待」时应使用默认值,实际 %v", got)
	}
	if got := stepTimeout(Step{Wait: 30}); got != 30*time.Second {
		t.Errorf("单步应能覆盖等待上限,实际 %v", got)
	}
	if got := stepTimeout(Step{Wait: 1.5}); got != 1500*time.Millisecond {
		t.Errorf("应支持小数秒,实际 %v", got)
	}
}

// 可选步骤等的多半是【压根不会出现】的东西(权限弹窗只在首次有、
// 草稿提示只在上次没发完时有)。拿默认 15 秒去等它们,等于每跑一条流程
// 就为几个不存在的弹窗白花几十秒 —— 真机实测:一条流程从 100 秒涨到 190 秒。
func TestOptionalStepWaitsBriefly(t *testing.T) {
	if got := stepTimeout(Step{Opt: true}); got != optionalTimeout {
		t.Errorf("可选步骤应用短超时 %v,实际 %v", optionalTimeout, got)
	}
	if optionalTimeout >= waitTimeout {
		t.Error("可选步骤的超时必须明显短于默认值,否则等于没优化")
	}
	// 显式写了「等待」就听它的:可选步骤里也有真需要久等的
	if got := stepTimeout(Step{Opt: true, Wait: 20}); got != 20*time.Second {
		t.Errorf("显式指定的等待应优先于可选短超时,实际 %v", got)
	}
	// 但仍要留出足够时间:慢机上弹窗晚几秒渲染是常事,
	// 漏掉权限框/草稿提示的后果是它一直挡着,后面每步都点不到
	if optionalTimeout < 5*time.Second {
		t.Error("可选步骤的超时不能压得太短,否则慢机上会漏掉真会出现的弹窗")
	}
	if optionalTries < 2 {
		t.Error("可选步骤至少要重试一次:弹窗可能被动画盖住或二次渲染才挂上来")
	}
}
