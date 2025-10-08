package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func (s *Server) GetProfileByNickname(ctx context.Context, req *pb.GetProfileByNicknameRequest) (*pb.GetProfileByNicknameResponse, error) {

	return &pb.GetProfileByNicknameResponse{UserProfile: &pb.UserProfile{Nickname: req.Nickname}}, nil
}
