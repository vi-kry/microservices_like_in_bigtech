package chat

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/models"
)

func (uc *chatUsecase) SendMessage(ctx context.Context, chatID uuid.UUID, text string) (*models.Message, error) {
	msg, err := uc.repo.SaveMessage(ctx, chatID, text)
	if err != nil {
		return nil, fmt.Errorf("can't save message: %w", err)
	}

	return msg, nil
}
