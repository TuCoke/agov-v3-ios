// Package files 设备侧文件系统(纯 Go 标准库)。路径为设备绝对路径;项目 resources 下用 Path() 取。
package files

func Exists(path string) bool { var r0 bool; return r0 }
func IsFile(path string) bool { var r0 bool; return r0 }
func IsDir(path string) bool  { var r0 bool; return r0 }

// EnsureDir 确保目录存在(递归)。
func EnsureDir(path string) error { var r0 error; return r0 }

func Read(path string) (string, error)      { var r0 string; var r1 error; return r0, r1 }
func ReadBytes(path string) ([]byte, error) { var r0 []byte; var r1 error; return r0, r1 }

func Write(path, text string) error             { var r0 error; return r0 }
func WriteBytes(path string, data []byte) error { var r0 error; return r0 }

// Append 追加文本(不存在则创建)。
func Append(path, text string) error { var r0 error; return r0 }

func Copy(from, to string) error { var r0 error; return r0 }

func Move(from, to string) error { var r0 error; return r0 }

func Rename(path, newName string) error { var r0 error; return r0 }

// Remove 删除文件或目录(递归)。
func Remove(path string) error { var r0 error; return r0 }

// ClearDir 清空目录内容,返回删掉的条目数。
func ClearDir(path string) (int, error) { var r0 int; var r1 error; return r0, r1 }

func GetName(path string) string                 { var r0 string; return r0 }
func GetNameWithoutExtension(path string) string { var r0 string; return r0 }

func GetExtension(path string) string { var r0 string; return r0 }

// GetMd5 文件 MD5(hex)。
func GetMd5(path string) (string, error) { var r0 string; var r1 error; return r0, r1 }

// ListDir 列目录(仅一级)。
func ListDir(path string) ([]Entry, error) { var r0 []Entry; var r1 error; return r0, r1 }
