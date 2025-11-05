package users

import (
	"context"

	"github.com/google/uuid"
)

func (r *Repository) ExistsById(_ context.Context, _ uuid.UUID) (bool, error) {
	return true, nil
}
