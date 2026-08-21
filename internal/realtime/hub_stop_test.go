package realtime

import (
	"testing"
	"time"
)

func TestUnregisterDoesNotBlockAfterHubStop(t *testing.T) {
	h := NewHub(nil)
	for i := 0; i < cap(h.unregister); i++ {
		h.unregister <- &Client{}
	}
	done := make(chan struct{})
	go func() { h.unregister <- &Client{}; close(done) }()
	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("unregister blocked after hub stopped")
	}
}
