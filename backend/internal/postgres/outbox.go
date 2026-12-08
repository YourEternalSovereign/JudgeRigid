package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubmissionEvent struct {
	ID            string
	SubmissionID  string
	Type          string
	SchemaVersion int32
	Payload       []byte
}

// PublishNextSubmissionEvent retries stale unconsumed events with their original identity.
func PublishNextSubmissionEvent(ctx context.Context, pool *pgxpool.Pool,
	publish func(context.Context, SubmissionEvent) error,
) (SubmissionEvent, bool, error) {
	var event SubmissionEvent
	err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		var id pgtype.UUID
		err := tx.QueryRow(ctx, `
			select e.id, e.submission_id::text, e.event_type, e.schema_version, e.payload
			from outbox_events e join submissions s on s.id = e.submission_id
			where e.event_type = 'submission.created' and s.dispatched_at is null and s.status = 'queued'
			  and (e.published_at is null or e.published_at <= statement_timestamp() - interval '30 seconds')
			order by coalesce(e.published_at, e.created_at), e.id
			limit 1
			for update of e skip locked
		`).Scan(&id, &event.SubmissionID, &event.Type, &event.SchemaVersion, &event.Payload)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read pending submission event: %w", err)
		}
		event.ID = id.String()
		if err := publish(ctx, event); err != nil {
			return fmt.Errorf("publish submission event %s: %w", event.ID, err)
		}
		if _, err := tx.Exec(ctx, `
			update outbox_events set published_at = now() where id = $1
		`, id); err != nil {
			return fmt.Errorf("mark submission event %s published: %w", event.ID, err)
		}
		return nil
	})
	if err != nil {
		return SubmissionEvent{}, false, err
	}
	return event, event.ID != "", nil
}
