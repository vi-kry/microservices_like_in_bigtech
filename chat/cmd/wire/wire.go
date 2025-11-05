//go:build wireinject
// +build wireinject

package wire

import (
	"buf.build/go/protovalidate"
	"context"
	"github.com/google/wire"
	handler_grpc "github.com/vi-kry/microservices_like_in_bigtech/chat/internal/handlers/grpc"
	middleware_grpc "github.com/vi-kry/microservices_like_in_bigtech/chat/internal/middleware/grpc"
	chat_repository "github.com/vi-kry/microservices_like_in_bigtech/chat/internal/repository"
	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/server"
	chat "github.com/vi-kry/microservices_like_in_bigtech/chat/internal/usecases"
	chat2 "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
	"google.golang.org/grpc"
)

const address = ":8080"

func InitializeServer(ctx context.Context) (*server.Server, error) {

	wire.Build(
		// ============== Repositories ==============
		chat_repository.NewRepository,
		wire.Bind(new(chat.ChatRepository), new(*chat_repository.Repository)),

		// ============== UserIDProvider ============== TODO: add later

		// ============== Usecases ==============
		wire.Struct(new(chat.Deps), "*"),
		chat.NewUsecase,

		// ============== Controllers/Handlers ==============
		wire.Struct(new(handler_grpc.Deps), "*"),
		handler_grpc.NewHandler,
		wire.Bind(new(chat2.ChatServiceServer), new(*handler_grpc.Handler)),

		// ============== Middlewares ==============
		newValidator,
		newMiddlewares,

		// ============== Server ==============
		newConfig,
		wire.Struct(new(server.Handlers), "*"),
		server.NewServer,
	)

	return &server.Server{}, nil
}

// ====== Providers ======

func newValidator() (protovalidate.Validator, error) {
	return protovalidate.New(protovalidate.WithDisableLazy())
}

func newMiddlewares(validator protovalidate.Validator) []grpc.UnaryServerInterceptor {
	return []grpc.UnaryServerInterceptor{
		middleware_grpc.ErrorsUnaryInterceptor(),
		// TODO: add ValidateUnaryServerInterceptor later
	}
}

func newConfig(mws []grpc.UnaryServerInterceptor) server.Config {
	return server.Config{
		GRPCPort:               address,
		ChainUnaryInterceptors: mws,
	}
}

// TODO: add newUserIDProvider later
