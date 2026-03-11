package grpc

import (
	"context"

	"github.com/DekuMidBak/grpc-chat-service/internal/service"
	"github.com/DekuMidBak/grpc-chat-service/proto"
)

type ChatServer struct {
	proto.UnimplementedChatServiceServer
	svc *service.ChatService
}

func NewChatServer(svc *service.ChatService) *ChatServer {
	return &ChatServer{svc: svc}
}

func (s *ChatServer) SendMessage(ctx context.Context, req *proto.SendMessageRequest) (*proto.SendMessageResponse, error) {
	msg, err := s.svc.SendMessage(ctx, req.Username, req.Text)
	if err != nil {
		return nil, err
	}
	return &proto.SendMessageResponse{Message: msg}, nil
}

func (s *ChatServer) GetMessages(ctx context.Context, req *proto.GetMessagesRequest) (*proto.GetMessagesResponse, error) {
	messages, err := s.svc.ListMessages(ctx, int32(req.Limit))
	if err != nil {
		return nil, err
	}
	return &proto.GetMessagesResponse{Messages: messages}, nil
}
