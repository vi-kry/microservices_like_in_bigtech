package users

import (
	"context"
	"fmt"

	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
)

func (uc *userUsecase) GetProfileByNickname(ctx context.Context, nickname string) (*models.User, error) {
	userProfile, err := uc.repo.FetchUserByNickname(ctx, nickname)
	if err != nil {
		return nil, fmt.Errorf("can't fetch user profile by nickname from DB: %w", err)
	}

	return userProfile, nil
}
