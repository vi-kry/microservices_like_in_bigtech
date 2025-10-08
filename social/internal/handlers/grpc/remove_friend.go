package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (s *Server) RemoveFriend(ctx context.Context, request *pb.RemoveFriendRequest) (*pb.RemoveFriendResponse, error) {
	return &pb.RemoveFriendResponse{}, nil
}
