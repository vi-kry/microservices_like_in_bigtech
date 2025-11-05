package handler_grpc

import (
	social "github.com/vi-kry/microservices_like_in_bigtech/social/internal/usecases"
	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

type Deps struct {
	SocialService social.SocialUsecase
}

type Handler struct {
	pb.UnimplementedSocialServiceServer
	Deps
}

func NewHandler(d Deps) *Handler {
	return &Handler{
		Deps: d,
	}
}
