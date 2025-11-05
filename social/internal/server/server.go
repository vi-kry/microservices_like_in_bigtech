package server

import (
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/vi-kry/microservices_like_in_bigtech/lib/grpc_utils"
	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

// Config - server config
type Config struct {
	GRPCPort string

	ChainUnaryInterceptors []grpc.UnaryServerInterceptor
	UnaryInterceptors      []grpc.UnaryServerInterceptor
}

type Handlers struct {
	pb.SocialServiceServer
}

type Server struct {
	Handlers

	grpc struct {
		lis    net.Listener
		server *grpc.Server
	}
}

func NewServer(ctx context.Context, cfg Config, handlers Handlers) (*Server, error) {
	srv := &Server{
		Handlers: handlers,
	}

	// middleware
	grpcServerOptions := grpc_utils.UnaryInterceptorsToGrpcServerOptions(cfg.UnaryInterceptors...)
	grpcServerOptions = append(grpcServerOptions, grpc.ChainUnaryInterceptor(cfg.ChainUnaryInterceptors...))

	grpcServer := grpc.NewServer(grpcServerOptions...)

	// router
	pb.RegisterSocialServiceServer(grpcServer, handlers)

	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		return nil, fmt.Errorf("server: failed to listen: %v", err)
	}

	srv.grpc.server = grpcServer
	srv.grpc.lis = lis

	return srv, nil
}

// Run - serve
func (s *Server) Run(ctx context.Context) error {
	log.Println("start serve grpc", s.grpc.lis.Addr())

	if err := s.grpc.server.Serve(s.grpc.lis); err != nil {
		return fmt.Errorf("server: serve grpc: %v", err)
	}

	return nil
}
