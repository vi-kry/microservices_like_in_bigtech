package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (s *Server) CreateDirectChat(ctx context.Context, req *pb.CreateDirectChatRequest) (*pb.CreateDirectChatResponse, error) {
	return &pb.CreateDirectChatResponse{ChatId: 0}, nil
}
