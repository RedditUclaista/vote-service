package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/RedditUclaista/vote-service/internal/database"
	"github.com/RedditUclaista/vote-service/internal/dto"
	"github.com/RedditUclaista/vote-service/internal/entities"
)

var (
	ErrInvalidTargetType = errors.New("invalid target type")
	ErrInvalidVoteValue  = errors.New("invalid vote value")
)

type VoteUseCase interface {
	CastVote(ctx context.Context, userID, targetID, targetType, role string, voteValue int16, authorID string) error
	RemoveVote(ctx context.Context, userID, targetID, targetType string) error
	GetUserVotesBatch(ctx context.Context, userID string, targetIDs []string) (map[string]int16, error)
}

type voteUseCase struct {
	repo database.VoteRepository
}

func NewVoteUseCase(repo database.VoteRepository) VoteUseCase {
	return &voteUseCase{repo: repo}
}

func parseTargetType(targetType string) (entities.TargetType, error) {
	upper := strings.ToUpper(targetType)
	if upper == "POST" || upper == "COMMENT" {
		return entities.TargetType(upper), nil
	}
	return "", ErrInvalidTargetType
}

func (u *voteUseCase) CastVote(ctx context.Context, userID, targetID, targetType, role string, voteValue int16, authorID string) error {
	tt, err := parseTargetType(targetType)
	if err != nil {
		return err
	}

	if voteValue != 1 && voteValue != -1 {
		return ErrInvalidVoteValue
	}

	uID, err := uuid.Parse(userID)
	if err != nil {
		return err
	}

	tID, err := uuid.Parse(targetID)
	if err != nil {
		return err
	}
	
	aID, _ := uuid.Parse(authorID) // might be empty

	var karma int16
	if role == "TEACHER" {
		karma = voteValue * 5
	} else {
		// default to STUDENT or other roles
		karma = voteValue * 1
	}

	voteID := uuid.New()
	now := time.Now()

	vote := entities.VoteLedger{
		ID:         voteID,
		UserID:     uID,
		TargetID:   tID,
		TargetType: tt,
		VoteValue:  voteValue,
		Karma:      karma,
		CreatedAt:  now,
	}

	payloadStruct := dto.VotePayload{
		UserID:     uID,
		TargetID:   tID,
		AuthorID:   aID,
		TargetType: targetType,
		VoteValue:  voteValue,
		Karma:      karma,
	}
	payloadBytes, _ := json.Marshal(payloadStruct)

	eventType := entities.EventTypeUpvoteCast
	if voteValue == -1 {
		eventType = entities.EventTypeDownvoteCast
	}

	eventID := uuid.New()
	event := entities.OutboxEvent{
		ID:            eventID,
		AggregateType: fmt.Sprintf("%s_%s", targetType, eventType),
		AggregateID:   tID,
		EventType:     eventType,
		Payload:       payloadBytes,
		Status:        entities.OutboxStatusPending,
		CreatedAt:     now,
	}

	return u.repo.CastVote(ctx, vote, event)
}

func (u *voteUseCase) RemoveVote(ctx context.Context, userID, targetID, targetType string) error {
	tt, err := parseTargetType(targetType)
	if err != nil {
		return err
	}

	uID, err := uuid.Parse(userID)
	if err != nil {
		return err
	}

	tID, err := uuid.Parse(targetID)
	if err != nil {
		return err
	}

	now := time.Now()
	payloadStruct := dto.VotePayload{
		UserID:     uID,
		TargetID:   tID,
		TargetType: targetType,
		VoteValue:  0, // 0 means removed
	}
	payloadBytes, _ := json.Marshal(payloadStruct)

	eventID := uuid.New()
	event := entities.OutboxEvent{
		ID:            eventID,
		AggregateType: fmt.Sprintf("%s_%s", targetType, entities.EventTypeVoteRemoved),
		AggregateID:   tID,
		EventType:     entities.EventTypeVoteRemoved,
		Payload:       payloadBytes,
		Status:        entities.OutboxStatusPending,
		CreatedAt:     now,
	}

	return u.repo.RemoveVote(ctx, userID, targetID, tt, event)
}

func (u *voteUseCase) GetUserVotesBatch(ctx context.Context, userID string, targetIDs []string) (map[string]int16, error) {
	if len(targetIDs) == 0 {
		return map[string]int16{}, nil
	}
	uID, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}
	
	var parsedIDs []uuid.UUID
	for _, idStr := range targetIDs {
		if id, err := uuid.Parse(idStr); err == nil {
			parsedIDs = append(parsedIDs, id)
		}
	}
	
	return u.repo.GetUserVotesBatch(ctx, uID, parsedIDs)
}
