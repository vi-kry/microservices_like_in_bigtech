package handler_grpc

import (
	"log"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func (s *Server) StreamMessages(req *pb.StreamMessagesRequest, stream pb.ChatService_StreamMessagesServer) error {
	log.Println("StreamMessages: received")

	return nil
}
