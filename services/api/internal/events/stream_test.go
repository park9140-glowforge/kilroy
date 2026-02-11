package events

import (
	"testing"
	"time"
)

func TestStream_ReplaysHistoryOnSubscribe(t *testing.T) {
	stream := NewStream()

	stream.Emit(Event{Type: "agent_message_dispatched", Message: "first"})

	ch := stream.Subscribe()
	defer stream.Unsubscribe(ch)

	select {
	case evt := <-ch:
		if evt.Type != "agent_message_dispatched" {
			t.Fatalf("expected type agent_message_dispatched, got %q", evt.Type)
		}
		if evt.Message != "first" {
			t.Fatalf("expected message first, got %q", evt.Message)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for replayed event")
	}
}

func TestStream_BroadcastsToAllSubscribers(t *testing.T) {
	stream := NewStream()

	ch1 := stream.Subscribe()
	ch2 := stream.Subscribe()
	defer stream.Unsubscribe(ch1)
	defer stream.Unsubscribe(ch2)

	stream.Emit(Event{Type: "email_sent"})

	timeout := time.After(1 * time.Second)
	var got1, got2 bool

	for i := 0; i < 2; i++ {
		select {
		case evt := <-ch1:
			if evt.Type == "email_sent" {
				got1 = true
			}
		case evt := <-ch2:
			if evt.Type == "email_sent" {
				got2 = true
			}
		case <-timeout:
			t.Fatal("timed out waiting for events")
		}
	}

	if !got1 || !got2 {
		t.Fatalf("expected both subscribers to receive event: got1=%v got2=%v", got1, got2)
	}
}
