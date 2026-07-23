package dto

import "github.com/google/uuid"

type VoteRequest struct {
	Vote     int16  `json:"vote"` // 1 or -1
	AuthorID string `json:"author_id,omitempty"` // For karma updates
}

type VotePayload struct {
	UserID     uuid.UUID `json:"user_id"`
	TargetID   uuid.UUID `json:"target_id"`
	AuthorID   uuid.UUID `json:"author_id,omitempty"`
	TargetType string    `json:"target_type"`
	VoteValue  int16     `json:"vote_value"`
	Karma      int16     `json:"karma"`
}
