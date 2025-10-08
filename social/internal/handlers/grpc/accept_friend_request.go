package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (s *Server) AcceptFriendRequest(ctx context.Context, request *pb.AcceptFriendRequestRequest) (*pb.AcceptFriendRequestResponse, error) {
	return &pb.AcceptFriendRequestResponse{}, nil
}
