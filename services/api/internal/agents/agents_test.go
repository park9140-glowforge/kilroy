package agents

import (
	"os"
	"path/filepath"
	"testing"

	"gf-software-factory/services/api/pkg/agent_messages"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestEnsureAgent(t *testing.T) {
	// Create a temp root dir for agents
	tmpDir, err := os.MkdirTemp("", "agents_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	manager := NewAgentManager(tmpDir)
	agentID := "test-agent-1"

	err = manager.EnsureAgent(agentID)
	if err != nil {
		t.Fatalf("EnsureAgent failed: %v", err)
	}

	// Verify directories exist
	expectedDirs := []string{
		"", // root
		"messages/inbox",
		"messages/outbox",
		"messages/processing",
		"messages/done",
	}

	for _, dir := range expectedDirs {
		path := filepath.Join(tmpDir, agentID, dir)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("Directory %s does not exist: %v", path, err)
		} else if !info.IsDir() {
			t.Errorf("Path %s is not a directory", path)
		}
	}

	// Verify memory.md exists
	memoryPath := filepath.Join(tmpDir, agentID, "memory.md")
	if _, err := os.Stat(memoryPath); os.IsNotExist(err) {
		t.Error("memory.md does not exist")
	}
}

func TestWorkflow(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "agents_test_workflow")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	manager := NewAgentManager(tmpDir)
	agentID := "worker-agent"

	if err := manager.EnsureAgent(agentID); err != nil {
		t.Fatal(err)
	}

	// 1. Dispatch a message
	msg := &agent_messages.AgentMessage{
		MessageId:   "msg-123",
		FromAgentId: "user",
		ToAgentId:   agentID,
		Payload:     "Hello agent",
		CreatedAt:   timestamppb.Now(),
	}

	if err := manager.DispatchMessage(msg); err != nil {
		t.Fatalf("DispatchMessage failed: %v", err)
	}

	// Verify it's in inbox
	inboxPath := filepath.Join(tmpDir, agentID, "messages/inbox", "msg-123.pb")
	if _, err := os.Stat(inboxPath); os.IsNotExist(err) {
		t.Fatal("Message not found in inbox")
	}

	// 2. Scan inbox (should pick it up and move to processing)
	foundMsg, err := manager.ScanInbox(agentID)
	if err != nil {
		t.Fatalf("ScanInbox failed: %v", err)
	}
	if foundMsg == nil {
		t.Fatal("ScanInbox returned nil, expected message")
	}
	if foundMsg.MessageId != msg.MessageId {
		t.Errorf("Expected msg ID %s, got %s", msg.MessageId, foundMsg.MessageId)
	}

	// Verify it's in processing
	processingPath := filepath.Join(tmpDir, agentID, "messages/processing", "msg-123.pb")
	if _, err := os.Stat(processingPath); os.IsNotExist(err) {
		t.Error("Message not found in processing folder")
	}

	// Verify gone from inbox
	if _, err := os.Stat(inboxPath); !os.IsNotExist(err) {
		t.Error("Message still exists in inbox")
	}
}
