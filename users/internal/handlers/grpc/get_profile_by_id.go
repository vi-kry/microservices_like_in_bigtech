package handler_grpc

import (
	"context"
	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func (h *Handler) GetProfileByID(ctx context.Context, req *pb.GetProfileByIDRequest) (*pb.GetProfileByIDResponse, error) {
	userProfile, err := h.UsersUsecase.GetProfileById(ctx, uuid.MustParse(req.GetUserId()))
	if err != nil {
		return nil, err
	}

	userProfileToPb := modelsUserProfileToPb(userProfile)

	return &pb.GetProfileByIDResponse{
		UserProfile: userProfileToPb,
	}, nil
}
