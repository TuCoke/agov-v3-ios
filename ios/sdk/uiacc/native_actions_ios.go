//go:build ios && cgo

package uiacc

/*
#include "axcore.h"
#include <stdlib.h>
*/
import "C"

import (
	"strings"
	"unsafe"

	"gomaton.dev/sdk/internal/frameview"
	"gomaton.dev/sdk/internal/vdisplayhost"
)

// Match the current batch's stable native identity, rather than its row number
// or coordinates. Disappearing nodes cannot act through a stale Go snapshot.
func (n *UiObject) currentNative() *UiObject {
	if n == nil || n.nativeHandle == 0 || n.lease == nil || n.lease.released.Load() {
		return nil
	}
	if n.nativeSource != nil {
		current, ok := vdisplayhost.LookupNodeSource(n.displayId)
		if !ok || current != *n.nativeSource {
			return nil
		}
	}
	latest := n.lease.state.cache.Load()
	if latest == nil {
		return nil
	}
	for i := range *latest {
		candidate := (*latest)[i]
		if candidate.nativeHandle == n.nativeHandle && candidate.Bundle == n.Bundle {
			candidate.lease = n.lease
			return &candidate
		}
	}
	return nil
}

func (n *UiObject) nativeAction(op int, text string, start, end int) bool {
	if strings.IndexByte(text, 0) >= 0 || start < 0 || end < 0 || int64(start) > 2147483647 || int64(end) > 2147483647 {
		return false
	}
	if n.currentNative() == nil {
		return false
	}
	if op != 0 && op != 101 {
		defer frameview.Invalidate(n.displayId)
	}
	value := C.CString(text)
	defer C.free(unsafe.Pointer(value))
	// Native action code retains the selected AX element and has a separate
	// action lock. No coordinate retry follows a rejected or partial action.
	ok := C.AGUIAccAction(C.int(n.displayId), C.uint64_t(n.nativeHandle), C.int(op), value, C.int(start), C.int(end)) != 0
	if n.nativeSource != nil {
		current, valid := vdisplayhost.LookupNodeSource(n.displayId)
		if !valid || current != *n.nativeSource {
			return false
		}
	}
	return ok
}
