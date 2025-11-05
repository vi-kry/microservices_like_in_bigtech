package chat

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/models"
)

func (uc *chatUsecase) StreamMessages(ctx context.Context, chatID uuid.UUID, sinceUnixMs time.Time) (<-chan *models.Message, error) {
	_, err := uc.GetChat(ctx, chatID)
	if err != nil {
		return nil, err
	}

	const (
		chanBufferSize      = 10
		messageHistoryLimit = 50
	)

	msgCh := make(chan *models.Message, chanBufferSize)

	go func() {
		defer close(msgCh)

		// If got time mark, then get message history
		if sinceUnixMs.Unix() != 0 {
			lastMessageTime := sinceUnixMs.String()

			res, errGetMessages := uc.repo.FetchMessages(ctx, chatID, messageHistoryLimit, &lastMessageTime)
			if errGetMessages != nil {
				log.Printf("GetMessages error: %s", errGetMessages)
				return
			}
			for _, m := range res {
				select {
				case msgCh <- m:
				case <-ctx.Done():
					return
				}
			}
		}

		// Subscription on new messages
		streamSh, errStreamMessages := uc.repo.StreamMessages(ctx, chatID)
		if errStreamMessages != nil {
			log.Printf("StreamMessages error: %s", errStreamMessages)

			return
		}

		for {
			select {
			case msg, ok := <-streamSh:
				if !ok {
					return
				}
				select {
				case msgCh <- msg:
				case <-ctx.Done():
					return
				}
			case <-ctx.Done():
				return
			}
		}

	}()

	return msgCh, nil
}
