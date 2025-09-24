package handler_grpc

import (
	"context"
	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

type Server struct {
	pb.UnimplementedUsersServiceServer
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) CreateProfile(ctx context.Context, req *pb.CreateProfileRequest) (*pb.CreateProfileResponse, error) {
	return &pb.CreateProfileResponse{UserProfile: &pb.UserProfile{Nickname: req.Nickname}}, nil
}

func (s *Server) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.UpdateProfileResponse, error) {
	return &pb.UpdateProfileResponse{UserProfile: &pb.UserProfile{Nickname: *req.Nickname}}, nil
}

func (s *Server) GetProfileByID(ctx context.Context, req *pb.GetProfileByIDRequest) (*pb.GetProfileByIDResponse, error) {
	return &pb.GetProfileByIDResponse{UserProfile: &pb.UserProfile{}}, nil
}

func (s *Server) GetProfileByNickname(ctx context.Context, req *pb.GetProfileByNicknameRequest) (*pb.GetProfileByNicknameResponse, error) {

	return &pb.GetProfileByNicknameResponse{UserProfile: &pb.UserProfile{Nickname: req.Nickname}}, nil
}

func (s *Server) SearchByNickname(ctx context.Context, req *pb.SearchByNicknameRequest) (*pb.SearchByNicknameResponse, error) {

	return &pb.SearchByNicknameResponse{Profiles: []*pb.UserProfile{&pb.UserProfile{}}}, nil
}
