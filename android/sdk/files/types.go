//go:build android

//agov:shared
package files

// Entry 目录项。
type Entry struct {
	Name  string
	IsDir bool
	Size  int64
}
