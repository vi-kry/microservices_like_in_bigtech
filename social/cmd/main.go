package main

import (
	"context"
	"log"

	"google.golang.org/grpc"

	auth_context "github.com/vi-kry/microservices_like_in_bigtech/lib/context"
	middleware_grpc "github.com/vi-kry/microservices_like_in_bigtech/social/internal/middleware/grpc"
	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/server"

	handler_grpc "github.com/vi-kry/microservices_like_in_bigtech/social/internal/handlers/grpc"
	social_repository "github.com/vi-kry/microservices_like_in_bigtech/social/internal/repository"
	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/usecases"
)

const address = ":8080" //TODO: check

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ============================
	// adapters
	// ============================

	// repository
	socialRepository := social_repository.NewRepository()

	// ============================
	// usecases
	// ============================

	socialUsecase := social.NewUsecase(socialRepository, auth_context.MyUserIDProvider{})

	// ============================
	// delivery
	// ============================

	// handlers
	socialHandlers := handler_grpc.NewHandler(handler_grpc.Deps{
		SocialService: socialUsecase,
	})

	// middleware TODO: add late ValidateUnaryServerInterceptor
	mws := []grpc.UnaryServerInterceptor{
		middleware_grpc.ErrorsUnaryInterceptor(),
	}

	// infrastructure server
	config := server.Config{
		GRPCPort:               address,
		ChainUnaryInterceptors: mws,
	}

	srv, err := server.NewServer(ctx, config, server.Handlers{
		SocialServiceServer: socialHandlers,
	})
	if err != nil {
		log.Fatalf("failed to create server: %v", err)
	}

	if err = srv.Run(ctx); err != nil {
		log.Fatalf("run: %v", err)
	}
}
