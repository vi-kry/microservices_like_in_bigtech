package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (s *Server) ListRequests(ctx context.Context, request *pb.ListRequestsRequest) (*pb.ListRequestsResponse, error) {
	return &pb.ListRequestsResponse{}, nil
}
