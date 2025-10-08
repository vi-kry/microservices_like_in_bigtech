package main

import (
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	handler_grpc "github.com/vi-kry/microservices_like_in_bigtech/social/internal/handlers/grpc"
	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func main() {
	implementation := handler_grpc.NewServer()

	lis, err := net.Listen("tcp", ":8086")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	server := grpc.NewServer()
	pb.RegisterSocialServiceServer(server, implementation)

	reflection.Register(server)

	log.Printf("server listening at %v", lis.Addr())
	if err := server.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
