package handler_grpc

import (
	"context"

	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (h *Handler) ListFriends(
	ctx context.Context,
	req *pb.ListFriendsRequest,
) (*pb.ListFriendsResponse, error) {

	friendList, nextCursor, err := h.SocialService.ListFriends(ctx, uuid.MustParse(req.UserId), req.Limit, req.Cursor)
	if err != nil {
		return nil, err
	}

	friendListToPb := modelsFriendListToPb(friendList)

	return &pb.ListFriendsResponse{
		FriendUserIds: friendListToPb,
		NextCursor:    nextCursor,
	}, nil
}
