package handler_grpc

import (
	"context"
	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (h *Handler) ListChatMembers(
	ctx context.Context,
	req *pb.ListChatMembersRequest,
) (*pb.ListChatMembersResponse, error) {
	chatMembers, err := h.ChatUsecase.ListChatMembers(ctx, uuid.MustParse(req.ChatId))
	if err != nil {
		return nil, err
	}

	chatMembersToPb := modelsChatMembersToPb(chatMembers)
	return &pb.ListChatMembersResponse{
		UserIds: chatMembersToPb,
	}, nil
}
