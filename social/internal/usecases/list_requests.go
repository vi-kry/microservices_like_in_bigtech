package social

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/models"
)

func (uc *socialUsecase) ListRequests(ctx context.Context, userID uuid.UUID) ([]*models.FriendRequest, error) {
	requestList, err := uc.Repo.FetchRequestList(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("can't fetch request list: %w", err)
	}

	return requestList, nil
}
