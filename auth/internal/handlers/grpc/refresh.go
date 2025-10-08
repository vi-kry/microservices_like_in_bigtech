package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/auth/pkg"
)

func (s *Server) Refresh(ctx context.Context, req *pb.RefreshRequest) (*pb.RefreshResponse, error) {
	return &pb.RefreshResponse{UserId: "102", AccessToken: "", RefreshToken: ""}, nil
}
