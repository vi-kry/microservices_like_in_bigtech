package chat

import (
	"context"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/models"
)

func (uc *chatUsecase) ListUserChats(ctx context.Context, userID uuid.UUID) ([]*models.Chat, error) {
	chats, err := uc.repo.FetchUserChats(ctx, userID)
	if err != nil {
		return nil, err
	}

	return chats, nil
}
