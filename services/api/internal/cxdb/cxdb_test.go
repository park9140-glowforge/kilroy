package cxdb

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCXDBClient(t *testing.T) {
	// expected values
	expectedAgentID := "test-agent-123"
	expectedContextID := "context-abc-789"
	expectedTypeID := "test.interaction"
	expectedTypeVersion := "1.0.0"
	expectedPayload := map[string]interface{}{
		"request":  "hello",
		"response": "world",
	}

	// Mock Server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/contexts":
			if r.Method != "POST" {
				t.Errorf("Expected POST /v1/contexts, got %s", r.Method)
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("Failed to decode body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			
			// Check if agent_id is present (assuming EnsureContext sends it)
			// The instructions don't explicitly say what EnsureContext sends, but agentID is the arg.
			// Let's assume it sends {"agent_id": agentID} or similar, but primary goal is to return a context ID.
			// For now, just return the context ID.
			
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]string{"id": expectedContextID})

		case "/v1/contexts/" + expectedContextID + "/turns":
			if r.Method != "POST" {
				t.Errorf("Expected POST to turns, got %s", r.Method)
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}

			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("Failed to decode body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			// Assert payload matches type_id, type_version, payload
			if body["type_id"] != expectedTypeID {
				t.Errorf("Expected type_id %s, got %v", expectedTypeID, body["type_id"])
			}
			if body["type_version"] != expectedTypeVersion {
				t.Errorf("Expected type_version %s, got %v", expectedTypeVersion, body["type_version"])
			}
			
			// Check payload
			payload, ok := body["payload"].(map[string]interface{})
			if !ok {
				t.Errorf("Expected payload to be map, got %T", body["payload"])
			} else {
				if payload["request"] != expectedPayload["request"] {
					t.Errorf("Expected request %s, got %v", expectedPayload["request"], payload["request"])
				}
				if payload["response"] != expectedPayload["response"] {
					t.Errorf("Expected response %s, got %v", expectedPayload["response"], payload["response"])
				}
			}

			w.WriteHeader(http.StatusCreated)

		default:
			t.Errorf("Unexpected URL: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	client := NewClient(ts.URL)

	// Step 1: Ensure Context
	ctxID, err := client.EnsureContext(context.Background(), expectedAgentID)
	if err != nil {
		t.Fatalf("EnsureContext failed: %v", err)
	}
	if ctxID != expectedContextID {
		t.Errorf("Expected context ID %s, got %s", expectedContextID, ctxID)
	}

	// Step 2: Append Turn
	exchange := map[string]interface{}{
		"type_id":      expectedTypeID,
		"type_version": expectedTypeVersion,
		"payload":      expectedPayload,
	}
	
	err = client.AppendTurn(context.Background(), ctxID, exchange)
	if err != nil {
		t.Fatalf("AppendTurn failed: %v", err)
	}
}
