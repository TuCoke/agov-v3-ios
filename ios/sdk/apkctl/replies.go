package apkctl

import (
	"net"
	"sync"
)

var (
	pendingMu sync.Mutex
	pending   = make(map[requestKey]chan response)
)

type requestKey struct {
	connection net.Conn
	id         uint32
}

type response struct {
	status  int32
	payload []byte
	err     error
}

func registerWait(msgID requestKey) chan response {
	ch := make(chan response, 1)
	pendingMu.Lock()
	pending[msgID] = ch
	pendingMu.Unlock()
	return ch
}

func unregisterWait(msgID requestKey, ch chan response) {
	pendingMu.Lock()
	if pending[msgID] == ch {
		delete(pending, msgID)
	}
	pendingMu.Unlock()
}

func deliverResponse(msgID requestKey, resp response) {
	pendingMu.Lock()
	ch, ok := pending[msgID]
	if ok {
		delete(pending, msgID)
	}
	pendingMu.Unlock()
	if ok {
		select {
		case ch <- resp:
		default:
		}
		close(ch)
	}
}

func failConnectionRequests(c net.Conn, err error) {
	pendingMu.Lock()
	var current []chan response
	for key, ch := range pending {
		if key.connection == c {
			delete(pending, key)
			current = append(current, ch)
		}
	}
	pendingMu.Unlock()

	for _, ch := range current {
		select {
		case ch <- response{err: err}:
		default:
		}
		close(ch)
	}
}
