package handler_grpc

import (
	pb "github.com/vi-kry/microservices_like_in_bigtech/auth/pkg"
)

type Server struct {
	pb.UnimplementedAuthServiceServer
}

func NewServer() *Server {
	return &Server{}
}
