package database

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/RedditUclaista/vote-service/internal/entities"
)

type VoteRepository interface {
	CastVote(ctx context.Context, vote entities.VoteLedger, event entities.OutboxEvent) error
	RemoveVote(ctx context.Context, userID, targetID string, targetType entities.TargetType, event entities.OutboxEvent) error
	GetUserVotesBatch(ctx context.Context, userID uuid.UUID, targetIDs []uuid.UUID) (map[string]int16, error)
}

type voteRepository struct {
	db *pgxpool.Pool
}

func NewVoteRepository(db *pgxpool.Pool) VoteRepository {
	return &voteRepository{db: db}
}

func (r *voteRepository) CastVote(ctx context.Context, vote entities.VoteLedger, event entities.OutboxEvent) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// UPSERT for Vote
	upsertQuery := `
		INSERT INTO PUBLIC."LEDGER" (id, user_id, target_id, target_type, vote_value, karma, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, target_id) 
		DO UPDATE SET vote_value = EXCLUDED.vote_value, karma = EXCLUDED.karma, created_at = EXCLUDED.created_at;
	`
	_, err = tx.Exec(ctx, upsertQuery, vote.ID, vote.UserID, vote.TargetID, vote.TargetType, vote.VoteValue, vote.Karma, vote.CreatedAt)
	if err != nil {
		return err
	}

	// Insert Outbox Event
	outboxQuery := `
		INSERT INTO PUBLIC."OUTBOX_EVENT" (id, aggregate_type, aggregate_id, type, payload, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7);
	`
	_, err = tx.Exec(ctx, outboxQuery, event.ID, event.AggregateType, event.AggregateID, event.EventType, event.Payload, event.Status, event.CreatedAt)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *voteRepository) RemoveVote(ctx context.Context, userID, targetID string, targetType entities.TargetType, event entities.OutboxEvent) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// DELETE Vote
	deleteQuery := `
		DELETE FROM PUBLIC."LEDGER"
		WHERE user_id = $1 AND target_id = $2 AND target_type = $3;
	`
	_, err = tx.Exec(ctx, deleteQuery, userID, targetID, targetType)
	if err != nil {
		return err
	}

	// Insert Outbox Event
	outboxQuery := `
		INSERT INTO PUBLIC."OUTBOX_EVENT" (id, aggregate_type, aggregate_id, type, payload, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7);
	`
	_, err = tx.Exec(ctx, outboxQuery, event.ID, event.AggregateType, event.AggregateID, event.EventType, event.Payload, event.Status, event.CreatedAt)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *voteRepository) GetUserVotesBatch(ctx context.Context, userID uuid.UUID, targetIDs []uuid.UUID) (map[string]int16, error) {
	if len(targetIDs) == 0 {
		return map[string]int16{}, nil
	}
	
	query := `
		SELECT target_id, vote_value 
		FROM PUBLIC."LEDGER" 
		WHERE user_id = $1 AND target_id = ANY($2)
	`
	rows, err := r.db.Query(ctx, query, userID, targetIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	votes := make(map[string]int16)
	for rows.Next() {
		var targetID uuid.UUID
		var voteValue int16
		if err := rows.Scan(&targetID, &voteValue); err != nil {
			return nil, err
		}
		votes[targetID.String()] = voteValue
	}
	return votes, nil
}
