package handler_grpc

import (
	"context"

	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (h *Handler) ListMessages(
	ctx context.Context,
	req *pb.ListMessagesRequest,
) (*pb.ListMessagesResponse, error) {
	messages, nextCursor, err := h.ChatUsecase.ListMessages(ctx, uuid.MustParse(req.ChatId), req.Limit, req.Cursor)
	if err != nil {
		return nil, err
	}

	messagesToPb := modelsMessagesToPb(messages)

	return &pb.ListMessagesResponse{
		Messages:   messagesToPb,
		NextCursor: nextCursor,
	}, nil
}
