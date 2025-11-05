package users

import (
	"context"

	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
)

func (r *Repository) FetchUserListByNickname(_ context.Context, _ string, _ uint32) ([]*models.User, error) {
	users := make([]*models.User, 0)

	return users, nil
}
