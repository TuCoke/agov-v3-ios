//go:build android

package rhino

import "gomaton.dev/sdk/core"

func init()                                { core.RhinoPrepare() }
func Eval(contextId, script string) string { return core.RhingEval(contextId, script) }
