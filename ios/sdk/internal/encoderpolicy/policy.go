// Package encoderpolicy contains the bounded live-encoder recovery policy.
package encoderpolicy

import "time"

type Action int

const (
	Encode Action = iota
	Skip
	Recover
	Fail
)

type Policy struct {
	last    time.Time
	stable  time.Time
	output  uint64
	retries int
}

func (p *Policy) Step(now time.Time, output uint64, pending int) Action {
	if p.last.IsZero() {
		p.last = now
		p.output = output
	}
	if output != p.output {
		p.output = output
		p.last = now
		if p.stable.IsZero() {
			p.stable = now
		}
		if now.Sub(p.stable) >= 10*time.Second {
			p.retries = 0
		}
	}
	if now.Sub(p.last) >= 2*time.Second {
		if p.retries >= 3 {
			return Fail
		}
		p.retries++
		p.last = now
		p.stable = time.Time{}
		return Recover
	}
	if pending >= 4 {
		return Skip
	}
	return Encode
}
