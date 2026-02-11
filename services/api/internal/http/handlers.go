package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"gf-software-factory/services/api/internal/agents"
	"gf-software-factory/services/api/internal/cxdb"
	"gf-software-factory/services/api/internal/email"
	"gf-software-factory/services/api/internal/events"
	"gf-software-factory/services/api/internal/gogs"
	"gf-software-factory/services/api/internal/runner"
	"github.com/google/uuid"
)

type Server struct {
	Runner           *runner.Runner
	AgentManager     *agents.AgentManager
	CXDBClient       *cxdb.Client
	GogsClient       *gogs.Client
	StreamManager    *StreamManager
	EventStream      *events.Stream
	EmailSender      *email.Sender
	PipelineExecutor PipelineExecutor
	GraphsRoot       string
}

type CreateRequest struct {
	Task    string `json:"task"`
	Model   string `json:"model"`
	AgentID string `json:"agentId"`
}

type CreateResponse struct {
	RunID string `json:"run_id"`
}

func (s *Server) HandleCreateRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Task == "" {
		http.Error(w, "Task is required", http.StatusBadRequest)
		return
	}

	// Default model to sonnet if not specified
	if req.Model == "" {
		req.Model = "sonnet"
	}

	// Resolve CLI based on model
	cli, err := runner.ResolveCLI(req.Model)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid model: %v", err), http.StatusBadRequest)
		return
	}

	cfg := runner.RunConfig{
		CLI:   cli,
		Model: req.Model,
		Task:  req.Task,
	}

	runID := uuid.New().String()

	if s.EventStream != nil {
		s.EventStream.Emit(events.Event{
			Type:    "request_received",
			RunID:   runID,
			Model:   req.Model,
			AgentID: req.AgentID,
			Message: req.Task,
		})
	}

	// Subscribe to the stream immediately so we don't miss early logs
	// Note: In a real system, the client would connect to SSE first or we'd buffer logs.
	// Here, we'll start the job in background.
	
	go func() {
		// Create a channel for output
		outputCh := make(chan string)
		
		// Create a done channel to signal when the runner finishes
		doneCh := make(chan struct{})

		// Goroutine to forward logs to StreamManager
		go func() {
			for line := range outputCh {
				s.StreamManager.Broadcast(runID, line)
				if s.EventStream != nil {
					s.EventStream.Emit(events.Event{
						Type:    "run_output",
						RunID:   runID,
						Model:   req.Model,
						Message: line,
					})
				}
			}
			close(doneCh)
		}()

		// Note: r.Context() will be cancelled when request ends. 
		// We need a background context for the job since it runs in background.
		bgCtx := context.Background()

		// Run the task
		// TODO: Runner.Run currently returns (string, error). 
		// We should probably log the result/error to the stream as well.
		result, err := s.Runner.RunTask(bgCtx, cfg, outputCh)
		
		close(outputCh)
		<-doneCh

		if err != nil {
			s.StreamManager.Broadcast(runID, fmt.Sprintf("Error: %v", err))
			if s.EventStream != nil {
				s.EventStream.Emit(events.Event{
					Type:   "run_completed",
					RunID:  runID,
					Model:  req.Model,
					Status: "error",
					Message: err.Error(),
				})
			}
		} else {
			s.StreamManager.Broadcast(runID, fmt.Sprintf("Result: %s", result))
			if s.EventStream != nil {
				s.EventStream.Emit(events.Event{
					Type:   "run_completed",
					RunID:  runID,
					Model:  req.Model,
					Status: "done",
				})
			}
		}
		
		// Signal completion (custom event or just end of stream implied by no more updates?)
		// SSE doesn't strictly have an "end", but clients can disconnect.
	}()

	resp := CreateResponse{RunID: runID}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *Server) HandleStream(w http.ResponseWriter, r *http.Request) {
	runID := r.URL.Query().Get("run_id")
	if runID == "" {
		// Try path param if using a router that supports it, but standard library doesn't easily.
		// For now assume query param or manual parsing: /api/stream/:run_id
		pathParts := strings.Split(r.URL.Path, "/")
		if len(pathParts) > 0 {
			runID = pathParts[len(pathParts)-1]
		}
	}

	if runID == "" {
		http.Error(w, "Run ID required", http.StatusBadRequest)
		return
	}

	// Upgrade to SSE
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	ch, err := s.StreamManager.Subscribe(runID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to subscribe: %v", err), http.StatusInternalServerError)
		return
	}
	defer s.StreamManager.Unsubscribe(runID, ch)

	// Send initial connection message
	fmt.Fprintf(w, "data: Connected to stream %s\n\n", runID)
	flusher.Flush()

	// Listen for client disconnect
	ctx := r.Context()

	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				// Channel closed
				return
			}
			// Format as SSE data
			// Escape newlines if necessary, but for simple logs assume one line per message
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		case <-ctx.Done():
			return
		}
	}
}

func (s *Server) HandleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) HandleListAgents(w http.ResponseWriter, r *http.Request) {
	agents, err := s.AgentManager.ListAgents()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to list agents: %v", err), http.StatusInternalServerError)
		return
	}

	type agentInfo struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Status string `json:"status"`
	}

	result := make([]agentInfo, 0, len(agents))
	for _, id := range agents {
		result = append(result, agentInfo{ID: id, Name: id, Status: "idle"})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (s *Server) HandleListMessages(w http.ResponseWriter, r *http.Request) {
	agents, err := s.AgentManager.ListAgents()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to list agents: %v", err), http.StatusInternalServerError)
		return
	}

	var allMessages []map[string]string
	for _, agentID := range agents {
		msgs, err := s.AgentManager.ListMessages(agentID)
		if err != nil {
			continue
		}
		allMessages = append(allMessages, msgs...)
	}

	if allMessages == nil {
		allMessages = []map[string]string{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(allMessages)
}

func (s *Server) HandleListContexts(w http.ResponseWriter, r *http.Request) {
	data, err := s.CXDBClient.ListContexts(r.Context())
	if err != nil {
		// CXDB might not be reachable yet - return empty array
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("[]"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

// OAuth handlers placeholder
func (s *Server) HandleLogin(w http.ResponseWriter, r *http.Request) {
	// Redirect to Google OAuth
	// For dev mode, just redirect to a callback with a dummy code or set cookie directly
	http.Redirect(w, r, "/auth/callback?code=dev-code", http.StatusFound)
}

func (s *Server) HandleCallback(w http.ResponseWriter, r *http.Request) {
	// Exchange code for token
	// Get user info
	// Set session cookie
	
	// Simplified Dev Mode:
	http.SetCookie(w, &http.Cookie{
		Name:  "session_token",
		Value: "dev-session-token",
		Path:  "/",
	})
	
	w.Write([]byte("Logged in (Dev Mode)"))
}

// routeAgentsRoot dispatches /api/agents (exact match, no trailing slash)
// to the appropriate handler based on HTTP method.
func (s *Server) routeAgentsRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.HandleListAgents(w, r)
	case http.MethodPost:
		s.HandleCreateAgent(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// routePipelineExecute handles POST /api/pipelines/execute
func (s *Server) routePipelineExecute(w http.ResponseWriter, r *http.Request) {
	if s.PipelineExecutor == nil {
		http.Error(w, "Pipeline executor not configured", http.StatusServiceUnavailable)
		return
	}
	handlers := NewPipelineHandlers(s.PipelineExecutor, s.EventStream, s.GraphsRoot)
	handlers.HandleExecutePipeline(w, r)
}

// routePipelineExecutionsList handles GET /api/pipelines/executions
func (s *Server) routePipelineExecutionsList(w http.ResponseWriter, r *http.Request) {
	if s.PipelineExecutor == nil {
		http.Error(w, "Pipeline executor not configured", http.StatusServiceUnavailable)
		return
	}
	handlers := NewPipelineHandlers(s.PipelineExecutor, s.EventStream, s.GraphsRoot)
	handlers.HandleListExecutions(w, r)
}

// routePipelineExecutionsSub handles /api/pipelines/executions/{id} and /api/pipelines/executions/{id}/stream
func (s *Server) routePipelineExecutionsSub(w http.ResponseWriter, r *http.Request) {
	if s.PipelineExecutor == nil {
		http.Error(w, "Pipeline executor not configured", http.StatusServiceUnavailable)
		return
	}

	handlers := NewPipelineHandlers(s.PipelineExecutor, s.EventStream, s.GraphsRoot)

	// Check if this is a stream request
	if strings.HasSuffix(r.URL.Path, "/stream") {
		handlers.HandleStreamExecution(w, r)
	} else {
		handlers.HandleGetExecution(w, r)
	}
}

// routePipelineGraphs handles GET /api/pipelines/graphs
func (s *Server) routePipelineGraphs(w http.ResponseWriter, r *http.Request) {
	if s.PipelineExecutor == nil {
		http.Error(w, "Pipeline executor not configured", http.StatusServiceUnavailable)
		return
	}
	handlers := NewPipelineHandlers(s.PipelineExecutor, s.EventStream, s.GraphsRoot)
	handlers.HandleListGraphs(w, r)
}

// Routes sets up the router
func (s *Server) Routes(authMiddleware *AuthMiddleware) http.Handler {
	mux := http.NewServeMux()

	// Health check (no auth)
	mux.HandleFunc("/healthz", s.HandleHealthz)

	// API routes
	mux.HandleFunc("/api/requests", s.HandleCreateRequest)
	mux.HandleFunc("/api/stream/", s.HandleStream)
	mux.HandleFunc("/api/events/stream", s.HandleEventStream)
	mux.HandleFunc("/api/agents", s.routeAgentsRoot) // GET list, POST create
	mux.HandleFunc("/api/messages", s.HandleListMessages)
	mux.HandleFunc("/api/cxdb/contexts", s.HandleListContexts)
	mux.HandleFunc("/api/email/send", s.HandleSendEmail)

	// Pipeline routes (new)
	mux.HandleFunc("/api/pipelines/graphs", s.routePipelineGraphs)
	mux.HandleFunc("/api/pipelines/execute", s.routePipelineExecute)
	mux.HandleFunc("/api/pipelines/executions", s.routePipelineExecutionsList)
	mux.HandleFunc("/api/pipelines/executions/", s.routePipelineExecutionsSub)

	// Gogs / repo routes
	mux.HandleFunc("/api/repos/", s.routeRepos)     // /api/repos/{owner}/{name}
	mux.HandleFunc("/api/repos", s.routeReposRoot)   // GET list, POST create
	mux.HandleFunc("/api/agents/", s.routeAgentSub)  // /api/agents/{id}/repos/clone and other sub-paths

	// Auth routes
	mux.HandleFunc("/auth/login", s.HandleLogin)
	mux.HandleFunc("/auth/callback", s.HandleCallback)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// CORS headers for UI on different port
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if strings.HasPrefix(r.URL.Path, "/api/") {
			authMiddleware.Handle(mux).ServeHTTP(w, r)
		} else {
			mux.ServeHTTP(w, r)
		}
	})
}
