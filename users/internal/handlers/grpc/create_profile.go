package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func (s *Server) CreateProfile(ctx context.Context, req *pb.CreateProfileRequest) (*pb.CreateProfileResponse, error) {
	return &pb.CreateProfileResponse{UserProfile: &pb.UserProfile{Nickname: req.Nickname}}, nil
}
