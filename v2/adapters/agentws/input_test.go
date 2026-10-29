package hub

import "testing"

// TestRecordPointerTracksPressed 固定"按下指针"的记账规则。
//
// 这张表是补发抬起的唯一依据:按下没记上,会话断了就不会补发,设备会一直按着;
// 抬起没清掉,会话结束时又会重发一次无效抬起。所以先按下、再抬起、再重复抬起
// 三种情况都必须正确。
func TestRecordPointerTracksPressed(t *testing.T) {
	d := &Device{}
	if err := d.recordPointer(0); err != nil {
		t.Fatalf("按下失败: %v", err)
	}
	if len(d.pressed) != 1 {
		t.Fatalf("按下后指针表应有 1 项,实际 %d", len(d.pressed))
	}
	if err := d.recordPointer(2); err != nil {
		t.Fatalf("移动不应报错: %v", err)
	}
	if err := d.recordPointer(1); err != nil {
		t.Fatalf("抬起失败: %v", err)
	}
	if len(d.pressed) != 0 {
		t.Fatalf("抬起后指针表应为空,实际 %d", len(d.pressed))
	}
	// 重复抬起很常见(客户端重发、多页面同时操作),必须放行而不是报错。
	if err := d.recordPointer(1); err != nil {
		t.Fatalf("重复抬起不应报错: %v", err)
	}
	if err := d.recordPointer(9); err == nil {
		t.Fatal("非法阶段必须报错")
	}
}
