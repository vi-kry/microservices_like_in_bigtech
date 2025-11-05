package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func (h *Handler) GetProfileByNickname(ctx context.Context, req *pb.GetProfileByNicknameRequest) (*pb.GetProfileByNicknameResponse, error) {
	userProfile, err := h.UsersUsecase.GetProfileByNickname(ctx, req.Nickname)
	if err != nil {
		return nil, err
	}

	userProfileToPb := modelsUserProfileToPb(userProfile)

	return &pb.GetProfileByNicknameResponse{
		UserProfile: userProfileToPb,
	}, nil
}
