//go:build android

package rhino

import "github.com/Dasongzi1366/AutoGo/core"

func init()                                { core.RhinoPrepare() }
func Eval(contextId, script string) string { return core.RhingEval(contextId, script) }
