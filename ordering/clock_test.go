package ordering

import (
	"testing"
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
