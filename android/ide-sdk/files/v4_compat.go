package files

// ReadPlist reads a plist dictionary from path.
func ReadPlist(path string) map[string]interface{} { return nil }

// WritePlist writes a plist dictionary to path.
func WritePlist(path string, data map[string]interface{}) bool { return false }

// GetPlistValue reads a single top-level key from a plist file.
func GetPlistValue(path, key string) interface{} { return nil }

// SetPlistValue sets a single top-level key in a plist file.
func SetPlistValue(path, key string, value interface{}) bool { return false }
