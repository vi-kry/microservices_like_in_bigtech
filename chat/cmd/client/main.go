package main

import (
	"context"
	"errors"
	"io"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"

	pb "github.com/vi-kry/microservices_like_in_bigtech/chat/pkg"
)

func main() {
	conn, err := grpc.NewClient("localhost:8085",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("didn't connect: %v", err)
	}
	defer conn.Close()

	cli := pb.NewChatServiceClient(conn)

	{
		resp, err := cli.CreateDirectChat(context.Background(), &pb.CreateDirectChatRequest{
			ParticipantId: 0,
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			log.Printf("chat id: %d\n", resp.ChatId)
		}
	}

	{
		resp, err := cli.GetChat(context.Background(), &pb.GetChatRequest{
			ChatId: 0,
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			chat, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("chat: %s", string(chat))
			}
		}
	}

	{
		resp, err := cli.GetChat(context.Background(), &pb.GetChatRequest{
			ChatId: 0,
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			chat, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("chat: %s", string(chat))
			}
		}
	}

	{
		resp, err := cli.ListUserChats(context.Background(), &pb.ListUserChatsRequest{
			UserId: 0,
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			chats, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("chats: %s", string(chats))
			}
		}
	}

	{
		resp, err := cli.ListChatMembers(context.Background(), &pb.ListChatMembersRequest{
			ChatId: 0,
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			members, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("members: %s", string(members))
			}
		}
	}

	{
		resp, err := cli.SendMessage(context.Background(), &pb.SendMessageRequest{
			ChatId: 0,
			Text:   "client_text",
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			message, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("message: %s", string(message))
			}
		}
	}

	{
		resp, err := cli.ListMessages(context.Background(), &pb.ListMessagesRequest{
			ChatId: 0,
			Limit:  3,
			Cursor: nil,
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			messages, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("messages: %s", string(messages))
			}
		}
	}

	{
		stream, err := cli.StreamMessages(context.Background(), &pb.StreamMessagesRequest{
			ChatId: 0,
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		}

		for {
			resp, err := stream.Recv()
			if err != nil {
				if !errors.Is(err, io.EOF) {
					log.Println(err)
				}

				return
			}

			message, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("receive message: %s", string(message))
			}
		}

	}

}
