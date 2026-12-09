package vdisplayhost

import (
	"errors"
	"fmt"
)

func prepareEncoderTarget(id int, lookup func() (virtualCaptureTarget, bool), prepare func(int, uint64, int, int) int) (int, error) {
	t, ok := lookup()
	if !ok {
		return -1, errors.New("encoder source unavailable")
	}
	local := t.Scale == 1 && t.Generation != 0 && t.ContextSource == "" && t.ContextID == uint32(id) && t.SceneID == fmt.Sprint(id)
	if id <= 0 || t.DisplayID != id || t.ContextID == 0 || t.SceneID == "" || t.ConnectionEpoch == 0 || t.Generation == 0 || t.Width <= 0 || t.Height <= 0 || t.Width > 8192 || t.Height > 8192 || t.Width*t.Height > 33554432 {
		return -2, errors.New("invalid encoder source")
	}
	if t.Scale != 2 && t.Scale != 3 && !local {
		return -1, errors.New("unsupported encoder source scale")
	}
	if s := prepare(id, t.Generation, t.Width, t.Height); s != 0 {
		return s, fmt.Errorf("native encoder preparation status %d", s)
	}
	if after, valid := lookup(); !valid || after != t {
		return -5, errors.New("encoder source changed during preparation")
	}
	return 0, nil
}
