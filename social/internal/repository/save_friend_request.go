package social

import (
	"context"

	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/models"
)

func (r *Repository) SaveFriendRequest(
	ctx context.Context,
	request *models.FriendRequest,
) (*models.FriendRequest, error) {
	return nil, nil
}
