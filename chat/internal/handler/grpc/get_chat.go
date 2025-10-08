package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (s *Server) GetChat(ctx context.Context, req *pb.GetChatRequest) (*pb.GetChatResponse, error) {
	return &pb.GetChatResponse{Chat: &pb.Chat{
		ChatId: 0,
		Name:   "secret_chat",
	}}, nil
}
