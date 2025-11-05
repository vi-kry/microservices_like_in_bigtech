package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func (h *Handler) SearchByNickname(ctx context.Context, req *pb.SearchByNicknameRequest) (*pb.SearchByNicknameResponse, error) {
	params := paramsFromPbSearchByNicknameRequest(req)

	userProfiles, err := h.UsersUsecase.SearchByNickname(ctx, params)
	if err != nil {
		return nil, err
	}

	userProfilesToPb := modelsUserProfilesToPb(userProfiles)

	return &pb.SearchByNicknameResponse{
		Profiles: userProfilesToPb,
	}, nil
}
