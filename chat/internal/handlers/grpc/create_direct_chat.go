package handler_grpc

import (
	"context"

	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (h *Handler) CreateDirectChat(
	ctx context.Context,
	req *pb.CreateDirectChatRequest,
) (*pb.CreateDirectChatResponse, error) {
	chatID, err := h.ChatUsecase.CreateDirectChat(ctx, uuid.MustParse(req.ParticipantId))
	if err != nil {
		return nil, err
	}

	return &pb.CreateDirectChatResponse{ChatId: chatID.String()}, nil
}
