package http

import (
	"sync"
)

// StreamManager manages SSE subscriptions for job runs.
// It buffers all messages per run so late-joining subscribers receive the
// full history before switching to live updates.
type StreamManager struct {
	subscribers map[string][]chan string
	history     map[string][]string
	mu          sync.RWMutex
}

// NewStreamManager creates a new StreamManager.
func NewStreamManager() *StreamManager {
	return &StreamManager{
		subscribers: make(map[string][]chan string),
		history:     make(map[string][]string),
	}
}

// Subscribe adds a subscriber for a given runID.
// Any previously broadcast messages are replayed into the channel immediately.
func (sm *StreamManager) Subscribe(runID string) (chan string, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	ch := make(chan string, 256)

	// Replay buffered history so late joiners don't miss output
	for _, msg := range sm.history[runID] {
		ch <- msg
	}

	sm.subscribers[runID] = append(sm.subscribers[runID], ch)
	return ch, nil
}

// Unsubscribe removes a subscriber.
func (sm *StreamManager) Unsubscribe(runID string, ch chan string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	subs := sm.subscribers[runID]
	for i, sub := range subs {
		if sub == ch {
			sm.subscribers[runID] = append(subs[:i], subs[i+1:]...)
			close(ch)
			break
		}
	}

	// Cleanup map if no more subscribers
	if len(sm.subscribers[runID]) == 0 {
		delete(sm.subscribers, runID)
	}
}

// Broadcast sends a message to all current subscribers of a runID and
// appends it to the history buffer so late-joining subscribers receive it.
func (sm *StreamManager) Broadcast(runID string, message string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.history[runID] = append(sm.history[runID], message)

	for _, ch := range sm.subscribers[runID] {
		select {
		case ch <- message:
		default:
			// Client lagging, drop message
		}
	}
}
