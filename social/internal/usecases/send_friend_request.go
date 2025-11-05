package social

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/models"
)

func (uc *socialUsecase) SendFriendRequest(
	ctx context.Context,
	userID uuid.UUID,
) (*models.FriendRequest, error) {

	id, err := uc.GetUserIDFromIncomingContext(ctx)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	if id == userID.String() {
		return nil, fmt.Errorf("user can't send request to himself: %w", models.ErrInvalidArgument)
	}

	newFriendRequest := &models.FriendRequest{
		ID:        uuid.New(),
		Status:    models.FriendRequestStatusPending,
		FromUser:  uuid.MustParse(id),
		ToUser:    userID,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	fr, err := uc.Repo.SaveFriendRequest(ctx, newFriendRequest)
	if err != nil {
		return nil, fmt.Errorf("can't save friend request: %w", err)
	}

	return fr, nil
}
