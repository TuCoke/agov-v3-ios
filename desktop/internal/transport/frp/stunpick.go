// Package frp: 打洞 STUN 自动选优。
// frp 的 XTCP 打洞要求 STUN 服务器返回 OTHER-ADDRESS / CHANGED-ADDRESS 属性
// （nathole.Prepare 需要至少 2 个地址），国内公共 STUN（miwifi/bilibili/douyu/hitv 等）
// 虽然延迟只有 16~26ms，但都不带这个属性，frp 会直接报 "discover error: not enough addresses"。
// 因此这里只使用"已验证支持 OTHER-ADDRESS"的公共 STUN，并在启动时并发探测选延迟最低的，
// 单个服务器被墙/挂掉时可以自动切换。
package frp

import (
	"crypto/rand"
	"encoding/binary"
	"log"
	"net"
	"sync"
	"time"
)

// stunDefault 是 frp 官方默认值，作为兜底。
const stunDefault = "stun.easyvoip.com:3478"

// stunCandidates 是实测支持 OTHER-ADDRESS/CHANGED-ADDRESS 的公共 STUN 列表。
var stunCandidates = []string{
	"stun.voip.aebc.com:3478",
	"stun.internetcalls.com:3478",
	"stun.easyvoip.com:3478",
	"stun.voipzoom.com:3478",
	"stun.t-online.de:3478",
	"stun.voipbuster.com:3478",
	"stun.voipwise.com:3478",
}

const stunPickTTL = 10 * time.Minute

var (
	stunPickMu   sync.Mutex
	stunPicked   string
	stunPickedAt time.Time
)

// PickBestSTUN 并发探测候选 STUN，返回"带 OTHER-ADDRESS 且延迟最低"的服务器地址。
// 结果缓存 10 分钟；全部不可用时回退 frp 默认 stun.easyvoip.com。
func PickBestSTUN() string {
	stunPickMu.Lock()
	defer stunPickMu.Unlock()
	if stunPicked != "" && time.Since(stunPickedAt) < stunPickTTL {
		return stunPicked
	}

	type probeResult struct {
		server string
		rtt    time.Duration
		ok     bool
	}
	ch := make(chan probeResult, len(stunCandidates))
	for _, server := range stunCandidates {
		go func(s string) {
			rtt, ok := probeSTUN(s, 1200*time.Millisecond)
			ch <- probeResult{server: s, rtt: rtt, ok: ok}
		}(server)
	}

	best := ""
	var bestRTT time.Duration
	for i := 0; i < len(stunCandidates); i++ {
		r := <-ch
		if !r.ok {
			continue
		}
		if best == "" || r.rtt < bestRTT {
			best, bestRTT = r.server, r.rtt
		}
	}
	if best == "" {
		best = stunDefault
		log.Printf("[stun] 所有候选 STUN 均不可用，回退默认 %s", best)
	} else {
		log.Printf("[stun] 选中最优 STUN：%s (rtt=%dms)", best, bestRTT.Milliseconds())
	}
	stunPicked, stunPickedAt = best, time.Now()
	return best
}

// probeSTUN 发送 STUN Binding Request，校验响应中是否含 OTHER-ADDRESS(0x802C)/CHANGED-ADDRESS(0x0005)。
func probeSTUN(server string, timeout time.Duration) (time.Duration, bool) {
	addr, err := net.ResolveUDPAddr("udp4", server)
	if err != nil {
		return 0, false
	}
	conn, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		return 0, false
	}
	defer conn.Close()

	req := make([]byte, 20)
	binary.BigEndian.PutUint16(req[0:2], 0x0001) // Binding Request
	binary.BigEndian.PutUint32(req[4:8], 0x2112A442)
	var tid [12]byte
	if _, err := rand.Read(tid[:]); err != nil {
		return 0, false
	}
	copy(req[8:20], tid[:])

	_ = conn.SetDeadline(time.Now().Add(timeout))
	start := time.Now()
	if _, err := conn.Write(req); err != nil {
		return 0, false
	}
	buf := make([]byte, 1500)
	n, err := conn.Read(buf)
	if err != nil || n < 20 {
		return 0, false
	}
	rtt := time.Since(start)
	if binary.BigEndian.Uint16(buf[0:2]) != 0x0101 { // Binding Success Response
		return 0, false
	}
	off := 20
	for off+4 <= n {
		atype := binary.BigEndian.Uint16(buf[off : off+2])
		alen := int(binary.BigEndian.Uint16(buf[off+2 : off+4]))
		if atype == 0x802C || atype == 0x0005 {
			return rtt, true
		}
		if alen == 0 {
			break
		}
		off += 4 + alen
	}
	return rtt, false
}
