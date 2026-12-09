//go:build android

package core

import "sync"

var alertCallMu sync.Mutex
var alertStateMu sync.Mutex
var pendingAlert chan int

// Install callback state BEFORE showing the window, including immediate callbacks.
func waitForNativeAlert(show func()) int {
	alertCallMu.Lock()
	defer alertCallMu.Unlock()
	result := make(chan int, 1)
	alertStateMu.Lock()
	pendingAlert = result
	alertStateMu.Unlock()
	defer func() {
		alertStateMu.Lock()
		pendingAlert = nil
		alertStateMu.Unlock()
	}()
	show()
	return <-result
}

// Java dismisses each dialog once. Ignore duplicate callbacks without blocking
// the UI thread. Never close a shared callback channel while a sender may hold it.
func AlertCallback(i int) {
	alertStateMu.Lock()
	defer alertStateMu.Unlock()
	if pendingAlert != nil {
		select {
		case pendingAlert <- i:
		default:
		}
	}
}
