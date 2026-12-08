// Package axpoll contains the private AX polling and recovery policy.
package axpoll

import "time"

// Successful snapshots preserve the existing 10Hz cadence. Consecutive errors
// back off across the recovery cooldown instead of repeatedly invoking AX.
func Delay(failures int) time.Duration {
	if failures <= 0 {
		return 100 * time.Millisecond
	}
	if failures >= 5 {
		return 2 * time.Second
	}
	return (100 * time.Millisecond) << failures
}
