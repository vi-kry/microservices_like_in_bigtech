package handler_grpc

import (
	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/models"
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/usecases/users/dto"
	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func newProfileFromPbCreateProfileRequest(pb *pb.CreateProfileRequest) *dto.CreateProfile {
	createProfileInfo := &dto.CreateProfile{
		ID:        uuid.MustParse(pb.UserId),
		Nickname:  pb.Nickname,
		Bio:       pb.Bio,
		AvatarURL: pb.AvatarUrl,
	}

	return createProfileInfo
}

func paramsFromPbSearchByNicknameRequest(pb *pb.SearchByNicknameRequest) *dto.SearchByNickname {
	return &dto.SearchByNickname{
		Query: pb.Query,
		Limit: pb.Limit,
	}
}

func newProfileFromPbUpdateProfileRequest(pb *pb.UpdateProfileRequest) *dto.UpdateProfile {
	updateProfileInfo := &dto.UpdateProfile{
		ID:        uuid.MustParse(pb.UserId),
		Nickname:  pb.Nickname,
		Bio:       pb.Bio,
		AvatarURL: pb.AvatarUrl,
	}

	return updateProfileInfo
}

func modelsUserProfileToPb(user *models.User) *pb.UserProfile {
	if user == nil {
		return nil
	}

	return &pb.UserProfile{
		UserId:    user.ID.String(),
		Nickname:  user.Nickname,
		Bio:       &user.Bio,
		AvatarUrl: &user.AvatarURL,
	}
}

func modelsUserProfilesToPb(users []*models.User) []*pb.UserProfile {
	if users == nil {
		return nil
	}

	userProfiles := make([]*pb.UserProfile, 0, len(users))

	for i, v := range users {
		userProfiles[i] = &pb.UserProfile{
			UserId:    v.ID.String(),
			Nickname:  v.Nickname,
			Bio:       &v.Bio,
			AvatarUrl: &v.AvatarURL,
		}
	}

	return userProfiles
}
