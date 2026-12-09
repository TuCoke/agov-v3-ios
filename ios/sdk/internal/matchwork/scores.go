// Package matchwork manages scratch storage that never escapes a matching call.
package matchwork

// ScorePool retains at most one bounded result matrix. Simultaneous callers
// receive exclusive storage; an occupied cache never blocks native work.
type ScorePool struct {
	available chan []float32
	limit     int
}

func NewScorePool(maxElements int) *ScorePool {
	return &ScorePool{available: make(chan []float32, 1), limit: max(0, maxElements)}
}

// Get returns zeroed scratch values, preserving make([]float32,n) semantics.
// Oversized requests neither consume nor populate the reusable cache.
func (p *ScorePool) Get(n int) []float32 {
	if n <= 0 {
		return nil
	}
	if n <= p.limit {
		select {
		case b := <-p.available:
			if cap(b) >= n {
				b = b[:n]
				clear(b)
				return b
			}
		default:
		}
	}
	return make([]float32, n)
}

// Put transfers ownership back after all native workers and result readers
// finish. The caller must not retain or access the slice after this call.
func (p *ScorePool) Put(b []float32) {
	if len(b) == 0 || cap(b) > p.limit {
		return
	}
	select {
	case p.available <- b:
	default:
	}
}
