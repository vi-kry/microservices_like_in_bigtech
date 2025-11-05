package handler_grpc

import (
	"context"

	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (h *Handler) GetChat(
	ctx context.Context,
	req *pb.GetChatRequest,
) (*pb.GetChatResponse, error) {
	chat, err := h.ChatUsecase.GetChat(ctx, uuid.MustParse(req.ChatId))
	if err != nil {
		return nil, err
	}

	chatToPb := modelsChatToPb(chat)

	return &pb.GetChatResponse{
		Chat: chatToPb,
	}, nil
}
