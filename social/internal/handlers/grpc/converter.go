package handler_grpc

import (
	"github.com/google/uuid"

	"github.com/vi-kry/microservices_like_in_bigtech/social/internal/models"
	pb "github.com/vi-kry/microservices_like_in_bigtech/social/pkg"
)

func modelsFriendRequestToPb(request *models.FriendRequest) *pb.FriendRequest {
	if request == nil {
		return nil
	}

	return &pb.FriendRequest{
		RequestId: request.ID.String(),
		Status:    mapFriendStatusRequestToPb(request.Status),
	}
}

func mapFriendStatusRequestToPb(status models.FriendRequestStatus) pb.FriendRequestStatus {
	switch status {
	case models.FriendRequestStatusPending:
		return pb.FriendRequestStatus_FRIEND_REQUEST_STATUS_PENDING
	case models.FriendRequestStatusAccepted:
		return pb.FriendRequestStatus_FRIEND_REQUEST_STATUS_ACCEPTED
	case models.FriendRequestStatusDeclined:
		return pb.FriendRequestStatus_FRIEND_REQUEST_STATUS_DECLINED
	default:
		return pb.FriendRequestStatus_FRIEND_REQUEST_STATUS_UNSPECIFIED
	}
}

func modelsRequestListToPb(requests []*models.FriendRequest) []*pb.FriendRequest {
	if len(requests) == 0 {
		return nil
	}

	pbRequestList := make([]*pb.FriendRequest, 0, len(requests))

	for i := range requests {
		request := requests[i]

		pbRequestList[i] = &pb.FriendRequest{
			RequestId: request.ID.String(),
			Status:    mapFriendStatusRequestToPb(request.Status),
		}
	}

	return pbRequestList
}

func modelsFriendListToPb(friendIDs []uuid.UUID) []string {
	if len(friendIDs) == 0 {
		return nil
	}

	friendListToPb := make([]string, 0, len(friendIDs))

	for i := range friendIDs {
		friend := friendIDs[i]

		friendListToPb[i] = friend.String()
	}

	return friendListToPb
}
