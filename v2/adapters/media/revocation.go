package webrtc

import pion "github.com/pion/webrtc/v4"

// RevokeDevice 拆除整条媒体流；关闭 PC 必须放在锁外，关闭回调可能再次进入网关。
func (g *Gateway) RevokeDevice(device string) {
	g.mu.Lock()
	ds := g.streams[device]
	if ds == nil {
		g.mu.Unlock()
		return
	}
	delete(g.streams, device)
	ds.mu.Lock()
	ds.retired = true
	pcs := make([]*pion.PeerConnection, 0, len(ds.subs)+1)
	if ds.pubPC != nil {
		pcs = append(pcs, ds.pubPC)
		ds.pubPC = nil
	}
	for v, s := range ds.subs {
		pcs = append(pcs, s.pc)
		delete(ds.subs, v)
	}
	ds.mu.Unlock()
	g.mu.Unlock()
	for _, pc := range pcs {
		_ = pc.Close()
	}
}

// PruneUnauthorized 周期撤销已有观看会话，不能只在首次订阅时检查租户和分组。
func (g *Gateway) PruneUnauthorized() {
	type pair struct {
		device string
		viewer Viewer
	}
	var pending []pair
	g.mu.Lock()
	for id, ds := range g.streams {
		ds.mu.Lock()
		for v := range ds.subs {
			pending = append(pending, pair{id, v})
		}
		ds.mu.Unlock()
	}
	g.mu.Unlock()
	// 权限解析可能访问数据库，不在媒体锁内调用。
	for _, p := range pending {
		if !g.bridge.VisibleTo(p.viewer, p.device) {
			g.Unsubscribe(p.viewer, p.device)
		}
	}
}

// DetachPublisher 在设备连接更替时停掉旧媒体源，同租户的合法观众可以等待新源。
func (g *Gateway) DetachPublisher(device string) {
	ds := g.findStream(device)
	if ds == nil {
		return
	}
	ds.mu.Lock()
	pc := ds.pubPC
	ds.pubPC = nil
	ds.mu.Unlock()
	if pc != nil {
		_ = pc.Close()
	}
}
