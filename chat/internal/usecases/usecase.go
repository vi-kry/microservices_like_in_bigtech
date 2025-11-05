package chat

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/models"
)

// Primary ports
type ChatUsecase interface {
	// CreateDirectChat create personal chat
	CreateDirectChat(ctx context.Context, participantID uuid.UUID) (uuid.UUID, error)

	// GetChat get information about chat
	GetChat(ctx context.Context, chatID uuid.UUID) (*models.Chat, error)

	// ListUserChats get user's chats
	ListUserChats(ctx context.Context, userID uuid.UUID) ([]*models.Chat, error)

	// ListChatMembers get members of a chat
	ListChatMembers(ctx context.Context, chatID uuid.UUID) ([]uuid.UUID, error)

	// SendMessage send message
	SendMessage(ctx context.Context, chatID uuid.UUID, text string) (*models.Message, error)

	// ListMessages get message history
	ListMessages(ctx context.Context, chatID uuid.UUID, limit uint32, cursor *string) ([]*models.Message, *string, error)

	// StreamMessages get server stream for new messages
	StreamMessages(ctx context.Context, chatID uuid.UUID, sinceUnixMs time.Time) (<-chan *models.Message, error)
}

// Secondary ports for our business logic
type ChatRepository interface {
	// SaveDirectChat create new personal chat in database
	SaveDirectChat(ctx context.Context, participantID uuid.UUID) (uuid.UUID, error)

	// FetchChat fetch information about chat from database
	FetchChat(ctx context.Context, chatID uuid.UUID) (*models.Chat, error)

	// FetchUserChats fetch user's chats from database
	FetchUserChats(ctx context.Context, userID uuid.UUID) ([]*models.Chat, error)

	// FetchChatMembers fetch members of a chat from database
	//FetchChatMembers(ctx context.Context, chatID uuid.UUID) ([]uuid.UUID, error) TODO: no need?

	// SaveMessage create new message in database
	SaveMessage(ctx context.Context, chatID uuid.UUID, text string) (*models.Message, error)

	// FetchMessages get messages from database
	FetchMessages(ctx context.Context, chatID uuid.UUID, limit uint32, cursor *string) ([]*models.Message, *string, error)

	// StreamMessages subscription on new messages
	StreamMessages(ctx context.Context, chatID uuid.UUID) (<-chan *models.Message, error)

	// ExistsUserById check if user with participantID exists
	ExistsUserById(ctx context.Context, participantID uuid.UUID) (bool, error)
}

// Business logic layer errors
var (
	// ErrCheckUserExistence occurs when unable to verify if user exists
	ErrCheckUserExistence = errors.New("failed to check user existence")
)

type Deps struct {
	Repo ChatRepository
}

type chatUsecase struct {
	Deps
}

var _ ChatUsecase = (*chatUsecase)(nil)

func NewUsecase(d Deps) ChatUsecase {
	return &chatUsecase{
		Deps: d,
	}
}
