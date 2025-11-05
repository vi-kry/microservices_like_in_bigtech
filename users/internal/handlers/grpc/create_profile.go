package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func (h *Handler) CreateProfile(ctx context.Context, req *pb.CreateProfileRequest) (*pb.CreateProfileResponse, error) {
	profileInfo := newProfileFromPbCreateProfileRequest(req)

	newProfile, err := h.UsersUsecase.CreateProfile(ctx, profileInfo)
	if err != nil {
		return nil, err
	}

	userProfileToPb := modelsUserProfileToPb(newProfile)

	return &pb.CreateProfileResponse{
		UserProfile: userProfileToPb,
	}, nil
}
