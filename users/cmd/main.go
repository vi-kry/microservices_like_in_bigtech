package main

import (
	"context"
	middleware_grpc "github.com/vi-kry/microservices_like_in_bigtech/users/internal/middleware/grpc"
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/server"
	"google.golang.org/grpc"
	"log"

	handler_grpc "github.com/vi-kry/microservices_like_in_bigtech/users/internal/handlers/grpc"
	users_repository "github.com/vi-kry/microservices_like_in_bigtech/users/internal/repository/users"
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/usecases/users"
)

const address = ":8080" //TODO: check

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ============================
	// adapters
	// ============================

	// repository
	usersRepository := users_repository.NewRepository()

	// ============================
	// usecases
	// ============================

	usersUsecase := users.NewUsecase(usersRepository)

	// ============================
	// delivery
	// ============================

	// handlers
	userHandlers := handler_grpc.NewHandler(handler_grpc.Deps{
		UsersUsecase: usersUsecase,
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
		UsersServiceServer: userHandlers,
	})
	if err != nil {
		log.Fatalf("failed to create server: %v", err)
	}

	if err = srv.Run(ctx); err != nil {
		log.Fatalf("run: %v", err)
	}
}
