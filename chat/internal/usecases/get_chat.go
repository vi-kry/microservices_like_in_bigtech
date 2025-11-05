package chat

import (
	"context"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/models"
)

func (uc *chatUsecase) GetChat(ctx context.Context, chatID uuid.UUID) (*models.Chat, error) {
	chat, err := uc.repo.FetchChat(ctx, chatID)
	if err != nil {
		return nil, models.ErrNotFound
	}

	return chat, nil
}
