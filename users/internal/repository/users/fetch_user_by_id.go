package users

import (
	"context"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
)

func (r *Repository) FetchUserById(_ context.Context, _ uuid.UUID) (*models.User, error) {
	return &models.User{}, nil
}
