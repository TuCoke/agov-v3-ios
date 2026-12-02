//go:build android

package device

import "testing"

func TestMemoryInKiB(t *testing.T) {
	total, free := GetTotalMem(), GetAvailMem()
	if free <= 0 || total < free || total < 65536 {
		t.Fatal(total, free)
	}
	if n := memoryKiB("AgovNonexistentField"); n != 0 {
		t.Fatal(n)
	}
}
