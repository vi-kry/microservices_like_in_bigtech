package main

import (
	"context"
	"log"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	auth "github.com/vi-kry/microservices_like_in_bigtech/auth/pkg"
	chat "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
	social "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
	users "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func main() {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	mux := runtime.NewServeMux(runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{}))

	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	err := auth.RegisterAuthServiceHandlerFromEndpoint(ctx, mux, "auth_service:8083", opts)
	if err != nil {
		log.Fatalf("failed to connect to auth service: %v", err)
	}

	err = users.RegisterUsersServiceHandlerFromEndpoint(ctx, mux, "users_service:8084", opts)
	if err != nil {
		log.Fatalf("failed to connect to users service: %v", err)
	}

	err = chat.RegisterChatServiceHandlerFromEndpoint(ctx, mux, "chat_service:8085", opts)
	if err != nil {
		log.Fatalf("failed to connect to chat service: %v", err)
	}

	err = social.RegisterSocialServiceHandlerFromEndpoint(ctx, mux, "social_service:8086", opts)
	if err != nil {
		log.Fatalf("failed to connect to social service: %v", err)
	}

	log.Println("gRPC-Gateway server listening on :8087")
	if err := http.ListenAndServe(":8087", mux); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
