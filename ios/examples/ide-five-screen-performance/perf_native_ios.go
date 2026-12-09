//go:build ios && cgo

package main

/*
#cgo LDFLAGS: -framework Foundation
#include <stdlib.h>
int ios_test_process_sample(int pid, const char *root, double *cpu, unsigned long long *rss);
int ios_test_thermal(void);
*/
import "C"
import (
	"time"
	"unsafe"
)

type processCounter struct {
	PID        int
	CPUSeconds float64
	RSSBytes   uint64
	At         time.Time
	Status     int
}

func readProcessCounter(pid int, root string) processCounter {
	p := C.CString(root)
	defer C.free(unsafe.Pointer(p))
	var cpu C.double
	var rss C.ulonglong
	status := C.ios_test_process_sample(C.int(pid), p, &cpu, &rss)
	return processCounter{pid, float64(cpu), uint64(rss), time.Now(), int(status)}
}
func thermalState() int { return int(C.ios_test_thermal()) }
