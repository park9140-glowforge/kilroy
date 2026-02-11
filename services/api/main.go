package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"gf-software-factory/services/api/internal/events"
	httphandlers "gf-software-factory/services/api/internal/http"
	"gf-software-factory/services/api/internal/llm"
	"gf-software-factory/services/api/internal/pipeline"
	"gf-software-factory/services/api/internal/pipeline/handlers"
)

func main() {
	logger := log.Default()
	logger.Println("Starting API service...")

	// Get agents root from environment, or use default
	agentsRoot := os.Getenv("AGENTS_ROOT")
	if agentsRoot == "" {
		agentsRoot = "/app/agents"
		logger.Printf("AGENTS_ROOT not set, using default: %s", agentsRoot)
	}

	// Define paths for pipeline components
	graphsRoot := filepath.Join(agentsRoot, ".orchestration", "graphs")
	executionsRoot := agentsRoot // FileExecutionStore will append .orchestration/executions

	// Create event stream for system-wide events
	eventStream := events.NewStream()
	logger.Println("Event stream initialized")

	// Create pipeline components
	graphLoader := pipeline.NewGraphLoader(graphsRoot)
	logger.Printf("GraphLoader initialized with root: %s", graphsRoot)

	pipelineExecutor, err := pipeline.NewPipelineExecutor(graphsRoot, executionsRoot)
	if err != nil {
		logger.Fatalf("Failed to create pipeline executor: %v", err)
	}
	logger.Println("PipelineExecutor created")

	// Register handlers with the executor
	// Note: Using MustRegister to fail fast if registration fails
	logger.Println("Registering pipeline handlers...")

	// LLM Handler - Create client factory function
	llmClientFactory := func(provider, model string) (llm.Client, error) {
		// Get API key from environment based on provider
		var apiKey string
		switch provider {
		case "anthropic":
			apiKey = os.Getenv("ANTHROPIC_API_KEY")
		case "openai":
			apiKey = os.Getenv("OPENAI_API_KEY")
		case "gemini":
			apiKey = os.Getenv("GEMINI_API_KEY")
		default:
			return nil, fmt.Errorf("unsupported provider: %s", provider)
		}

		if apiKey == "" {
			return nil, fmt.Errorf("API key not configured for provider %s", provider)
		}

		return llm.NewClient(provider, model, apiKey)
	}

	llmHandler := handlers.NewLLMHandler(logger, llmClientFactory)
	pipelineExecutor.MustRegisterHandler("llm", llmHandler)
	logger.Println("  - Registered LLM handler")

	// Transform Handler
	transformHandler := handlers.NewTransformHandler()
	pipelineExecutor.MustRegisterHandler("transform", transformHandler)
	logger.Println("  - Registered Transform handler")

	// Coding Agent Handler
	codingAgentHandler := handlers.NewCodingAgentHandler()
	pipelineExecutor.MustRegisterHandler("coding_agent", codingAgentHandler)
	logger.Println("  - Registered CodingAgent handler")

	// Subgraph Handler (requires special wiring to avoid circular dependency)
	subgraphHandler := handlers.NewSubgraphHandler(graphLoader)
	subgraphHandler.SetExecutor(pipelineExecutor) // Wire up executor reference
	pipelineExecutor.MustRegisterHandler("subgraph", subgraphHandler)
	logger.Println("  - Registered Subgraph handler")

	// Get the execution store from the executor to share with async wrapper
	// Note: We need to access the internal store, so we'll create a new one
	executionStore, err := pipeline.NewFileExecutionStore(executionsRoot)
	if err != nil {
		logger.Fatalf("Failed to create execution store: %v", err)
	}

	// Create async executor wrapper for HTTP handlers
	asyncExecutor := pipeline.NewAsyncPipelineExecutor(pipelineExecutor, executionStore, eventStream)
	logger.Println("AsyncPipelineExecutor initialized")

	// Create HTTP handlers
	pipelineHandlers := httphandlers.NewPipelineHandlers(asyncExecutor, eventStream, graphsRoot)
	logger.Println("HTTP handlers initialized")

	// Register HTTP routes
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "GF Software Factory API\n")
		fmt.Fprintf(w, "Endpoints:\n")
		fmt.Fprintf(w, "  GET  /healthz - Health check\n")
		fmt.Fprintf(w, "  GET  /api/pipelines/graphs?project_id=:id - List available graphs\n")
		fmt.Fprintf(w, "  POST /api/pipelines/execute - Execute a pipeline\n")
		fmt.Fprintf(w, "  GET  /api/pipelines/executions/:id - Get execution status\n")
		fmt.Fprintf(w, "  GET  /api/pipelines/executions/:id/stream - Stream execution events\n")
		fmt.Fprintf(w, "  GET  /api/pipelines/executions?project_id=:id - List executions\n")
	})

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK\n")
	})

	// CORS middleware for all API requests
	corsMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Cookie")
			}

			// Handle preflight OPTIONS request
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			next(w, r)
		}
	}

	// Pipeline execution endpoints with CORS
	http.HandleFunc("/api/pipelines/graphs", corsMiddleware(pipelineHandlers.HandleListGraphs))
	http.HandleFunc("/api/pipelines/execute", corsMiddleware(pipelineHandlers.HandleExecutePipeline))
	http.HandleFunc("/api/pipelines/executions/", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		// Route to either stream or get based on path suffix
		if r.URL.Path[len(r.URL.Path)-7:] == "/stream" {
			pipelineHandlers.HandleStreamExecution(w, r)
		} else {
			pipelineHandlers.HandleGetExecution(w, r)
		}
	}))
	http.HandleFunc("/api/pipelines/executions", corsMiddleware(pipelineHandlers.HandleListExecutions))

	// Agent UI endpoints (stub implementations for UI compatibility)
	http.HandleFunc("/api/agents", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		// Return empty array for now - agents are managed via pipelines
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, "[]")
	}))

	http.HandleFunc("/api/messages", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		// Return empty array for now
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, "[]")
	}))

	http.HandleFunc("/api/cxdb/contexts", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		// Return empty array for now - CXDB integration not yet implemented
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, "[]")
	}))

	logger.Println("HTTP routes registered")
	logger.Println("Starting HTTP server on :8080...")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		logger.Fatalf("HTTP server failed: %v", err)
	}
}
