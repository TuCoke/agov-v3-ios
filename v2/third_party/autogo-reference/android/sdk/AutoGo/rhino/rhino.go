package rhino

import (
	_ "embed"
	"os"
	"path/filepath"

	"github.com/Dasongzi1366/AutoGo/core"
)

//go:embed rhino.dex
var _rhino []byte

func init() {
	path := filepath.Dir(os.Args[0]) + "/rhino.dex"
	_ = os.WriteFile(path, _rhino, 0755)
	core.RhingInit(path)
	_ = os.RemoveAll(path)
}

func Eval(contextId, script string) string {
	return core.RhingEval(contextId, script)
}
