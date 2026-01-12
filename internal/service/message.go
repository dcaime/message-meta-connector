package service

import (
	"context"

	"github.com/biteminds/msg-meta-conn/internal/models"
	"github.com/biteminds/msg-meta-conn/internal/repository"
)

type MessageService interface {
	CreateMessage(ctx context.Context, m models.Message) (models.Message, error)
}

type message struct {
	repo repository.MessageRepository
}

func NewMessageService(r repository.MessageRepository) *message {
	return &message{
		repo: r,
	}
}

func (r *message) CreateMessage(ctx context.Context, m models.Message) (models.Message, error) {
	return r.repo.Create(ctx, m)
}
