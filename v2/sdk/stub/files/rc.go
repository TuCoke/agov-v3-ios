package files

// ReadRC reads an entry of up to 1 MiB from a project resource archive.
func ReadRC(relativePath, entry string) ([]byte, error) { var r0 []byte; var r1 error; return r0, r1 }

// LoadColorPattern loads a named find or compare pattern from resources/agov.rc.
// Pass "find" to use it with images.FindMultiColors, or "compare" with images.DetectsMultiColors.
func LoadColorPattern(kind, name string) (string, error) { var r0 string; var r1 error; return r0, r1 }
