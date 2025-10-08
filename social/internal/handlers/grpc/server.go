package handler_grpc

import (
	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

type Server struct {
	pb.UnimplementedSocialServiceServer
}

func NewServer() *Server {
	return &Server{}
}
