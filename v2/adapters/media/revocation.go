package webrtc

import pion "github.com/pion/webrtc/v4"

// RevokeDevice 拆除整条媒体流；关闭 PC 必须放在锁外，关闭回调可能再次进入网关。
func (g *Gateway) RevokeDevice(device string) {
	// 同 PruneUnauthorized:g.mu 只用于把流从 map 里摘掉,绝不在持有它时去拿 ds.mu。
	g.mu.Lock()
	ds := g.streams[device]
	if ds == nil {
		g.mu.Unlock()
		return
	}
	delete(g.streams, device)
	g.mu.Unlock()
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
	// 【锁纪律:g.mu 绝不嵌套 ds.mu】。
	//
	// 原来这里持着 g.mu 逐个去拿 ds.mu。只要有任意一条路径是反过来的
	// (先持有某个 ds.mu,再需要 g.mu),两边就永久互等 —— 线上就是这么整个媒体网关卡死的:
	// 所有 subscribe 停在 getOrMakeStream 等 g.mu,而本函数持着 g.mu 等 ds.mu,
	// 表现是"点开设备永远没画面,只有重启服务才恢复"(协程栈抓到的现场)。
	// 现在 g.mu 只在拷快照时持有,拿 ds.mu 一律在锁外。
	type entry struct {
		id string
		ds *deviceStream
	}
	g.mu.Lock()
	list := make([]entry, 0, len(g.streams))
	for id, ds := range g.streams {
		list = append(list, entry{id, ds})
	}
	g.mu.Unlock()
	for _, e := range list {
		e.ds.mu.Lock()
		for v := range e.ds.subs {
			pending = append(pending, pair{e.id, v})
		}
		e.ds.mu.Unlock()
	}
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
