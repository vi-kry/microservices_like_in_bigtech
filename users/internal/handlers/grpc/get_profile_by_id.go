package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func (s *Server) GetProfileByID(ctx context.Context, req *pb.GetProfileByIDRequest) (*pb.GetProfileByIDResponse, error) {
	return &pb.GetProfileByIDResponse{UserProfile: &pb.UserProfile{}}, nil
}
