package handler_grpc

import (
	"context"

	"github.com/google/uuid"

	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func (h *Handler) ListRequests(
	ctx context.Context,
	req *pb.ListRequestsRequest,
) (*pb.ListRequestsResponse, error) {

	requestList, err := h.SocialService.ListRequests(ctx, uuid.MustParse(req.UserId))
	if err != nil {
		return nil, err
	}

	requestListToPb := modelsRequestListToPb(requestList)

	return &pb.ListRequestsResponse{
		Requests: requestListToPb,
	}, nil
}
