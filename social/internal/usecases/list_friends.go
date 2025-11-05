package social

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (uc *socialUsecase) ListFriends(
	ctx context.Context,
	userID uuid.UUID,
	limit uint32,
	cursor *string,
) ([]uuid.UUID, *string, error) {
	friendList, nextCursor, err := uc.Repo.FetchFriendList(ctx, userID, limit, cursor)
	if err != nil {
		return nil, nil, fmt.Errorf("can't fetch friend list: %w", err)
	}

	return friendList, nextCursor, nil
}
