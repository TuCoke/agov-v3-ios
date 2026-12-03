package apkctl

import (
	"errors"
	"net"
	"testing"
)

func TestRepliesRemainScopedAfterReconnect(t *testing.T) {
	first, remote1 := net.Pipe()
	defer first.Close()
	defer remote1.Close()
	second, remote2 := net.Pipe()
	defer second.Close()
	defer remote2.Close()
	old := registerWait(requestKey{first, 9})
	next := registerWait(requestKey{second, 9})
	failed := errors.New("old connection closed")
	failConnectionRequests(first, failed)
	if (<-old).err != failed {
		t.Fatal("lost disconnect")
	}
	deliverResponse(requestKey{first, 9}, response{status: 3})
	select {
	case <-next:
		t.Fatal("stale response reached new connection")
	default:
	}
	deliverResponse(requestKey{second, 9}, response{payload: []byte("ok")})
	if got := <-next; got.err != nil || string(got.payload) != "ok" {
		t.Fatal(got)
	}
}
