package users

import (
	"context"
	"fmt"
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/usecases/users/dto"
)

func (uc *userUsecase) UpdateProfile(ctx context.Context, p *dto.UpdateProfile) (*models.User, error) {
	exists, err := uc.repo.ExistsById(ctx, p.ID)
	if err != nil {
		return nil, ErrCheckNicknameExistence
	}

	if !exists {
		return nil, fmt.Errorf("can't update profile: %w", models.ErrNotFound)
	}

	//updatedUser := updateUser(p)

	userProfile, err := uc.repo.UpdateUser(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("can't update user: %w", err)
	}

	return userProfile, nil
}

// TODO: no need?
//func updateUser(u *dto.UpdateProfile) *models.User {
//	user := &models.User{
//		ID:        u.ID,
//		CreatedAt: time.Now(),
//		UpdatedAt: time.Now(),
//	}
//
//	if u.Nickname != nil {
//		user.Nickname = *u.Nickname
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
