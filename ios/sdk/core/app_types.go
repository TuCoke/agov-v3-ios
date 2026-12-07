package core

// AppIntentOptions 供公共 app 包向平台实现传递 Intent 参数。
type AppIntentOptions struct {
	Action      string
	Type        string
	Data        string
	Category    []string
	PackageName string
	Extras      map[string]string
	Flags       []string
}
