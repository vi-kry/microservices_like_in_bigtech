package social

import (
	"context"

	"github.com/google/uuid"
)

func (r *Repository) FetchFriendList(
	_ context.Context,
	_ uuid.UUID,
	_ uint32,
	_ *string,
) ([]uuid.UUID, *string, error) {

	return nil, nil, nil
}
