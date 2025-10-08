package main

import (
	"context"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	pb "github.com/vi-kry/microservices_like_in_bigtech/auth/pkg"
)

func main() {
	conn, err := grpc.NewClient("localhost:8083",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("didn't connect: %v", err)
	}
	defer conn.Close()

	cli := pb.NewAuthServiceClient(conn)

	{
		resp, err := cli.Register(context.Background(), &pb.RegisterRequest{
			Email:    "client_email",
			Password: "client_password",
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			log.Printf("register user id: %s\n", resp.UserId)
		}
	}

	{
		resp, err := cli.Login(context.Background(), &pb.LoginRequest{
			Email:    "client_email",
			Password: "client_password",
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			log.Printf("login user id: %s\n", resp.UserId)
		}
	}

	{
		resp, err := cli.Refresh(context.Background(), &pb.RefreshRequest{
			RefreshToken: "client_refresh_token",
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			log.Printf("refresh token for user id: %s\n", resp.UserId)
		}
	}
}
