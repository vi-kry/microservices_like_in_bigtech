package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func (h *Handler) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.UpdateProfileResponse, error) {
	profileInfo := newProfileFromPbUpdateProfileRequest(req)

	userProfile, err := h.UsersUsecase.UpdateProfile(ctx, profileInfo)
	if err != nil {
		return nil, err
	}

	userProfileToPb := modelsUserProfileToPb(userProfile)

	return &pb.UpdateProfileResponse{
		UserProfile: userProfileToPb,
	}, nil
}
