package handler_grpc

import (
	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (h *Handler) StreamMessages(req *pb.StreamMessagesRequest, stream pb.ChatService_StreamMessagesServer) error {
	msgCh, err := h.ChatUsecase.StreamMessages(stream.Context(), uuid.MustParse(req.ChatId), req.SinceUnixMs.AsTime().UTC())

	if err != nil {
		return err
	}

	for msg := range msgCh {
		if err = stream.Send(&pb.StreamMessagesResponse{Message: modelsMessageToPb(msg)}); err != nil {
			return err
		}
	}

	return nil
}
