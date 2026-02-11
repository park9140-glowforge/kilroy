package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"gf-software-factory/services/api/internal/agents"
	"gf-software-factory/services/api/internal/events"
	"gf-software-factory/services/api/pkg/agent_messages"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Poller polls Mailpit's HTTP API for new messages and routes them
// to agent inboxes via the AgentManager.
type Poller struct {
	mailpitURL   string
	agentManager *agents.AgentManager
	eventStream  *events.Stream
	interval     time.Duration
	stopCh       chan struct{}
}

// NewPoller creates a new Mailpit poller.
func NewPoller(mailpitURL string, agentMgr *agents.AgentManager, interval time.Duration) *Poller {
	return &Poller{
		mailpitURL:   strings.TrimRight(mailpitURL, "/"),
		agentManager: agentMgr,
		interval:     interval,
		stopCh:       make(chan struct{}),
	}
}

// SetEventStream wires a global event stream for email activity.
func (p *Poller) SetEventStream(stream *events.Stream) {
	p.eventStream = stream
}

// Start begins the polling loop in a background goroutine.
// It will stop when Stop() is called or the context is cancelled.
func (p *Poller) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(p.interval)
		defer ticker.Stop()

		// Run an initial poll immediately.
		if err := p.poll(ctx); err != nil {
			log.Printf("email poller: initial poll error: %v", err)
		}

		for {
			select {
			case <-ticker.C:
				if err := p.poll(ctx); err != nil {
					log.Printf("email poller: poll error: %v", err)
				}
			case <-p.stopCh:
				return
			case <-ctx.Done():
				return
			}
		}
	}()
}

// Stop signals the polling goroutine to exit.
func (p *Poller) Stop() {
	close(p.stopCh)
}

// mailpitMessageSummary represents a message in the Mailpit list response.
type mailpitMessageSummary struct {
	ID      string             `json:"ID"`
	From    mailpitAddress     `json:"From"`
	To      []mailpitAddress   `json:"To"`
	Subject string             `json:"Subject"`
	Snippet string             `json:"Snippet"`
}

type mailpitAddress struct {
	Address string `json:"Address"`
}

type mailpitListResponse struct {
	Messages []mailpitMessageSummary `json:"messages"`
	Total    int                     `json:"total"`
}

// mailpitFullMessage represents the full message returned by GET /api/v1/message/{id}.
type mailpitFullMessage struct {
	ID      string           `json:"ID"`
	From    mailpitAddress   `json:"From"`
	To      []mailpitAddress `json:"To"`
	Subject string           `json:"Subject"`
	Text    string           `json:"Text"`
}

// mailpitDeleteRequest is the body for DELETE /api/v1/messages.
type mailpitDeleteRequest struct {
	IDs []string `json:"IDs"`
}

// poll performs a single poll cycle: list messages, route each to the
// appropriate agent, and delete processed messages.
func (p *Poller) poll(ctx context.Context) error {
	messages, err := p.listMessages(ctx)
	if err != nil {
		return fmt.Errorf("listing messages: %w", err)
	}

	for _, msg := range messages {
		if err := p.processMessage(ctx, msg); err != nil {
			log.Printf("email poller: failed to process message %s: %v", msg.ID, err)
			// Continue processing other messages even if one fails.
			continue
		}
	}

	return nil
}

// listMessages fetches the current message list from Mailpit.
func (p *Poller) listMessages(ctx context.Context) ([]mailpitMessageSummary, error) {
	url := p.mailpitURL + "/api/v1/messages"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching messages: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var listResp mailpitListResponse
	if err := json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return listResp.Messages, nil
}

// processMessage routes a single email to the matching agent inbox and
// deletes it from Mailpit on success.
func (p *Poller) processMessage(ctx context.Context, msg mailpitMessageSummary) error {
	// Determine the target agent from the To address.
	agentID := extractAgentID(msg.To)
	if agentID == "" {
		log.Printf("email poller: message %s has no factory.local recipient, skipping", msg.ID)
		return nil
	}

	// Fetch the full message body.
	fullMsg, err := p.fetchFullMessage(ctx, msg.ID)
	if err != nil {
		return fmt.Errorf("fetching full message: %w", err)
	}

	// Build the AgentMessage proto.
	agentMsg := &agent_messages.AgentMessage{
		MessageId:   uuid.New().String(),
		FromAgentId: msg.From.Address,
		ToAgentId:   agentID,
		CreatedAt:   timestamppb.Now(),
		Payload:     fullMsg.Text,
		MessageType: "email",
	}

	// Ensure the target agent directory structure exists.
	if err := p.agentManager.EnsureAgent(agentID); err != nil {
		return fmt.Errorf("ensuring agent %s: %w", agentID, err)
	}

	// Dispatch to the agent's inbox.
	if err := p.agentManager.DispatchMessage(agentMsg); err != nil {
		return fmt.Errorf("dispatching message to agent %s: %w", agentID, err)
	}

	if p.eventStream != nil {
		p.eventStream.Emit(events.Event{
			Type:        "email_received",
			EmailFrom:   msg.From.Address,
			EmailTo:     strings.Join(extractEmails(msg.To), ", "),
			Subject:     msg.Subject,
			MessageID:   msg.ID,
			ToAgentID:   agentID,
			Message:     fullMsg.Text,
			FromAgentID: msg.From.Address,
		})
		p.eventStream.Emit(events.Event{
			Type:        "agent_message_dispatched",
			FromAgentID: msg.From.Address,
			ToAgentID:   agentID,
			MessageID:   agentMsg.MessageId,
			Message:     fullMsg.Text,
		})
	}

	// Delete the processed message from Mailpit.
	if err := p.deleteMessages(ctx, []string{msg.ID}); err != nil {
		return fmt.Errorf("deleting message %s: %w", msg.ID, err)
	}

	log.Printf("email poller: routed message %s from %s to agent %s", msg.ID, msg.From.Address, agentID)
	return nil
}

func extractEmails(addrs []mailpitAddress) []string {
	emails := make([]string, 0, len(addrs))
	for _, addr := range addrs {
		if addr.Address != "" {
			emails = append(emails, addr.Address)
		}
	}
	return emails
}

// fetchFullMessage retrieves the complete message (including body) from Mailpit.
func (p *Poller) fetchFullMessage(ctx context.Context, id string) (*mailpitFullMessage, error) {
	url := p.mailpitURL + "/api/v1/message/" + id

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching message %s: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var fullMsg mailpitFullMessage
	if err := json.NewDecoder(resp.Body).Decode(&fullMsg); err != nil {
		return nil, fmt.Errorf("decoding message %s: %w", id, err)
	}

	return &fullMsg, nil
}

// deleteMessages removes the specified messages from Mailpit.
func (p *Poller) deleteMessages(ctx context.Context, ids []string) error {
	url := p.mailpitURL + "/api/v1/messages"

	body, err := json.Marshal(mailpitDeleteRequest{IDs: ids})
	if err != nil {
		return fmt.Errorf("marshaling delete request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creating delete request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("deleting messages: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected delete status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// extractAgentID parses the To addresses looking for a recipient matching
// {agent-id}@factory.local and returns the agent-id portion.
// Returns an empty string if no matching address is found.
func extractAgentID(recipients []mailpitAddress) string {
	for _, addr := range recipients {
		lower := strings.ToLower(addr.Address)
		if strings.HasSuffix(lower, "@factory.local") {
			// Extract the local part before @factory.local
			parts := strings.SplitN(lower, "@", 2)
			if len(parts) == 2 && parts[0] != "" {
				return parts[0]
			}
		}
	}
	return ""
}
