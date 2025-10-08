package handler_grpc

import (
	"context"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (s *Server) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {

	return &pb.SendMessageResponse{Message: &pb.Message{MessageId: 0, Text: req.Text}}, nil
}
