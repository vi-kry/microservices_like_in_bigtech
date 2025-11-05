package users

import (
	"context"

	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/usecases/users/dto"
)

func (r *Repository) UpdateUser(_ context.Context, _ *dto.UpdateProfile) (*models.User, error) {
	return &models.User{}, nil
}
