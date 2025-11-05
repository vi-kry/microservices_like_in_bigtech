package chat

import (
	"context"

	"github.com/google/uuid"
)

func (r *Repository) ExistsUserById(_ context.Context, _ uuid.UUID) (bool, error) {
	return false, nil
}
