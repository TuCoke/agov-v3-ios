package vdisplay

import (
	"context"

	"embed"
)

//go:embed native/libimgui.so native/libpreview.so native/helper.dex
var previewLibraries embed.FS

type standalonePreview struct{ cancel context.CancelFunc }

// The optional MIUI input worker loads only the SDK dex, copied and verified
// inside a root-private directory. Its only command stream is its parent's pipe.
