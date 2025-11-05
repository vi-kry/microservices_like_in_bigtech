package handler_grpc

import (
	"context"
	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (h *Handler) RemoveFriend(
	ctx context.Context,
	req *pb.RemoveFriendRequest,
) (*pb.RemoveFriendResponse, error) {
	err := h.SocialService.RemoveFriend(ctx, uuid.MustParse(req.UserId))
	if err != nil {
		return nil, err
	}

	return &pb.RemoveFriendResponse{}, nil
}
