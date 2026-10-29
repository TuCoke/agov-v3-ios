package dispatch

// finishWaiting 处理已经由仓库原子挂起的任务，不再写终态或释放已转交的租约。
func (q *Queue) finishWaiting(it *Item) {
	q.mu.Lock()
	it.State = Suspended
	it.Err = ""
	it.Ended = 0
	delete(q.running, it.DeviceID)
	q.executing--
	q.perTenant[it.tenantID]--
	if q.perTenant[it.tenantID] == 0 {
		delete(q.perTenant, it.tenantID)
	}
	q.mu.Unlock()
	q.changed()
	q.kickPending()
}
