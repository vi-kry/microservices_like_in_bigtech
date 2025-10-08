package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/auth/pkg"
)

func (s *Server) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	return &pb.LoginResponse{UserId: "101", AccessToken: "", RefreshToken: ""}, nil
}
