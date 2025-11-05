package middleware_grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/models"
)

// ErrorsUnaryInterceptor - convert any error to rpc error
func ErrorsUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		resp, err = handler(ctx, req)
		if err != nil {
			if _, ok := status.FromError(err); ok {
				return resp, err
			}

			switch {
			case errors.Is(err, models.ErrNotFound):
				return nil, status.Error(codes.NotFound, err.Error())
			case errors.Is(err, models.ErrUnauthenticated):
				return nil, status.Error(codes.Unauthenticated, err.Error())
			case errors.Is(err, models.ErrPermissionDenied):
				return nil, status.Error(codes.PermissionDenied, err.Error())
			case errors.Is(err, models.ErrInvalidArgument):
				return nil, status.Error(codes.InvalidArgument, err.Error())
			default:
				return nil, status.Error(codes.Internal, err.Error())
			}
		}

		return
	}
}
