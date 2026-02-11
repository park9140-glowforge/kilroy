package agents

import (
	"os"
	"path/filepath"
	"strings"

	"gf-software-factory/services/api/pkg/agent_messages"
	"google.golang.org/protobuf/proto"
)

type AgentManager struct {
	rootDir string
}

func NewAgentManager(rootDir string) *AgentManager {
	return &AgentManager{rootDir: rootDir}
}

func (m *AgentManager) EnsureAgent(agentID string) error {
	baseDir := filepath.Join(m.rootDir, agentID)
	dirs := []string{
		"messages/inbox",
		"messages/outbox",
		"messages/processing",
		"messages/done",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(baseDir, dir), 0755); err != nil {
			return err
		}
	}

	memoryPath := filepath.Join(baseDir, "memory.md")
	if _, err := os.Stat(memoryPath); os.IsNotExist(err) {
		if err := os.WriteFile(memoryPath, []byte("# Agent Memory\n"), 0644); err != nil {
			return err
		}
	}

	return nil
}

func (m *AgentManager) DispatchMessage(msg *agent_messages.AgentMessage) error {
	data, err := proto.Marshal(msg)
	if err != nil {
		return err
	}

	// Ensure destination directory exists - defensive programming
	inboxDir := filepath.Join(m.rootDir, msg.ToAgentId, "messages/inbox")
	if err := os.MkdirAll(inboxDir, 0755); err != nil {
		return err
	}

	filename := msg.MessageId + ".pb"
	path := filepath.Join(inboxDir, filename)
	
	return os.WriteFile(path, data, 0644)
}

func (m *AgentManager) ScanInbox(agentID string) (*agent_messages.AgentMessage, error) {
	inboxDir := filepath.Join(m.rootDir, agentID, "messages/inbox")
	files, err := os.ReadDir(inboxDir)
	if err != nil {
		// If directory doesn't exist, just return nil (no messages)
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		oldPath := filepath.Join(inboxDir, file.Name())
		// Ensure processing directory exists
		processingDir := filepath.Join(m.rootDir, agentID, "messages/processing")
		if err := os.MkdirAll(processingDir, 0755); err != nil {
			return nil, err
		}
		
		newPath := filepath.Join(processingDir, file.Name())

		if err := os.Rename(oldPath, newPath); err != nil {
			return nil, err
		}

		data, err := os.ReadFile(newPath)
		if err != nil {
			return nil, err
		}

		var msg agent_messages.AgentMessage
		if err := proto.Unmarshal(data, &msg); err != nil {
			return nil, err
		}

		return &msg, nil
	}

	return nil, nil
}

func (m *AgentManager) ListAgents() ([]string, error) {
	entries, err := os.ReadDir(m.rootDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var agents []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			agents = append(agents, e.Name())
		}
	}
	return agents, nil
}

func (m *AgentManager) ListMessages(agentID string) ([]map[string]string, error) {
	inboxDir := filepath.Join(m.rootDir, agentID, "messages/inbox")
	files, err := os.ReadDir(inboxDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var messages []map[string]string
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(inboxDir, file.Name()))
		if err != nil {
			continue
		}
		var msg agent_messages.AgentMessage
		if err := proto.Unmarshal(data, &msg); err != nil {
			continue
		}
		messages = append(messages, map[string]string{
			"id":   msg.MessageId,
			"from": msg.FromAgentId,
			"to":   msg.ToAgentId,
			"body": msg.Payload,
			"type": msg.MessageType,
		})
	}
	return messages, nil
}

func (m *AgentManager) MarkMessageDone(agentID, messageID string) error {
	processingDir := filepath.Join(m.rootDir, agentID, "messages/processing")
	doneDir := filepath.Join(m.rootDir, agentID, "messages/done")

	if err := os.MkdirAll(doneDir, 0755); err != nil {
		return err
	}

	filename := messageID + ".pb"
	oldPath := filepath.Join(processingDir, filename)
	newPath := filepath.Join(doneDir, filename)

	return os.Rename(oldPath, newPath)
}
