package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type JudgeSubmission struct {
	Source             []byte
	TaskVersionID      int64
	ExecutionProfileID int64
}

func LoadJudgeSubmission(ctx context.Context, pool *pgxpool.Pool, submissionID string) (JudgeSubmission, error) {
	var id pgtype.UUID
	if err := id.Scan(submissionID); err != nil {
		return JudgeSubmission{}, fmt.Errorf("invalid submission UUID: %w", err)
	}
	const query = `
		select source_code, task_version_id, execution_profile_id from submissions
		where id = $1
	`
	var submission JudgeSubmission
	err := pool.QueryRow(ctx, query, id).Scan(&submission.Source, &submission.TaskVersionID, &submission.ExecutionProfileID)
	if err != nil {
		return JudgeSubmission{}, fmt.Errorf("load submission %s: %w", submissionID, err)
	}
	return submission, nil
}
