package chat

import (
	"context"

	"github.com/google/uuid"
)

func (r *Repository) SaveDirectChat(_ context.Context, _ uuid.UUID) (uuid.UUID, error) {
	return uuid.Nil, nil
}
