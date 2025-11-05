package social

import (
	"context"
	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/models"
)

func (r *Repository) UpdateFriendRequestStatus(
	ctx context.Context,
	requestID uuid.UUID,
	newStatus models.FriendRequestStatus,
) (*models.FriendRequest, error) {
	return nil, nil
}
