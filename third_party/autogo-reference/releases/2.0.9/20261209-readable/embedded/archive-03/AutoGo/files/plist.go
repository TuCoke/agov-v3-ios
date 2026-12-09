package files

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/Dasongzi1366/AutoGo/files/plist"
)

// ReadPlist 读取 Plist 字典；读取或解析失败返回 nil。
func ReadPlist(path string) map[string]interface{} {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	data := make(map[string]interface{})
	if err := plist.NewDecoder(file).Decode(&data); err != nil {
		return nil
	}
	return data
}

// WritePlist 写入 Plist 字典，必要时创建父目录；失败返回 false。
func WritePlist(path string, data map[string]interface{}) bool {
	if path == "" || data == nil {
		return false
	}
	// 先编码，避免无效数据把已有文件截断。
	var encoded bytes.Buffer
	if err := plist.NewEncoder(&encoded).Encode(data); err != nil {
		return false
	}
	if !EnsureDir(filepath.Dir(path)) {
		return false
	}
	return os.WriteFile(path, encoded.Bytes(), 0644) == nil
}

// GetPlistValue 获取字典中的值；文件不可读或键不存在时返回 nil。
func GetPlistValue(path, key string) interface{} {
	return ReadPlist(path)[key]
}

// SetPlistValue 设置字典中的值；文件不存在时创建，不覆盖无法解析的已有文件。
func SetPlistValue(path, key string, value interface{}) bool {
	data := ReadPlist(path)
	if data == nil {
		if Exists(path) {
			return false
		}
		data = make(map[string]interface{})
	}
	data[key] = value
	return WritePlist(path, data)
}
