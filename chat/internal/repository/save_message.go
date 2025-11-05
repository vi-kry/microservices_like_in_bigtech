package chat

import (
	"context"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/models"
)

func (r *Repository) SaveMessage(_ context.Context, _ uuid.UUID, _ string) (*models.Message, error) {
	return nil, nil
}
