package models

import (
	"time"

	"github.com/google/uuid"
)

type FriendRequestStatus string

const (
	FriendRequestStatusUnspecified FriendRequestStatus = "UNSPECIFIED"
	FriendRequestStatusPending     FriendRequestStatus = "PENDING"
	FriendRequestStatusAccepted    FriendRequestStatus = "ACCEPTED"
	FriendRequestStatusDeclined    FriendRequestStatus = "DECLINED"
)

type FriendRequest struct {
	ID        uuid.UUID
	Status    FriendRequestStatus
	FromUser  uuid.UUID
	ToUser    uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
}
