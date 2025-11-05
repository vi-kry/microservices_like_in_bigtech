package chat

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/models"
)

func (uc *chatUsecase) CreateDirectChat(ctx context.Context, participantID uuid.UUID) (uuid.UUID, error) {
	exists, err := uc.repo.ExistsUserById(ctx, participantID)
	if err != nil {
		return uuid.Nil, ErrCheckUserExistence
	}

	if !exists {
		return uuid.Nil, fmt.Errorf("user with ID %v doesn't exist: %w", participantID, models.ErrNotFound)
	}

	chatID, err := uc.repo.SaveDirectChat(ctx, participantID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("can't save direct chat: %w", err)
	}

	return chatID, nil
}
