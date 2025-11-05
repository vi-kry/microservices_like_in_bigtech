package handler_grpc

import (
	"context"

	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (h *Handler) ListUserChats(
	ctx context.Context,
	req *pb.ListUserChatsRequest,
) (*pb.ListUserChatsResponse, error) {
	chats, err := h.ChatUsecase.ListUserChats(ctx, uuid.MustParse(req.UserId))
	if err != nil {
		return nil, err
	}

	chatsToPb := modelsChatsToPb(chats)

	return &pb.ListUserChatsResponse{
		Chats: chatsToPb,
	}, nil
}
