package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (s *Server) SendFriendRequest(ctx context.Context, req *pb.SendFriendRequestRequest) (*pb.SendFriendRequestResponse, error) {
	return &pb.SendFriendRequestResponse{
		Request: &pb.FriendRequest{
			RequestId: "1",
			Status:    pb.FriendRequestStatus_FRIEND_REQUEST_STATUS_PENDING,
		},
	}, nil
}
