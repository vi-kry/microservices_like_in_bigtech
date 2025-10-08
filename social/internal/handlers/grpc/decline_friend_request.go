package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (s *Server) DeclineFriendRequest(ctx context.Context, request *pb.DeclineFriendRequestRequest) (*pb.DeclineFriendRequestResponse, error) {
	return &pb.DeclineFriendRequestResponse{}, nil
}
