package handler_grpc

import (
	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/chat/internal/models"
	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func modelsChatToPb(chat *models.Chat) *pb.Chat {
	if chat == nil {
		return nil
	}

	chatMembers := make([]string, 0, len(chat.Members))

	for i := range chat.Members {
		chm := chat.Members[i]

		chatMembers[i] = chm.String()
	}

	return &pb.Chat{
		ChatId:  chat.ID.String(),
		Name:    chat.Name,
		UserIds: chatMembers,
	}
}

func modelsChatMembersToPb(members []uuid.UUID) []string {
	if len(members) == 0 {
		return nil
	}

	chatMembersToPb := make([]string, 0, len(members))

	for i := range members {
		member := members[i]
		chatMembersToPb[i] = member.String()
	}

	return chatMembersToPb
}

func modelsMessageToPb(message *models.Message) *pb.Message {
	if message == nil {
		return nil
	}

	return &pb.Message{
		MessageId: message.ID.String(),
		Text:      message.Text,
	}
}

func modelsMessagesToPb(messages []*models.Message) []*pb.Message {
	if len(messages) == 0 {
		return nil
	}

	messagesToPb := make([]*pb.Message, 0, len(messages))

	for i := range messages {
		msg := messages[i]

		messagesToPb[i] = &pb.Message{
			MessageId: msg.ID.String(),
			Text:      msg.Text,
		}
	}

	return messagesToPb
}

func modelsChatsToPb(chats []*models.Chat) []*pb.Chat {
	if len(chats) == 0 {
		return nil
	}

	chatsToPb := make([]*pb.Chat, 0, len(chats))

	for i := range chats {
		chat := chats[i]

		chatsToPb[i] = &pb.Chat{
			ChatId:  chat.ID.String(),
			Name:    chat.Name,
			UserIds: modelsChatMembersToPb(chat.Members),
		}
	}

	return chatsToPb
}
