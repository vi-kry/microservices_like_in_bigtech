package users

import (
	"context"
	"fmt"
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/usecases/users/dto"

	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
)

func (uc *userUsecase) SearchByNickname(ctx context.Context, p *dto.SearchByNickname) ([]*models.User, error) {
	const api = "users.usecase.SearchByNickname"

	const searchDefaultLimit = 10
	if p.Limit == 0 {
		p.Limit = searchDefaultLimit
	}

	userProfileList, err := uc.repo.FetchUserListByNickname(ctx, p.Query, p.Limit)
	if err != nil {
		return nil, fmt.Errorf("can't search users by nickname: %w", err)
	}

	if len(userProfileList) == 0 {
		return nil, fmt.Errorf("%s: profile with query name '%s': %w", api, p.Query, models.ErrNotFound)
	}

	return userProfileList, nil
}
