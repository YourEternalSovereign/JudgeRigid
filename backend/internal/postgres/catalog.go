package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrTopicNotFound = errors.New("topic not found")
	ErrTaskNotFound  = errors.New("task not found")
)

type Topic struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
}
type TaskSummary struct {
	JudgeAvailable bool   `json:"judge_available"`
	Slug           string `json:"slug"`
	Title          string `json:"title"`
}
type TaskExample struct {
	Input          string `json:"input"`
	ExpectedOutput string `json:"expected_output"`
}
type TaskDetails struct {
	JudgeAvailable    bool          `json:"judge_available"`
	ConditionImageSrc *string       `json:"condition_image_src,omitempty"`
	ConditionImageAlt *string       `json:"condition_image_alt,omitempty"`
	Slug              string        `json:"slug"`
	Title             string        `json:"title"`
	Statement         string        `json:"statement"`
	Version           int32         `json:"version"`
	SubmissionKind    string        `json:"submission_kind"`
	FunctionSignature *string       `json:"function_signature"`
	TimeLimitMS       int32         `json:"time_limit_ms"`
	MemoryLimitBytes  int64         `json:"memory_limit_bytes"`
	OutputLimitBytes  int64         `json:"output_limit_bytes"`
	Examples          []TaskExample `json:"examples"`
}

func ListTopics(ctx context.Context, pool *pgxpool.Pool) ([]Topic, error) {
	const query = `
		select slug, title, description from topics where archived_at is null
		order by sort_order, id
	`
	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query topics: %w", err)
	}
	topics, err := pgx.CollectRows(rows, pgx.RowToStructByName[Topic])
	if err != nil {
		return nil, fmt.Errorf("read topics: %w", err)
	}
	return topics, err
}

func ListTopicTasks(ctx context.Context, pool *pgxpool.Pool, topicSlug string) ([]TaskSummary, error) {
	const query = `
		select task.id is not null, coalesce(task.slug, ''), coalesce(version.title, ''),
		       coalesce(version.submission_kind = 'program' and exists (
		           select 1 from test_cases where task_version_id = version.id
		       ), false)
		from topics as topic
		left join (
			tasks as task
			join task_versions as version
				on version.id = task.published_version_id
				and version.published_at is not null
		) on task.topic_id = topic.id and task.archived_at is null
		where topic.slug = $1 and topic.archived_at is null
		order by task.sort_order, task.id
	`
	rows, err := pool.Query(ctx, query, topicSlug)
	if err != nil {
		return nil, fmt.Errorf("query topic tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]TaskSummary, 0)
	topicExists := false

	for rows.Next() {
		var (
			hasTask bool
			task    TaskSummary
		)
		if err := rows.Scan(&hasTask, &task.Slug, &task.Title, &task.JudgeAvailable); err != nil {
			return nil, fmt.Errorf("read topic task: %w", err)
		}
		topicExists = true
		if hasTask {
			tasks = append(tasks, task)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read topic tasks: %w", err)
	}
	if !topicExists {
		return nil, ErrTopicNotFound
	}
	return tasks, nil
}

func GetTask(ctx context.Context, pool *pgxpool.Pool, slug string) (TaskDetails, error) {
	const query = `
		select task.slug, version.title, version.statement, version.version,
		       version.submission_kind, version.function_signature,
		       version.condition_image_src, version.condition_image_alt,
		       version.submission_kind = 'program' and exists (
		           select 1 from test_cases where task_version_id = version.id
		       ),
		       version.time_limit_ms, version.memory_limit_bytes, version.output_limit_bytes,
		       coalesce((
		           select json_agg(
		               json_build_object('input', example.input, 'expected_output', example.expected_output)
		               order by example.position
		           )
		           from task_examples AS example
		           where example.task_version_id = version.id
		       ), '[]'::json)
		from tasks AS task
		join task_versions AS version ON version.id = task.published_version_id
		where task.slug = $1 and task.archived_at is null and version.published_at is not null
	`
	var task TaskDetails
	err := pool.QueryRow(ctx, query, slug).Scan(
		&task.Slug, &task.Title, &task.Statement, &task.Version,
		&task.SubmissionKind, &task.FunctionSignature,
		&task.ConditionImageSrc, &task.ConditionImageAlt, &task.JudgeAvailable,
		&task.TimeLimitMS, &task.MemoryLimitBytes, &task.OutputLimitBytes, &task.Examples,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return TaskDetails{}, ErrTaskNotFound
	}
	if err != nil {
		return TaskDetails{}, fmt.Errorf("get task: %w", err)
	}
	return task, nil
}
