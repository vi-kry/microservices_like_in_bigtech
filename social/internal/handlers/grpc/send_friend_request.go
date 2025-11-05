package handler_grpc

import (
	"context"
	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (h *Handler) SendFriendRequest(
	ctx context.Context,
	req *pb.SendFriendRequestRequest,
) (*pb.SendFriendRequestResponse, error) {

	friendRequest, err := h.SocialService.SendFriendRequest(ctx, uuid.MustParse(req.UserId))
	if err != nil {
		return nil, err
	}

	FriendRequestToPb := modelsFriendRequestToPb(friendRequest)

	return &pb.SendFriendRequestResponse{
		Request: FriendRequestToPb,
	}, nil
}
