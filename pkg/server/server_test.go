package server

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestServerMemoryLeak(t *testing.T) {
	s := NewServer(50 * time.Millisecond)
	defer s.Close()

	s.StartWatch()

	// Run a few warm-up iterations to stabilize Go runtime/GC
	for i := 0; i < 50; i++ {
		s.SwitchConfigs(&Configuration{
			Data: map[string]string{
				"route": fmt.Sprintf("route-%d", i),
			},
		})
		s.NotifyWatchChan()
	}

	runtime.GC()
	time.Sleep(50 * time.Millisecond)
	runtime.GC()

	var msBefore runtime.MemStats
	runtime.ReadMemStats(&msBefore)
	goroutinesBefore := runtime.NumGoroutine()

	// Run 500 iterations
	for i := 0; i < 500; i++ {
		s.SwitchConfigs(&Configuration{
			Data: map[string]string{
				"route": fmt.Sprintf("route-%d", i),
			},
		})
		s.NotifyWatchChan()
	}

	// Trigger GC to reclaim freed memory
	runtime.GC()
	time.Sleep(100 * time.Millisecond)
	runtime.GC()

	var msAfter runtime.MemStats
	runtime.ReadMemStats(&msAfter)
	goroutinesAfter := runtime.NumGoroutine()

	// Assert goroutines did not leak
	goroutineDelta := goroutinesAfter - goroutinesBefore
	if goroutineDelta > 5 {
		t.Errorf("Goroutine leak detected: before %d, after %d (delta %d)", goroutinesBefore, goroutinesAfter, goroutineDelta)
	}

	// Assert heap objects/allocations did not grow linearly
	allocDelta := int64(msAfter.Alloc) - int64(msBefore.Alloc)
	if allocDelta > 200*1024 { // 200 KB limit
		t.Errorf("Memory leak detected: Alloc increased by %d bytes", allocDelta)
	}
}

func TestRapidConsecutiveWrites(t *testing.T) {
	s := NewServer(50 * time.Millisecond)
	defer s.Close()

	s.StartWatch()

	var config Configuration
	for i := 0; i < 20; i++ {
		config.Data = map[string]string{
			"route": fmt.Sprintf("route-%d", i),
		}
		s.SwitchConfigs(&config)
		s.NotifyWatchChan()
		time.Sleep(25 * time.Millisecond)
	}

	time.Sleep(100 * time.Millisecond)

	s.mu.Lock()
	config = *s.currentConfiguration.Load().(*Configuration)
	s.mu.Unlock()

	if len(config.Data) == 0 {
		t.Errorf("Expected config to be updated")
	}
}
