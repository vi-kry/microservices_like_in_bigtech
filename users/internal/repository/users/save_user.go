package users

import (
	"context"

	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/usecases/users/dto"
)

func (r *Repository) SaveUser(_ context.Context, _ *dto.CreateProfile) (*models.User, error) {
	return &models.User{}, nil
}
