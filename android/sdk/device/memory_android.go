package device

import (
	"os"
	"strconv"
	"strings"
)

func memoryKiB(field string) int {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && key == field {
			parts := strings.Fields(value)
			if len(parts) != 2 || parts[1] != "kB" {
				return 0
			}
			n, err := strconv.Atoi(parts[0])
			if err == nil {
				return n
			}
			return 0
		}
	}
	return 0
}

// GetTotalMem returns total physical memory in KiB.
func GetTotalMem() int { return memoryKiB("MemTotal") }

// GetAvailMem returns available memory in KiB.
func GetAvailMem() int { return memoryKiB("MemAvailable") }
