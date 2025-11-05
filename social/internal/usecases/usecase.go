package social

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/models"
)

// Primary ports
type SocialUsecase interface {
	// SendFriendRequest create friend request
	SendFriendRequest(ctx context.Context, userID uuid.UUID) (*models.FriendRequest, error)

	// ListRequests show all requests
	ListRequests(ctx context.Context, userID uuid.UUID) ([]*models.FriendRequest, error)

	// AcceptFriendRequest accept friend request
	AcceptFriendRequest(ctx context.Context, requestID uuid.UUID) (*models.FriendRequest, error)

	// DeclineFriendRequest decline friend request
	DeclineFriendRequest(ctx context.Context, requestID uuid.UUID) (*models.FriendRequest, error)

	// RemoveFriend delete friend from list
	RemoveFriend(ctx context.Context, friendID uuid.UUID) error

	// ListFriends show all user's friends
	ListFriends(ctx context.Context, userID uuid.UUID, limit uint32, cursor *string) ([]uuid.UUID, *string, error)
}

// Secondary ports for our business logic
type SocialRepository interface {
	// SaveFriendRequest save new friend request in database
	SaveFriendRequest(ctx context.Context, request *models.FriendRequest) (*models.FriendRequest, error)

	// FetchRequestList fetch request list from database
	FetchRequestList(ctx context.Context, userID uuid.UUID) ([]*models.FriendRequest, error)

	// UpdateFriendRequestStatus update friend request status in database
	UpdateFriendRequestStatus(ctx context.Context, requestID uuid.UUID, newStatus models.FriendRequestStatus) (*models.FriendRequest, error)

	// DeleteFriend delete friend from friend list
	DeleteFriend(ctx context.Context, userID, friendID uuid.UUID) error

	// FetchFriendList fetch friend list from database
	FetchFriendList(ctx context.Context, userID uuid.UUID, limit uint32, cursor *string) ([]uuid.UUID, *string, error)
}

type UserIDProvider interface {
	GetUserIDFromIncomingContext(ctx context.Context) (string, error)
}

// Business logic layer errors
var (
	// ErrCheckFriendRequestExistence occurs when unable to verify if friend request exists
	ErrCheckUserExistence = errors.New("failed to check user existence")
)

type socialUsecase struct {
	Repo SocialRepository
	UserIDProvider
}

var _ SocialUsecase = (*socialUsecase)(nil)

func NewUsecase(repo SocialRepository, up UserIDProvider) *socialUsecase {
	return &socialUsecase{
		Repo:           repo,
		UserIDProvider: up,
	}
}
