package events

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// Event represents a global activity in the system.
type Event struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Timestamp   time.Time `json:"timestamp"`
	Message     string    `json:"message,omitempty"`
	AgentID     string    `json:"agent_id,omitempty"`
	FromAgentID string    `json:"from_agent_id,omitempty"`
	ToAgentID   string    `json:"to_agent_id,omitempty"`
	MessageID   string    `json:"message_id,omitempty"`
	RunID       string    `json:"run_id,omitempty"`
	WorkItemID  string    `json:"work_item_id,omitempty"`
	NodeID      string    `json:"node_id,omitempty"`
	EmailFrom   string    `json:"email_from,omitempty"`
	EmailTo     string    `json:"email_to,omitempty"`
	Subject     string    `json:"subject,omitempty"`
	Status      string    `json:"status,omitempty"`
	Model       string    `json:"model,omitempty"`
}

// Stream broadcasts global events to subscribers and replays history.
type Stream struct {
	mu          sync.RWMutex
	subscribers []chan Event
	history     []Event
}

// NewStream creates a new event stream.
func NewStream() *Stream {
	return &Stream{
		subscribers: make([]chan Event, 0),
		history:     make([]Event, 0),
	}
}

// Subscribe registers a new subscriber and replays history.
func (s *Stream) Subscribe() chan Event {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch := make(chan Event, 256)
	for _, evt := range s.history {
		ch <- evt
	}
	s.subscribers = append(s.subscribers, ch)
	return ch
}

// Unsubscribe removes a subscriber.
func (s *Stream) Unsubscribe(ch chan Event) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, sub := range s.subscribers {
		if sub == ch {
			s.subscribers = append(s.subscribers[:i], s.subscribers[i+1:]...)
			close(ch)
			break
		}
	}
}

// Emit records and broadcasts an event. Missing ID or Timestamp are filled in.
func (s *Stream) Emit(evt Event) Event {
	s.mu.Lock()
	defer s.mu.Unlock()

	if evt.ID == "" {
		evt.ID = uuid.New().String()
	}
	if evt.Timestamp.IsZero() {
		evt.Timestamp = time.Now().UTC()
	}

	s.history = append(s.history, evt)
	for _, ch := range s.subscribers {
		select {
		case ch <- evt:
		default:
			// Drop if subscriber is slow.
		}
	}

	return evt
}
