package social

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/models"
)

func (uc *socialUsecase) AcceptFriendRequest(
	ctx context.Context,
	requestID uuid.UUID,
) (*models.FriendRequest, error) {
	fr, err := uc.Repo.UpdateFriendRequestStatus(ctx, requestID, models.FriendRequestStatusAccepted)
	if err != nil {
		return nil, fmt.Errorf("can't update friend request status: %w", err)
	}

	return fr, err
}
