package http

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// HandleEventStream streams global system events via SSE.
func (s *Server) HandleEventStream(w http.ResponseWriter, r *http.Request) {
	if s.EventStream == nil {
		http.Error(w, "Event stream not configured", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	ch := s.EventStream.Subscribe()
	defer s.EventStream.Unsubscribe(ch)

	// Send a comment to establish the stream.
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	ctx := r.Context()
	for {
		select {
		case evt, ok := <-ch:
			if !ok {
				return
			}
			payload, err := json.Marshal(evt)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		case <-ctx.Done():
			return
		}
	}
}
