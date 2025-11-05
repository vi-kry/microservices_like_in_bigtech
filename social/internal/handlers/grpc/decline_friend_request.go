package handler_grpc

import (
	"context"

	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (h *Handler) DeclineFriendRequest(
	ctx context.Context,
	req *pb.DeclineFriendRequestRequest,
) (*pb.DeclineFriendRequestResponse, error) {
	friendRequest, err := h.SocialService.DeclineFriendRequest(ctx, uuid.MustParse(req.RequestId))
	if err != nil {
		return nil, err
	}

	friendRequestToPb := modelsFriendRequestToPb(friendRequest)

	return &pb.DeclineFriendRequestResponse{
		Request: friendRequestToPb,
	}, nil
}
