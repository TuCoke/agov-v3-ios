// 手机端打洞 STUN 自动选优（与桌面端同一策略）。
// frp 的 XTCP 打洞要求 STUN 响应带 OTHER-ADDRESS/CHANGED-ADDRESS，国内公共 STUN 都不支持，
// 因此使用"已验证支持该属性"的公共 STUN 列表，并选延迟最低的一个；结果缓存 10 分钟。
package main

import (
	"crypto/rand"
	"encoding/binary"
	"log"
	"net"
	"sync"
	"time"
)

const stunDefaultServer = "stun.easyvoip.com:3478"

var stunCandidates = []string{
	"stun.voip.aebc.com:3478",
	"stun.internetcalls.com:3478",
	"stun.easyvoip.com:3478",
	"stun.voipzoom.com:3478",
	"stun.t-online.de:3478",
	"stun.voipbuster.com:3478",
	"stun.voipwise.com:3478",
}

const stunPickTTLA = 10 * time.Minute

var (
	stunPickMuA   sync.Mutex
	stunPickedA   string
	stunPickedAtA time.Time
)

// pickBestSTUN 返回当前最优 STUN 服务器地址（带 OTHER-ADDRESS 且延迟最低）。
func pickBestSTUN() string {
	stunPickMuA.Lock()
	defer stunPickMuA.Unlock()
	if stunPickedA != "" && time.Since(stunPickedAtA) < stunPickTTLA {
		return stunPickedA
	}
	type probeResult struct {
		server string
		rtt    time.Duration
		ok     bool
	}
	ch := make(chan probeResult, len(stunCandidates))
	for _, server := range stunCandidates {
		go func(s string) {
			rtt, ok := probeSTUNAndroid(s, 1200*time.Millisecond)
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
		best = stunDefaultServer
		log.Printf("[stun] 所有候选 STUN 均不可用，回退默认 %s", best)
	} else {
		log.Printf("[stun] 选中最优 STUN：%s (rtt=%dms)", best, bestRTT.Milliseconds())
	}
	stunPickedA, stunPickedAtA = best, time.Now()
	return best
}

func probeSTUNAndroid(server string, timeout time.Duration) (time.Duration, bool) {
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
	binary.BigEndian.PutUint16(req[0:2], 0x0001)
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
	if binary.BigEndian.Uint16(buf[0:2]) != 0x0101 {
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
