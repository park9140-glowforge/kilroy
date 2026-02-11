package http

import (
	"testing"
	"time"
)

func TestStreamManager_Broadcast(t *testing.T) {
	sm := NewStreamManager()
	runID := "test-run-123"

	// Subscribe to the stream
	ch, err := sm.Subscribe(runID)
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}

	// Start a goroutine to read events
	received := make(chan string)
	go func() {
		select {
		case msg := <-ch:
			received <- msg
		case <-time.After(1 * time.Second):
			// Timeout
		}
	}()

	// Broadcast an event
	testMessage := "Hello SSE"
	sm.Broadcast(runID, testMessage)

	// Verify receipt
	select {
	case msg := <-received:
		if msg != testMessage {
			t.Errorf("Expected message %q, got %q", testMessage, msg)
		}
	case <-time.After(2 * time.Second):
		t.Error("Timeout waiting for message")
	}

	// Verify unsubscription (cleanup)
	sm.Unsubscribe(runID, ch)
	
	// Ensure no panic or error on broadcast after unsubscribe (optional but good)
	sm.Broadcast(runID, "Another message")
}

func TestStreamManager_MultiSubscriber(t *testing.T) {
	sm := NewStreamManager()
	runID := "multi-run"

	ch1, _ := sm.Subscribe(runID)
	ch2, _ := sm.Subscribe(runID)

	msg := "Broadcast to all"
	go func() {
		sm.Broadcast(runID, msg)
	}()

	timeout := time.After(1 * time.Second)
	var got1, got2 bool

	for i := 0; i < 2; i++ {
		select {
		case v := <-ch1:
			if v == msg {
				got1 = true
			}
		case v := <-ch2:
			if v == msg {
				got2 = true
			}
		case <-timeout:
			t.Fatal("Timeout waiting for messages")
		}
	}

	if !got1 || !got2 {
		t.Errorf("Not all subscribers received message. Got1: %v, Got2: %v", got1, got2)
	}
}
