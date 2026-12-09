package files

// IsFile 判断路径是否是文件。
//
// 参数：
//   - path：路径
func IsFile(path string) (r0 bool) { return }

// IsDir 判断路径是否是文件夹。
//
// 参数：
//   - path：路径
func IsDir(path string) (r0 bool) { return }

// IsEmptyDir 判断文件夹是否为空。如果路径不是文件夹，返回 false。
//
// 参数：
//   - path：文件夹路径
func IsEmptyDir(path string) (r0 bool) { return }

// Create 创建文件或文件夹。如果文件已存在，返回 true。无扩展名时创建目录，有扩展名时创建文件；创建目录也可使用 EnsureDir。
//
// 参数：
//   - path：路径
func Create(path string) (r0 bool) { return }

// Exists 判断路径是否存在。
//
// 参数：
//   - path：路径
func Exists(path string) (r0 bool) { return }

// EnsureDir 确保文件夹存在，如果不存在则创建。
//
// 参数：
//   - path：路径
func EnsureDir(path string) (r0 bool) { return }

// Read 读取文本文件的内容。
//
// 参数：
//   - path：文件路径
func Read(path string) (r0 string) { return }

// ReadBytes 读取文件的字节数据。
//
// 参数：
//   - path：文件路径
func ReadBytes(path string) (r0 []byte) { return }

// Write 将文本写入文件。如果文件不存在则创建，存在则覆盖。
//
// 参数：
//   - path：文件路径
//   - text：要写入的文本
func Write(path, text string) {}

// WriteBytes 将字节数据写入文件。如果文件不存在则创建，存在则覆盖。
//
// 参数：
//   - path：文件路径
//   - bytes：要写入的字节数据
func WriteBytes(path string, bytes []byte) {}

// Append 将文本追加到文件末尾。如果文件不存在则创建。
//
// 参数：
//   - path：文件路径
//   - text：要追加的文本
func Append(path string, text string) {}

// AppendBytes 将字节数据追加到文件末尾。如果文件不存在则创建。
//
// 参数：
//   - path：文件路径
//   - bytes：要追加的字节数据
func AppendBytes(path string, bytes []byte) {}

// Copy 复制文件。
//
// 参数：
//   - fromPath：源文件路径
//   - toPath：目标文件路径
func Copy(fromPath, toPath string) (r0 bool) { return }

// Move 移动文件。
//
// 参数：
//   - fromPath：源文件路径
//   - toPath：目标文件路径
func Move(fromPath, toPath string) (r0 bool) { return }

// Rename 重命名文件。
//
// 参数：
//   - path：文件路径
//   - newName：目标路径
func Rename(path, newName string) (r0 bool) { return }

// GetName 获取文件名。
//
// 参数：
//   - path：文件路径
func GetName(path string) (r0 string) { return }

// GetNameWithoutExtension 获取不含扩展名的文件名。
//
// 参数：
//   - path：文件路径
func GetNameWithoutExtension(path string) (r0 string) { return }

// GetExtension 获取文件的扩展名。
//
// 参数：
//   - path：文件路径
func GetExtension(path string) (r0 string) { return }

// GetMd5 获取文件的MD5值。
//
// 参数：
//   - path：文件路径
func GetMd5(path string) (r0 string) { return }

// Remove 删除文件或文件夹。如果是文件夹，则删除其所有内容。
//
// 参数：
//   - path：文件路径或文件夹路径
func Remove(path string) (r0 bool) { return }

// Path 基于 os.Args[0] 所在目录，将相对路径转换为绝对路径。
//
// 参数：
//   - path：相对路径
func Path(path string) (r0 string) { return }

// ListDir 列出文件夹下的所有文件和文件夹。
//
// 参数：
//   - path：文件夹路径
func ListDir(path string) (r0 []string) { return }

// ReadPlist 读取 plist 文件内容。支持 XML 和二进制 plist，读取失败返回 nil。
//
// 参数：
//   - path：plist 文件路径
func ReadPlist(path string) (r0 map[string]interface{}) { return }

// WritePlist 将数据写入 plist 文件。如果文件不存在则创建，存在则覆盖。
//
// 参数：
//   - path：plist 文件路径
//   - data：要写入的 plist 内容
func WritePlist(path string, data map[string]interface{}) (r0 bool) { return }

// GetPlistValue 读取 plist 文件中指定键对应的值。读取失败或键不存在时返回 nil。
//
// 参数：
//   - path：plist 文件路径
//   - key：键名
func GetPlistValue(path, key string) (r0 interface{}) { return }

// SetPlistValue 设置 plist 文件中指定键对应的值。如果文件不存在会创建新的 plist 文件。
//
// 参数：
//   - path：plist 文件路径
//   - key：键名
//   - value：要设置的值
func SetPlistValue(path, key string, value interface{}) (r0 bool) { return }
