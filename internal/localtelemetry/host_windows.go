//go:build windows

package localtelemetry

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

type fileTime struct {
	LowDateTime  uint32
	HighDateTime uint32
}

func (f fileTime) uint64() uint64 {
	return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime)
}

var (
	kernel32DLL        = syscall.NewLazyDLL("kernel32.dll")
	procGetSystemTimes = kernel32DLL.NewProc("GetSystemTimes")
)

type hostSampler struct {
	mu         sync.Mutex
	hasPrev    bool
	prevIdle   uint64
	prevKernel uint64
	prevUser   uint64
}

func (s *hostSampler) sampleCPURatio() float64 {
	var idle, kernel, user fileTime
	ret, _, _ := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(&idle)),
		uintptr(unsafe.Pointer(&kernel)),
		uintptr(unsafe.Pointer(&user)),
	)
	if ret == 0 {
		return 0.05
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	idleNow := idle.uint64()
	kernelNow := kernel.uint64()
	userNow := user.uint64()

	if !s.hasPrev {
		s.hasPrev = true
		s.prevIdle = idleNow
		s.prevKernel = kernelNow
		s.prevUser = userNow
		return 0.05
	}

	dIdle := idleNow - s.prevIdle
	dKernel := kernelNow - s.prevKernel
	dUser := userNow - s.prevUser
	s.prevIdle = idleNow
	s.prevKernel = kernelNow
	s.prevUser = userNow

	total := dKernel + dUser
	if total == 0 {
		return 0.01
	}
	busy := float64(total-dIdle) / float64(total)
	if busy < 0 {
		busy = 0
	}
	if busy > 1 {
		busy = 1
	}
	return busy
}

func hostCPUCount() int {
	n := runtime.NumCPU()
	if n < 1 {
		return 1
	}
	return n
}
