package hub

import "sort"

// OnlineDeviceIDs 仅供可信派发装配层轮转扫描，不作为跨租户查询接口公开。
func (h *Hub) OnlineDeviceIDs() []string {
	h.mu.RLock()
	ids := make([]string, 0, len(h.devices))
	for id := range h.devices {
		ids = append(ids, id)
	}
	h.mu.RUnlock()
	sort.Strings(ids)
	return ids
}
