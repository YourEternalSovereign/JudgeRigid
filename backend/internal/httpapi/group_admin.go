package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type adminRoute func(string, func(context.Context, staffUser, *http.Request, http.ResponseWriter) (any, error))

func registerGroupManagement(route adminRoute, pool *pgxpool.Pool) {
	route("PUT /admin/groups/{id}/members", func(ctx context.Context, staff staffUser, r *http.Request, w http.ResponseWriter) (any, error) {
		group, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || group < 1 {
			return nil, errAdminInput
		}
		var body struct {
			Email  string `json:"email"`
			Remove bool   `json:"remove"`
		}
		if !decodeAdmin(w, r, &body) {
			return nil, errAdminInput
		}
		email, valid := normalizeEmail(body.Email)
		if !valid {
			return nil, errAdminInput
		}
		return nil, pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			var reviewer int64
			if err := tx.QueryRow(ctx, "select reviewer_id from academic_groups where id = $1 for share", group).Scan(&reviewer); err != nil {
				return err
			}
			if !staff.admin && reviewer != staff.id {
				return errAdminForbidden
			}

			var member int64
			var current pgtype.Int8
			if err := tx.QueryRow(ctx, `
				select id, group_id from users
				where lower(email collate "C") = $1 and email_verified_at is not null for update
			`, email).Scan(&member, &current); err != nil {
				return err
			}

			var destination *int64
			action := "member_add"
			switch {
			case body.Remove:
				if !current.Valid || current.Int64 != group {
					return pgx.ErrNoRows
				}
				action = "member_remove"
			case current.Valid && current.Int64 == group:
				return nil
			case current.Valid && !staff.admin:
				return postgres.ErrCatalogConflict
			default:
				destination = &group
			}
			if _, err := tx.Exec(ctx, "update users set group_id = $2 where id = $1", member, destination); err != nil {
				return err
			}
			write := func(id int64, action string) error {
				_, err := tx.Exec(ctx, `
					insert into audit_log (actor_user_id, action, entity_type, entity_id, details)
					values ($1, $2, 'group', $3, jsonb_build_object('member_email', $4::text))
				`, staff.id, action, strconv.FormatInt(id, 10), email)
				return err
			}
			if destination != nil && current.Valid {
				if err := write(current.Int64, "member_remove"); err != nil {
					return err
				}
			}
			return write(group, action)
		})
	})

	route("GET /admin/audit", func(ctx context.Context, staff staffUser, r *http.Request, _ http.ResponseWriter) (any, error) {
		var group int64
		if value := r.URL.Query().Get("group"); value != "" {
			id, err := strconv.ParseInt(value, 10, 64)
			if err != nil || id < 1 {
				return nil, errAdminInput
			}
			group = id
		} else if !staff.admin {
			return nil, errAdminForbidden
		}
		var before int64
		if value := r.URL.Query().Get("before"); value != "" {
			id, err := strconv.ParseInt(value, 10, 64)
			if err != nil || id < 1 {
				return nil, errAdminInput
			}
			before = id
		}
		if group != 0 {
			var allowed bool
			err := pool.QueryRow(ctx, "select $2 or reviewer_id = $3 from academic_groups where id = $1", group, staff.admin, staff.id).Scan(&allowed)
			if err != nil {
				return nil, err
			}
			if !allowed {
				return nil, errAdminForbidden
			}
		}
		type event struct {
			ID        int64     `json:"id"`
			Actor     string    `json:"actor"`
			Action    string    `json:"action"`
			Entity    string    `json:"entity"`
			Target    string    `json:"target"`
			CreatedAt time.Time `json:"created_at"`
		}
		rows, err := pool.Query(ctx, `
			select a.id, u.username as actor, a.action, a.entity_type as entity,
			       coalesce(a.details->>'member_email', a.entity_id) as target, a.created_at
			from audit_log a join users u on u.id = a.actor_user_id
			where ($1::bigint = 0 or (
			    a.entity_type = 'group' and a.entity_id = ($1::bigint)::text and
			    exists (select 1 from academic_groups g where g.id = $1 and ($3 or g.reviewer_id = $4))
			)) and ($2::bigint = 0 or a.id < $2)
			order by a.id desc limit 50
		`, group, before, staff.admin, staff.id)
		if err != nil {
			return nil, err
		}
		events, err := pgx.CollectRows(rows, pgx.RowToStructByName[event])
		if errors.Is(err, pgx.ErrNoRows) {
			return []event{}, nil
		}
		return events, err
	})
}
