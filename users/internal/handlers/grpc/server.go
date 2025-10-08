package handler_grpc

import (
	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

type Server struct {
	pb.UnimplementedUsersServiceServer
}

func NewServer() *Server {
	return &Server{}
}
