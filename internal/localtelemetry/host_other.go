//go:build !windows

package localtelemetry

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

type hostSampler struct {
	mu        sync.Mutex
	hasPrev   bool
	prevIdle  uint64
	prevTotal uint64
}

func (s *hostSampler) sampleCPURatio() float64 {
	raw, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0.05
	}
	lines := strings.Split(string(raw), "\n")
	if len(lines) == 0 {
		return 0.05
	}
	fields := strings.Fields(lines[0])
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0.05
	}
	var total uint64
	var idle uint64
	for idx, f := range fields[1:] {
		v, convErr := strconv.ParseUint(f, 10, 64)
		if convErr != nil {
			continue
		}
		total += v
		if idx == 3 || idx == 4 {
			idle += v
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.hasPrev {
		s.hasPrev = true
		s.prevIdle = idle
		s.prevTotal = total
		return 0.05
	}

	dIdle := idle - s.prevIdle
	dTotal := total - s.prevTotal
	s.prevIdle = idle
	s.prevTotal = total

	if dTotal == 0 {
		return 0.01
	}
	busy := float64(dTotal-dIdle) / float64(dTotal)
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
