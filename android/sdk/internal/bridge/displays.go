//go:build android

package bridge

import (
	"strconv"
	"sync"
)

type Display struct {
	handle     int
	generation uint32
}

var scriptDisplays sync.Map

func RegisterDisplay(id, handle int, generation uint32) func() {
	d := &Display{handle, generation}
	scriptDisplays.Store(id, d)
	return func() { scriptDisplays.CompareAndDelete(id, d) }
}

func LookupDisplay(id int) *Display {
	d, _ := scriptDisplays.Load(id)
	if d == nil {
		return nil
	}
	return d.(*Display)
}

func (d *Display) Command(operation, args string) (string, bool) {
	if d == nil {
		return "", false
	}
	reply, _, ok := ExecAt("vdisplay."+operation+" "+strconv.Itoa(d.handle)+args, d.generation)
	return reply, ok
}

// IsCurrent fences direct JNI reads just like Command fences RPC handles.
func (d *Display) IsCurrent() bool {
	if d == nil {
		return false
	}
	mu.Lock()
	defer mu.Unlock()
	return d.generation != 0 && generation == d.generation && (conn != nil || localExchange != nil)
}
