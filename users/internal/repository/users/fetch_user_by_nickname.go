package users

import (
	"context"

	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
)

func (r *Repository) FetchUserByNickname(_ context.Context, _ string) (*models.User, error) {
	return &models.User{}, nil
}
