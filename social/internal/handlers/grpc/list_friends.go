package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (s *Server) ListFriends(ctx context.Context, request *pb.ListFriendsRequest) (*pb.ListFriendsResponse, error) {
	return &pb.ListFriendsResponse{}, nil
}
