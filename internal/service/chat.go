package service

import (
	"context"

	"github.com/DekuMidBak/grpc-chat-service/internal/repository"
	"github.com/DekuMidBak/grpc-chat-service/proto"
)

type ChatService struct {
	repo *repository.MessageRepository
}

func NewChatService(repo *repository.MessageRepository) *ChatService {
	return &ChatService{repo: repo}
}

func (s *ChatService) SendMessage(ctx context.Context, username, text string) (*proto.Message, error) {
	return s.repo.Save(ctx, username, text)
}

func (s *ChatService) ListMessages(ctx context.Context, limit int32) ([]*proto.Message, error) {
	return s.repo.List(ctx, limit)
}