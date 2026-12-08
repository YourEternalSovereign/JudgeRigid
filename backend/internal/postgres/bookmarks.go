package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Bookmark struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

func ListBookmarks(ctx context.Context, pool *pgxpool.Pool, userID int64) ([]Bookmark, error) {
	rows, err := pool.Query(ctx, `
		select t.slug, v.title from task_bookmarks b join tasks t on b.task_id = t.id
		join task_versions v on v.id = t.published_version_id
		where b.user_id = $1 and t.archived_at is null and v.published_at is not null
		order by b.created_at desc, b.task_id desc
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Bookmark])
}

func SaveBookmark(ctx context.Context, pool *pgxpool.Pool, userID int64, slug string) error {
	var found bool
	err := pool.QueryRow(ctx, `
		with task as (
			select t.id from tasks t join task_versions v on v.id = t.published_version_id
			where t.slug = $2 and t.archived_at is null and v.published_at is not null
		), saved as (
			insert into task_bookmarks (user_id, task_id) select $1, id from task on conflict do nothing
		)
		select exists (select 1 from task)
	`, userID, slug).Scan(&found)
	if err == nil && !found {
		return ErrTaskNotFound
	}
	return err
}

func DeleteBookmark(ctx context.Context, pool *pgxpool.Pool, userID int64, slug string) error {
	_, err := pool.Exec(ctx, `delete from task_bookmarks b using tasks t
		where b.task_id = t.id and b.user_id = $1 and t.slug = $2`, userID, slug)
	return err
}
