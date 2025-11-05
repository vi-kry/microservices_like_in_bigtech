package chat

import (
	"context"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/models"
)

func (r *Repository) FetchChat(_ context.Context, _ uuid.UUID) (*models.Chat, error) {
	return nil, nil
}
