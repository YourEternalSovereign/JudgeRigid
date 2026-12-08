package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrCatalogConflict = errors.New("catalog entry changed or already exists")

type AdminTest struct {
	Input           string   `json:"input"`
	ExpectedOutputs []string `json:"expected_outputs"`
	Comparison      string   `json:"comparison"`
}

type AdminTask struct {
	Slug             string        `json:"slug"`
	Topic            string        `json:"topic"`
	Title            string        `json:"title"`
	Statement        string        `json:"statement"`
	Version          int32         `json:"version"`
	TimeLimitMS      int32         `json:"time_limit_ms"`
	MemoryLimitBytes int64         `json:"memory_limit_bytes"`
	OutputLimitBytes int64         `json:"output_limit_bytes"`
	Examples         []TaskExample `json:"examples"`
	Tests            []AdminTest   `json:"tests"`
}

func GetAdminTask(ctx context.Context, pool *pgxpool.Pool, slug string) (AdminTask, error) {
	var task AdminTask
	err := pool.QueryRow(ctx, `
        select t.slug, topic.slug, v.title, v.statement, v.version,
            v.time_limit_ms, v.memory_limit_bytes, v.output_limit_bytes,
            coalesce((select jsonb_agg(jsonb_build_object('input', e.input, 'expected_output', e.expected_output)
                order by e.position) from task_examples e where e.task_version_id = v.id), '[]'::jsonb),
            coalesce((select jsonb_agg(jsonb_build_object('input', convert_from(c.input, 'UTF8'), 'comparison', c.comparison_kind,
                'expected_outputs', array(select convert_from(o, 'UTF8') from unnest(c.expected_outputs) o))
                order by c.position) from test_cases c where c.task_version_id = v.id), '[]'::jsonb)
        from tasks t join topics topic on topic.id = t.topic_id join task_versions v on v.id = t.published_version_id
        where t.slug = $1 and t.archived_at is null and topic.archived_at is null and v.submission_kind = 'program'
    `, slug).Scan(&task.Slug, &task.Topic, &task.Title, &task.Statement, &task.Version, &task.TimeLimitMS,
		&task.MemoryLimitBytes, &task.OutputLimitBytes, &task.Examples, &task.Tests)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrTaskNotFound
	}
	return task, err
}

func PublishAdminTask(ctx context.Context, pool *pgxpool.Pool, actorID int64, task AdminTask) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var topicID, taskID, versionID int64
		err := tx.QueryRow(ctx, "select id from topics where slug = $1 and archived_at is null for share", task.Topic).Scan(&topicID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTopicNotFound
		}
		if err != nil {
			return err
		}
		if task.Version == 0 {
			err = tx.QueryRow(ctx, `insert into tasks (topic_id, slug, sort_order) values ($1,$2,1000)
                on conflict do nothing returning id`, topicID, task.Slug).Scan(&taskID)
		} else {
			err = tx.QueryRow(ctx, `select t.id from tasks t join task_versions v on v.id = t.published_version_id
                where t.slug = $1 and v.version = $2 and v.submission_kind = 'program'
                and t.archived_at is null for update of t`, task.Slug, task.Version).Scan(&taskID)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCatalogConflict
		}
		if err != nil {
			return err
		}

		// Pin existing submissions to their original version and retain its illustration.
		err = tx.QueryRow(ctx, `insert into task_versions
            (task_id, version, title, statement, submission_kind, checker_kind, time_limit_ms, memory_limit_bytes,
            output_limit_bytes, published_at, condition_image_src, condition_image_alt)
            select t.id, coalesce((select max(version) from task_versions where task_id = t.id), 0) + 1,
                $2, $3, 'program', 'alic_iotest_v1', $4, $5, $6, now(), v.condition_image_src, v.condition_image_alt
            from tasks t left join task_versions v on v.id = t.published_version_id where t.id = $1 returning id
        `, taskID, task.Title, task.Statement, task.TimeLimitMS, task.MemoryLimitBytes, task.OutputLimitBytes).Scan(&versionID)
		if err != nil {
			return err
		}
		batch := &pgx.Batch{}
		for i, example := range task.Examples {
			batch.Queue("insert into task_examples values ($1,$2,$3,$4)", versionID, i+1, example.Input, example.ExpectedOutput)
		}
		for i, test := range task.Tests {
			outputs := make([][]byte, 0, len(test.ExpectedOutputs))
			for _, output := range test.ExpectedOutputs {
				outputs = append(outputs, []byte(output))
			}
			batch.Queue(`insert into test_cases (task_version_id, position, input, expected_outputs, comparison_kind)
                values ($1,$2,$3,$4,$5)`, versionID, i+1, []byte(test.Input), outputs, test.Comparison)
		}
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "update tasks set published_version_id = $1, topic_id = $2 where id = $3", versionID, topicID, taskID); err != nil {
			return err
		}
		return WriteAdminAudit(ctx, tx, actorID, "publish", "task", task.Slug)
	})
}

func SaveAdminTopic(ctx context.Context, pool *pgxpool.Pool, actorID int64, topic Topic, create bool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		sql := "update topics set title = $2, description = $3 where slug = $1 and archived_at is null"
		if create {
			sql = "insert into topics (slug, title, description, sort_order) values ($1,$2,$3,1000) on conflict do nothing"
		}
		tag, err := tx.Exec(ctx, sql, topic.Slug, topic.Title, topic.Description)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrCatalogConflict
		}
		return WriteAdminAudit(ctx, tx, actorID, "save", "topic", topic.Slug)
	})
}

func ArchiveAdminTopic(ctx context.Context, pool *pgxpool.Pool, actorID int64, slug string) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, "update topics set archived_at = now() where slug = $1 and archived_at is null returning id", slug).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTopicNotFound
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "update tasks set archived_at = now() where topic_id = $1 and archived_at is null", id); err != nil {
			return err
		}
		return WriteAdminAudit(ctx, tx, actorID, "archive", "topic", slug)
	})
}

func WriteAdminAudit(ctx context.Context, tx pgx.Tx, actorID int64, action, entity, id string) error {
	_, err := tx.Exec(ctx, "insert into audit_log (actor_user_id, action, entity_type, entity_id) values ($1,$2,$3,$4)",
		actorID, action, entity, id)
	return err
}
