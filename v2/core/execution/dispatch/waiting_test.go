package dispatch

import (
	"testing"

	"autogov1/v2/core/execution"
)

// 只有让位于恢复等待时才能轮转；普通额度不足不能打乱同设备提交顺序。
func TestDeferredClaimKeepsOrderExceptWaitingReservation(t *testing.T) {
	for _, reserved := range []bool{false, true} {
		q := NewQueue(nil)
		first := &Item{ID: "first", DeviceID: "phone", tenantID: "tenant", State: Working}
		later := &Item{ID: "later", DeviceID: "phone", tenantID: "tenant", State: Waiting}
		q.pending["phone"] = []*Item{later}
		q.running["phone"] = true
		q.executing = 1
		q.perTenant["tenant"] = 1
		err := execution.ErrDispatchBusy
		if reserved {
			err = execution.ErrWorkflowReserved
		}
		q.deferUnclaimed(first, err)
		want := first
		if reserved {
			want = later
		}
		if q.pending["phone"][0] != want {
			t.Fatalf("恢复优先与普通顺序混淆: reserved=%v", reserved)
		}
	}
}
