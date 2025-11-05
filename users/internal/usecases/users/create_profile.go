package users

import (
	"context"
	"fmt"
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/usecases/users/dto"
)

func (uc *userUsecase) CreateProfile(ctx context.Context, p *dto.CreateProfile) (*models.User, error) {
	exists, err := uc.repo.ExistsByNickname(ctx, p.Nickname)
	if err != nil {
		return nil, ErrCheckNicknameExistence
	}

	if exists {
		return nil, ErrNicknameAlreadyTaken
	}

	//user := newUser(p)

	userProfile, err := uc.repo.SaveUser(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("can't save user: %w", err)
	}

	return userProfile, nil
}

// TODO : no need?
//func newUser(u *dto.CreateProfile) *models.User {
//	user := &models.User{
//		ID:        u.ID,
//		Nickname:  u.Nickname,
//		Bio:       *u.Bio,
//		AvatarURL: *u.AvatarURL,
//		CreatedAt: time.Now(),
//		UpdatedAt: time.Now(),
//	}
//
//	if u.Bio != nil {
//		user.Bio = *u.Bio
//	}
//
//	if u.AvatarURL != nil {
//		user.AvatarURL = *u.AvatarURL
//	}
//
//	return user
//}
