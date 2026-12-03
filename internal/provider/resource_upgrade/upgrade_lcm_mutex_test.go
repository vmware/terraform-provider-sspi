package resource_upgrade

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestUpgradeLcmMuSerializesConcurrentActions verifies the concurrency
// guarantee upgradeLcmMu exists for: two goroutines racing to run an
// upgrade LCM action (modeled here as a critical section that increments a
// counter, holds the lock briefly, then decrements it) must never both be
// inside the critical section at the same time.
func TestUpgradeLcmMuSerializesConcurrentActions(t *testing.T) {
	var concurrent atomic.Int32
	var maxConcurrent atomic.Int32
	var wg sync.WaitGroup

	criticalSection := func() {
		upgradeLcmMu.Lock()
		defer upgradeLcmMu.Unlock()

		n := concurrent.Add(1)
		for {
			current := maxConcurrent.Load()
			if n <= current || maxConcurrent.CompareAndSwap(current, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		concurrent.Add(-1)
	}

	const goroutines = 5
	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			criticalSection()
		}()
	}
	wg.Wait()

	if got := maxConcurrent.Load(); got != 1 {
		t.Fatalf("expected upgradeLcmMu to serialize all critical sections (max concurrent = 1), observed max concurrent = %d", got)
	}
}
