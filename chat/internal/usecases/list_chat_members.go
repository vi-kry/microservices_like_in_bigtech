package chat

import (
	"context"

	"github.com/google/uuid"
)

func (uc *chatUsecase) ListChatMembers(ctx context.Context, chatID uuid.UUID) ([]uuid.UUID, error) {
	chat, err := uc.repo.FetchChat(ctx, chatID)
	if err != nil {
		return nil, err
	}

	return chat.Members, nil
}
