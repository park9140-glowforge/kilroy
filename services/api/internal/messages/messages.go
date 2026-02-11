package messages

import (
	"os"

	pb "gf-software-factory/services/api/pkg/agent_messages"
	"google.golang.org/protobuf/proto"
)

func WriteMessage(path string, msg *pb.AgentMessage) error {
	data, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func ReadMessage(path string) (*pb.AgentMessage, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var msg pb.AgentMessage
	if err := proto.Unmarshal(data, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}
