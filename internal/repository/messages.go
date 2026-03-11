package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/DekuMidBak/grpc-chat-service/proto"
)

type MessageRepository struct {
	db *pgxpool.Pool
}

func NewMessageRepository(db *pgxpool.Pool) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) Save(ctx context.Context, username, text string) (*proto.Message, error) {
	createdAt := time.Now().Unix()

	var id int64
	err := r.db.QueryRow(ctx,
		"INSERT INTO messages (username, text, created_at) VALUES ($1, $2, $3) RETURNING id",
		username, text, createdAt,
	).Scan(&id)
	if err != nil {
		return nil, err
	}

	return &proto.Message{
		Id:        id,
		Username:  username,
		Text:      text,
		CreatedAt: createdAt,
	}, nil
}

func (r *MessageRepository) List(ctx context.Context, limit int32) ([]*proto.Message, error) {
	rows, err := r.db.Query(ctx,
		"SELECT id, username, text, created_at FROM messages ORDER BY created_at DESC LIMIT $1",
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*proto.Message
	for rows.Next() {
		var m proto.Message
		if err := rows.Scan(&m.Id, &m.Username, &m.Text, &m.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, &m)
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}