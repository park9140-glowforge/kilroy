package messages

import (
	"os"
	"path/filepath"
	"testing"
	pb "gf-software-factory/services/api/pkg/agent_messages"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestAgentMessage_Serialization(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "messages_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	filePath := filepath.Join(tmpDir, "test_message.pb")

	// Create a sample message
	originalMsg := &pb.AgentMessage{
		MessageId:   "msg-123",
		FromAgentId: "agent-a",
		ToAgentId:   "agent-b",
		CreatedAt:   timestamppb.Now(),
		Payload:     `{"task": "do something"}`,
		MessageType: "TASK_ASSIGNMENT",
	}

	// Test WriteMessage
	err = WriteMessage(filePath, originalMsg)
	if err != nil {
		t.Fatalf("WriteMessage failed: %v", err)
	}

	// Test ReadMessage
	readMsg, err := ReadMessage(filePath)
	if err != nil {
		t.Fatalf("ReadMessage failed: %v", err)
	}

	// Verify fields
	if readMsg.MessageId != originalMsg.MessageId {
		t.Errorf("Expected MessageId %s, got %s", originalMsg.MessageId, readMsg.MessageId)
	}
	if readMsg.FromAgentId != originalMsg.FromAgentId {
		t.Errorf("Expected FromAgentId %s, got %s", originalMsg.FromAgentId, readMsg.FromAgentId)
	}
	if readMsg.ToAgentId != originalMsg.ToAgentId {
		t.Errorf("Expected ToAgentId %s, got %s", originalMsg.ToAgentId, readMsg.ToAgentId)
	}
	if readMsg.Payload != originalMsg.Payload {
		t.Errorf("Expected Payload %s, got %s", originalMsg.Payload, readMsg.Payload)
	}
	if !readMsg.CreatedAt.AsTime().Equal(originalMsg.CreatedAt.AsTime()) {
		t.Errorf("Expected CreatedAt %v, got %v", originalMsg.CreatedAt.AsTime(), readMsg.CreatedAt.AsTime())
	}
}
