package users

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/usecases/users/dto"
)

// Primary ports
type UserUsecase interface {
	// CreateProfile create user profile
	CreateProfile(ctx context.Context, p *dto.CreateProfile) (*models.User, error)

	// GetProfileById get user profile by ID
	GetProfileById(ctx context.Context, id uuid.UUID) (*models.User, error)

	// GetProfileByNickname get user profile by nickname
	GetProfileByNickname(ctx context.Context, nickname string) (*models.User, error)

	// SearchByNickname search user profile by nickname
	SearchByNickname(ctx context.Context, p *dto.SearchByNickname) ([]*models.User, error)

	// UpdateProfile update user profile
	UpdateProfile(ctx context.Context, p *dto.UpdateProfile) (*models.User, error)
}

// Secondary ports for our business logic
type UserRepository interface {
	// SaveUser create new user profile in database
	SaveUser(ctx context.Context, u *dto.CreateProfile) (*models.User, error)

	// UpdateUser update user profile in database
	UpdateUser(ctx context.Context, u *dto.UpdateProfile) (*models.User, error)

	// FetchUserById fetch user profile by ID from database
	FetchUserById(ctx context.Context, id uuid.UUID) (*models.User, error)

	// FetchUserByNickname fetch user profile by nickname from database
	FetchUserByNickname(ctx context.Context, nickname string) (*models.User, error)

	// FetchUserListByNickname fetch user profile list by nickname from database
	FetchUserListByNickname(ctx context.Context, query string, limit uint32) ([]*models.User, error)

	// ExistsByNickname check nickname availability
	ExistsByNickname(ctx context.Context, nickname string) (bool, error)

	// ExistsById check user existence by id
	ExistsById(ctx context.Context, id uuid.UUID) (bool, error)
}

// Business logic layer errors
var (
	// ErrCheckNicknameExistence occurs when unable to verify if nickname exists
	ErrCheckNicknameExistence = errors.New("failed to check nickname existence")

	// ErrNicknameAlreadyTaken user nickname already exists
	ErrNicknameAlreadyTaken = errors.New("nickname is already taken")

	// ErrInvalidNickname user nickname has invalid format // TODO: add somewhere
	ErrInvalidNickname = errors.New("invalid nickname")
)

type userUsecase struct {
	repo UserRepository
}

// Interface compile-time verification
var _ UserUsecase = (*userUsecase)(nil)

func NewUsecase(repo UserRepository) *userUsecase {
	return &userUsecase{
		repo: repo,
	}
}
