// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package backuprestorelcm

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestMuSerializesConcurrentActions verifies the concurrency guarantee Mu
// exists for: two goroutines racing to run a critical section (modeling
// sspi_backup's and sspi_restore's Create()) must never both be inside it
// at the same time, since both resources lock this same, shared instance.
func TestMuSerializesConcurrentActions(t *testing.T) {
	var concurrent atomic.Int32
	var maxConcurrent atomic.Int32
	var wg sync.WaitGroup

	criticalSection := func() {
		Mu.Lock()
		defer Mu.Unlock()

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
		t.Fatalf("expected Mu to serialize all critical sections (max concurrent = 1), observed max concurrent = %d", got)
	}
}
