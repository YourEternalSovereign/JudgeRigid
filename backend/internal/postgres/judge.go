package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type JudgeTestCase struct {
	ID              int64
	Position        int32
	Input           []byte
	ExpectedOutputs [][]byte
	ComparisonKind  string
}

type JudgeTask struct {
	SubmissionKind   string
	GraderSource     *string
	CheckerKind      string
	TimeLimitMS      int32
	MemoryLimitBytes int64
	OutputLimitBytes int64
	TestCases        []JudgeTestCase
}

func LoadJudgeTask(ctx context.Context, pool *pgxpool.Pool, taskVersionID int64) (JudgeTask, error) {
	const versionQuery = `
		select submission_kind, grader_source, checker_kind,
		       time_limit_ms, memory_limit_bytes, output_limit_bytes
		from task_versions
		where id = $1
	`
	const testsQuery = `
		select id, position, input, expected_outputs, comparison_kind
		from test_cases
		where task_version_id = $1
		order by position
	`

	var task JudgeTask
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, pool, opts, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, versionQuery, taskVersionID).Scan(
			&task.SubmissionKind, &task.GraderSource, &task.CheckerKind,
			&task.TimeLimitMS, &task.MemoryLimitBytes, &task.OutputLimitBytes,
		)
		if err != nil {
			return fmt.Errorf("read task version: %w", err)
		}

		rows, err := tx.Query(ctx, testsQuery, taskVersionID)
		if err != nil {
			return fmt.Errorf("query test cases: %w", err)
		}
		tests, err := pgx.CollectRows(rows, pgx.RowToStructByName[JudgeTestCase])
		if err != nil {
			return fmt.Errorf("read test cases: %w", err)
		}
		if len(tests) == 0 {
			return errors.New("task version has no test cases")
		}

		task.TestCases = tests
		return nil
	})
	if err != nil {
		return JudgeTask{}, fmt.Errorf("load task version %d for judging: %w", taskVersionID, err)
	}
	return task, nil
}
