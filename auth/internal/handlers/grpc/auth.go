package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/auth/pkg"
)

type Server struct {
	pb.UnimplementedAuthServiceServer
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	return &pb.RegisterResponse{UserId: "100"}, nil
}

func (s *Server) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	return &pb.LoginResponse{UserId: "101", AccessToken: "", RefreshToken: ""}, nil
}

func (s *Server) Refresh(ctx context.Context, req *pb.RefreshRequest) (*pb.RefreshResponse, error) {
	return &pb.RefreshResponse{UserId: "102", AccessToken: "", RefreshToken: ""}, nil
}
