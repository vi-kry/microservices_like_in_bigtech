package dto

import "github.com/google/uuid"

type CreateProfile struct {
	ID        uuid.UUID
	Nickname  string
	Bio       *string
	AvatarURL *string
}

type GetProfileById struct {
	ID uuid.UUID
}

type GetProfileByNickname struct {
	Nickname string
}

type SearchByNickname struct {
	Query string
	Limit uint32
}

type UpdateProfile struct {
	ID        uuid.UUID
	Nickname  *string
	Bio       *string
	AvatarURL *string
}
