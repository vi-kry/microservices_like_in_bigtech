package main

import (
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	handler_grpc "github.com/vi-kry/microservices_like_in_bigtech/users/internal/handlers/grpc"
	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func main() {
	implementation := handler_grpc.NewServer()

	lis, err := net.Listen("tcp", ":8084")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	server := grpc.NewServer()
	pb.RegisterUsersServiceServer(server, implementation)

	reflection.Register(server)

	log.Printf("server listening at %v", lis.Addr())
	if err := server.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
