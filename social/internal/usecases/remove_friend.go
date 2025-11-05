package social

import (
	"context"
	"fmt"

	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/models"

	"github.com/google/uuid"
)

func (uc *socialUsecase) RemoveFriend(ctx context.Context, friendID uuid.UUID) error {
	userID, err := uc.GetUserIDFromIncomingContext(ctx)
	if err != nil {
		return models.ErrUnauthenticated
	}

	err = uc.Repo.DeleteFriend(ctx, uuid.MustParse(userID), friendID)
	if err != nil {
		return fmt.Errorf("can't delete friend: %w", err)
	}

	return nil
}
