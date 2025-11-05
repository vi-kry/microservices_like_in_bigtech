package handler_grpc

import (
	"context"

	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (h *Handler) AcceptFriendRequest(
	ctx context.Context,
	req *pb.AcceptFriendRequestRequest,
) (*pb.AcceptFriendRequestResponse, error) {
	friendRequest, err := h.SocialService.AcceptFriendRequest(ctx, uuid.MustParse(req.RequestId))
	if err != nil {
		return nil, err
	}

	friendRequestToPb := modelsFriendRequestToPb(friendRequest)

	return &pb.AcceptFriendRequestResponse{
		Request: friendRequestToPb,
	}, nil
}
