package handler_grpc

import (
	"context"
	
	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (h *Handler) SendMessage(
	ctx context.Context,
	req *pb.SendMessageRequest,
) (*pb.SendMessageResponse, error) {
	msg, err := h.ChatUsecase.SendMessage(ctx, uuid.MustParse(req.ChatId), req.Text)
	if err != nil {
		return nil, err
	}

	messageToPb := modelsMessageToPb(msg)

	return &pb.SendMessageResponse{
		Message: messageToPb,
	}, nil
}
