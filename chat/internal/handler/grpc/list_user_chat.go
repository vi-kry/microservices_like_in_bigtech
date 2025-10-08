package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (s *Server) ListUserChats(ctx context.Context, req *pb.ListUserChatsRequest) (*pb.ListUserChatsResponse, error) {

	return &pb.ListUserChatsResponse{Chats: []*pb.Chat{&pb.Chat{ChatId: 0, Name: "good_chat"}}}, nil
}
