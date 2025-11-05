package handler_grpc

import (
	"github.com/vi-kry/microservices_like_in_bigtech/users/internal/usecases/users"
	pb "github.com/vi-kry/microservices_like_in_bigtech/users/pkg"
)

type Deps struct {
	UsersUsecase users.UserUsecase
}

type Handler struct {
	pb.UnimplementedUsersServiceServer
	Deps
}

func NewHandler(d Deps) *Handler {
	return &Handler{
		Deps: d,
	}
}
