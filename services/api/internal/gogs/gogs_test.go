package gogs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEnsureRepo_CreatesRepoWhenNotFound(t *testing.T) {
	// Mock Gogs API
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if it's checking for repo existence
		if r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/testuser/testrepo" {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		// Check if it's creating the repo
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/user/repos" {
			var req struct {
				Name string `json:"name"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("Failed to decode request body: %v", err)
			}
			if req.Name != "testrepo" {
				t.Errorf("Expected repo name 'testrepo', got '%s'", req.Name)
			}

			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]string{
				"clone_url": "http://gogs.example.com/testuser/testrepo.git",
			})
			return
		}

		t.Errorf("Unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL, "testtoken")
	cloneURL, err := client.EnsureRepo("testuser", "testrepo")

	if err != nil {
		t.Fatalf("EnsureRepo failed: %v", err)
	}

	expectedURL := "http://gogs.example.com/testuser/testrepo.git"
	if cloneURL != expectedURL {
		t.Errorf("Expected clone URL '%s', got '%s'", expectedURL, cloneURL)
	}
}

func TestEnsureRepo_ReturnsUrlWhenExists(t *testing.T) {
	// Mock Gogs API
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/testuser/existingrepo" {
			w.WriteHeader(http.StatusOK)
			return
		}
		t.Errorf("Unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL, "testtoken")
	cloneURL, err := client.EnsureRepo("testuser", "existingrepo")

	if err != nil {
		t.Fatalf("EnsureRepo failed: %v", err)
	}

	expectedURL := server.URL + "/testuser/existingrepo.git"
	if cloneURL != expectedURL {
		t.Errorf("Expected clone URL '%s', got '%s'", expectedURL, cloneURL)
	}
}
