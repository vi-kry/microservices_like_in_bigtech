package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func (s *Server) SearchByNickname(ctx context.Context, req *pb.SearchByNicknameRequest) (*pb.SearchByNicknameResponse, error) {

	return &pb.SearchByNicknameResponse{Profiles: []*pb.UserProfile{&pb.UserProfile{}}}, nil
}
