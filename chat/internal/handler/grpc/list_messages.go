package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (s *Server) ListMessages(ctx context.Context, req *pb.ListMessagesRequest) (*pb.ListMessagesResponse, error) {

	return &pb.ListMessagesResponse{Messages: []*pb.Message{&pb.Message{MessageId: 0, Text: "test message"}}}, nil
}
