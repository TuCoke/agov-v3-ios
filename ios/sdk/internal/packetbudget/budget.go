// Package packetbudget bounds queued plus currently written encoded bytes.
package packetbudget

import "sync/atomic"

type Budget struct {
	limit int64
	used  atomic.Int64
}

func New(limit int64) *Budget { return &Budget{limit: limit} }
func (b *Budget) Acquire(n int) bool {
	if n <= 0 || int64(n) > b.limit {
		return false
	}
	for {
		u := b.used.Load()
		if int64(n) > b.limit-u {
			return false
		}
		if b.used.CompareAndSwap(u, u+int64(n)) {
			return true
		}
	}
}
func (b *Budget) Release(n int) { b.used.Add(-int64(n)) }
func (b *Budget) Used() int64   { return b.used.Load() }
