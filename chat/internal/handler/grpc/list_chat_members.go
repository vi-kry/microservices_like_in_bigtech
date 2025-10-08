package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (s *Server) ListChatMembers(ctx context.Context, req *pb.ListChatMembersRequest) (*pb.ListChatMembersResponse, error) {

	return &pb.ListChatMembersResponse{UserIds: []uint64{0, 1, 2}}, nil
}
