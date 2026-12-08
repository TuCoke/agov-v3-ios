//go:build android

package idehost

import "os"

func resourceDirectory() string { return os.Getenv("AGOV_RES") }

func nodeDiagnostics() string { return `{"platform":"android"}` }
