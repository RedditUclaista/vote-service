package entities

import (
	"time"

	"github.com/google/uuid"
)

type TargetType string

const (
	TargetTypePost    TargetType = "POST"
	TargetTypeComment TargetType = "COMMENT"
)

type VoteLedger struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	TargetID   uuid.UUID
	TargetType TargetType
	VoteValue  int16
	Karma      int16
	CreatedAt  time.Time
}
