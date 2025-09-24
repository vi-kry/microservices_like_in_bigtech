package main

import (
	"google.golang.org/grpc/reflection"
	"log"
	"net"

	"google.golang.org/grpc"

	handler_grpc "github.com/vi-kry/microservices_like_in_bigtech/auth/internal/handlers/grpc"
	pb "github.com/vi-kry/microservices_like_in_bigtech/auth/pkg"
)

func main() {
	implementation := handler_grpc.NewServer()

	lis, err := net.Listen("tcp", ":8083")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	server := grpc.NewServer()
	pb.RegisterAuthServiceServer(server, implementation)

	reflection.Register(server)

	log.Printf("server listening at %v", lis.Addr())
	if err := server.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

	// Register:
	// grpcurl -plaintext -d '{"Email": "email", "Password": "password"}' localhost:8083 AuthService/Register
}
