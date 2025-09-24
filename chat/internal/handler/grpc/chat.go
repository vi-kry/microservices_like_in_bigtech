package handler_grpc

import (
	"context"
	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
	"log"
)

type Server struct {
	pb.UnimplementedChatServiceServer
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) CreateDirectChat(ctx context.Context, req *pb.CreateDirectChatRequest) (*pb.CreateDirectChatResponse, error) {
	return &pb.CreateDirectChatResponse{ChatId: 0}, nil
}

func (s *Server) GetChat(ctx context.Context, req *pb.GetChatRequest) (*pb.GetChatResponse, error) {
	return &pb.GetChatResponse{Chat: &pb.Chat{
		ChatId: 0,
		Name:   "secret_chat",
	}}, nil
}

func (s *Server) ListUserChats(ctx context.Context, req *pb.ListUserChatsRequest) (*pb.ListUserChatsResponse, error) {

	return &pb.ListUserChatsResponse{Chats: []*pb.Chat{&pb.Chat{ChatId: 0, Name: "good_chat"}}}, nil
}

func (s *Server) ListChatMembers(ctx context.Context, req *pb.ListChatMembersRequest) (*pb.ListChatMembersResponse, error) {

	return &pb.ListChatMembersResponse{UserIds: []uint64{0, 1, 2}}, nil
}

func (s *Server) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {

	return &pb.SendMessageResponse{Message: &pb.Message{MessageId: 0, Text: req.Text}}, nil
}

func (s *Server) ListMessages(ctx context.Context, req *pb.ListMessagesRequest) (*pb.ListMessagesResponse, error) {

	return &pb.ListMessagesResponse{Messages: []*pb.Message{&pb.Message{MessageId: 0, Text: "test message"}}}, nil
}

func (s *Server) StreamMessages(ctx context.Context, req *pb.StreamMessagesRequest) error {
	log.Println("StreamMessages: received")

	//ch := make(chan *pb.Message, 100)
	//TODO: нужен mx в структуре Server? нужно ли еще что-то?

	return nil
}
