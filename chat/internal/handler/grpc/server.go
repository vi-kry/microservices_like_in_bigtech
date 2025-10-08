package handler_grpc

import (
	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

type Server struct {
	pb.UnimplementedChatServiceServer
}

func NewServer() *Server {
	return &Server{}
}
