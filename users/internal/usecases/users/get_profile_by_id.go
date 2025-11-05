package users

import (
	"context"
	"fmt"
	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
)

func (uc *userUsecase) GetProfileById(ctx context.Context, id uuid.UUID) (*models.User, error) {
	userProfile, err := uc.repo.FetchUserById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("can't fetch user profile by ID from DB: %w", err)
	}

	return userProfile, nil
}
