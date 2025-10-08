package handler_grpc

import (
	"context"
	pb "github.com/vi-kry/microservices_like_in_bigtech/auth/pkg"
)

func (s *Server) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	return &pb.RegisterResponse{UserId: "100"}, nil
}
