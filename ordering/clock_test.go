package ordering

import (
	"testing"
	"sync"
)

func TestCauseComesBeforeEffect(t *testing.T) {
	var a, b LamportClock
	sent := a.Tick()
	received := b.Receive(sent)
	reply := b.Tick()
	got := a.Receive(reply)
	if !(sent < received && received < reply && reply < got) {
		t.Fatalf("wrong order: %d %d %d %d", sent, received, reply, got)
	}
}

func TestConcurrentTicks(t *testing.T) {
	var c LamportClock
	var wg sync.WaitGroup
	for range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Tick()
		}()
	}
	wg.Wait()
	if got := c.Tick(); got != 1001 {
		t.Fatalf("got %d, want 1001", got)
	}
}