package social

import (
	"context"

	"github.com/google/uuid"
)

func (r *Repository) DeleteFriend(ctx context.Context, userID, friendID uuid.UUID) error {
	return nil
}
