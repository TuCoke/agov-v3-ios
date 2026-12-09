package storages

// Get 从本地存储中取出键值为 key 的数据。
//
// 参数：
//   - table：要操作的表。
//   - key：要查询的键。
func Get(table, key string) (r0 string) { return }

// Put 把值 value 保存到本地存储中。
//
// 参数：
//   - table：要操作的表。
//   - key：要保存的键。
//   - value：要保存的值。
func Put(table, key, value string) {}

// Remove 移除键值为 key 的数据。
//
// 参数：
//   - table：要操作的表。
//   - key：要移除的键。
func Remove(table, key string) {}

// Contains 返回该本地存储是否包含键值为 key 的数据。
//
// 参数：
//   - table：要操作的表。
//   - key：要检查的键。
func Contains(table, key string) (r0 bool) { return }

// GetAll 获取该本地存储所有键值对。
//
// 参数：
//   - table：要操作的表。
func GetAll(table string) (r0 map[string]string) { return }

// Clear 移除该本地存储的所有数据。
//
// 参数：
//   - table：要操作的表。
func Clear(table string) {}
