package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSessionNotFound     = errors.New("active session not found")
	ErrIdempotencyConflict = errors.New("idempotency key is already used for another request")
	ErrSubmissionTask      = errors.New("published program task not found")
)

type SubmissionReceipt struct {
	ID            string `json:"id"`
	TaskVersionID int64  `json:"task_version_id"`
}

type CreateSubmissionParams struct {
	UserID             int64
	ExecutionProfileID int64
	TaskSlug           string
	SourceCode         string
	IdempotencyKey     string
}

func FindSessionUser(ctx context.Context, pool *pgxpool.Pool, tokenHash [32]byte) (int64, error) {
	var userID int64
	err := pool.QueryRow(ctx, `
		select user_id
		from user_sessions
		where token_hash = $1 and revoked_at is null and expires_at > now()
	`, tokenHash[:]).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrSessionNotFound
	}
	return userID, err
}

// CreateSubmission pins the published version and records the event in the same transaction.
func CreateSubmission(ctx context.Context, pool *pgxpool.Pool, p CreateSubmissionParams) (SubmissionReceipt, error) {
	requestHash := sha256.Sum256([]byte(p.TaskSlug + "\x00" + p.SourceCode))
	sourceHash := sha256.Sum256([]byte(p.SourceCode))
	lockKey := fmt.Sprintf("judge:submit:%d:%s", p.UserID, p.IdempotencyKey)

	var receipt SubmissionReceipt
	err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		// Serialize retries for this user and key before reading the stored receipt.
		if _, err := tx.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended($1, 0))", lockKey); err != nil {
			return fmt.Errorf("lock submission request: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			delete from submission_requests
			where user_id = $1 and idempotency_key = $2 and expires_at <= now()
		`, p.UserID, p.IdempotencyKey); err != nil {
			return fmt.Errorf("remove expired submission request: %w", err)
		}

		var previousHash []byte
		var id pgtype.UUID
		err := tx.QueryRow(ctx, `
			select s.id, s.task_version_id, r.request_hash
			from submission_requests as r
			join submissions as s on s.id = r.submission_id
			where r.user_id = $1 and r.idempotency_key = $2
		`, p.UserID, p.IdempotencyKey).Scan(&id, &receipt.TaskVersionID, &previousHash)
		switch {
		case err == nil:
			if !bytes.Equal(previousHash, requestHash[:]) {
				return ErrIdempotencyConflict
			}
			receipt.ID = id.String()
			return nil
		case !errors.Is(err, pgx.ErrNoRows):
			return fmt.Errorf("read submission request: %w", err)
		}

		err = tx.QueryRow(ctx, `
			select v.id from tasks as t
			join task_versions as v on v.id = t.published_version_id
			where t.slug = $1 and t.archived_at is null
				and v.published_at is not null and v.submission_kind = 'program'
				and exists (select 1 from test_cases where task_version_id = v.id)
		`, p.TaskSlug).Scan(&receipt.TaskVersionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSubmissionTask
		}
		if err != nil {
			return fmt.Errorf("resolve task for submission: %w", err)
		}

		// Different request keys still serialize when they refer to the same active run.
		fingerprint := fmt.Sprintf("judge:active:%d:%d:%d:%x", p.UserID, receipt.TaskVersionID, p.ExecutionProfileID, sourceHash)
		if _, err := tx.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended($1, 1))", fingerprint); err != nil {
			return fmt.Errorf("lock active submission fingerprint: %w", err)
		}

		err = tx.QueryRow(ctx, `
			select id from submissions
			where user_id = $1 and task_version_id = $2 and execution_profile_id = $3
				and source_sha256 = $4 and source_code = $5 and status in ('queued', 'running')
			order by created_at, id
			limit 1
		`, p.UserID, receipt.TaskVersionID, p.ExecutionProfileID, sourceHash[:], p.SourceCode).Scan(&id)
		created := errors.Is(err, pgx.ErrNoRows)
		if created {
			err = tx.QueryRow(ctx, `
				insert into submissions (user_id, task_version_id, execution_profile_id, source_sha256, source_code, group_id)
                select id, $2, $3, $4, $5, group_id from users where id = $1
				returning id
			`, p.UserID, receipt.TaskVersionID, p.ExecutionProfileID, sourceHash[:], p.SourceCode).Scan(&id)
			if err != nil {
				return fmt.Errorf("insert submission: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("find active submission: %w", err)
		}

		if _, err := tx.Exec(ctx, `
			insert into submission_requests (user_id, idempotency_key, request_hash, submission_id, expires_at)
			values ($1, $2, $3, $4, now() + interval '24 hours')
		`, p.UserID, p.IdempotencyKey, requestHash[:], id); err != nil {
			return fmt.Errorf("insert submission request: %w", err)
		}
		if created {
			if _, err := tx.Exec(ctx, `
				insert into outbox_events (submission_id, event_type, payload)
				values ($1::uuid, 'submission.created', jsonb_build_object('submission_id', $1::uuid))
			`, id); err != nil {
				return fmt.Errorf("insert submission event: %w", err)
			}
		}
		receipt.ID = id.String()
		return nil
	})
	if err != nil {
		return SubmissionReceipt{}, err
	}
	return receipt, nil
}
