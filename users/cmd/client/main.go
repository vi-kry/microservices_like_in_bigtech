package main

import (
	"context"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"

	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

func main() {
	conn, err := grpc.NewClient("localhost:8084",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("didn't connect: %v", err)
	}
	defer conn.Close()

	cli := pb.NewUsersServiceClient(conn)

	{
		biography := "I want to eat"

		resp, err := cli.CreateProfile(context.Background(), &pb.CreateProfileRequest{
			UserId:    0,
			Nickname:  "client_nickname",
			Bio:       &biography,
			AvatarUrl: nil,
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			profile, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("user profile: %s", string(profile))
			}
		}
	}

	{
		biography := "I want to eat"
		nickname := "another_client_nickname"
		avatarUrl := "http://myPhoto"

		resp, err := cli.UpdateProfile(context.Background(), &pb.UpdateProfileRequest{
			UserId:    0,
			Nickname:  &nickname,
			Bio:       &biography,
			AvatarUrl: &avatarUrl,
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			profile, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("user profile: %s", string(profile))
			}
		}
	}

	{
		resp, err := cli.GetProfileByID(context.Background(), &pb.GetProfileByIDRequest{
			UserId: 0,
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			profile, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("user profile: %s", string(profile))
			}
		}
	}

	{
		resp, err := cli.GetProfileByNickname(context.Background(), &pb.GetProfileByNicknameRequest{
			Nickname: "client_nickname",
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			profile, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("user profile: %s", string(profile))
			}
		}
	}

	{
		resp, err := cli.SearchByNickname(context.Background(), &pb.SearchByNicknameRequest{
			Query: "nickname='client_nickname'",
		})
		if err != nil {
			log.Fatalf(status.Code(err).String())
		} else {
			profile, err := protojson.Marshal(resp)
			if err != nil {
				log.Fatalf("protojson.Marshal error: %v", err)
			} else {
				log.Printf("user profile: %s", string(profile))
			}
		}
	}
}
