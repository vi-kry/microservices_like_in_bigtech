package chat

import (
	"context"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/models"
)

func (r *Repository) FetchMessages(_ context.Context, _ uuid.UUID, _ uint32, _ *string) ([]*models.Message, *string, error) {
	return nil, nil, nil
}
