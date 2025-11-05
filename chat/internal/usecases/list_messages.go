package chat

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/models"
)

func (uc *chatUsecase) ListMessages(ctx context.Context, chatID uuid.UUID, limit uint32, cursor *string) ([]*models.Message, *string, error) {
	msgs, nextCursor, err := uc.repo.FetchMessages(ctx, chatID, limit, cursor)
	if err != nil {
		return nil, nil, fmt.Errorf("can't fetch messages from chat %s: %w", chatID.String(), err)
	}

	return msgs, nextCursor, nil
}
