package handler_grpc

import (
	chat "github.com/vi-kry/microservices_like_in_bigtech/chat/internal/usecases"
	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

type Deps struct {
	ChatUsecase chat.ChatUsecase
}

type Handler struct {
	pb.UnimplementedChatServiceServer
	Deps
}

func NewHandler(d Deps) *Handler {
	return &Handler{
		Deps: d,
	}
}
