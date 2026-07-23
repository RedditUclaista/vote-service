package entities

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type EventType string

const (
	EventTypeVoteCast       EventType = "VOTE_CAST"
	EventTypeUpvoteCast     EventType = "UPVOTE_CAST"
	EventTypeDownvoteCast   EventType = "DOWNVOTE_CAST"
	EventTypeVoteRemoved    EventType = "VOTE_REMOVED"
)

type OutboxStatus string

const (
	OutboxStatusPending   OutboxStatus = "PENDING"
	OutboxStatusProcessed OutboxStatus = "PROCESSED"
	OutboxStatusFailed    OutboxStatus = "FAILED"
)

type OutboxEvent struct {
	ID            uuid.UUID
	AggregateType string
	AggregateID   uuid.UUID
	EventType     EventType
	Payload       json.RawMessage
	Status        OutboxStatus
	CreatedAt     time.Time
}
