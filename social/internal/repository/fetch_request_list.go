package social

import (
	"context"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/models"
)

func (r *Repository) FetchRequestList(ctx context.Context, userID uuid.UUID) ([]*models.FriendRequest, error) {
	return nil, nil
}
