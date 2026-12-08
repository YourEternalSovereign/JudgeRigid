package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var adminSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
var errAdminInput = errors.New("invalid request")
var errAdminForbidden = errors.New("forbidden")

type staffUser struct {
	id    int64
	admin bool
}

func RegisterAdminRoutes(mux *http.ServeMux, pool *pgxpool.Pool, proxy netip.Addr) {
	route := func(pattern string, fn func(context.Context, staffUser, *http.Request, http.ResponseWriter) (any, error)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			fingerprint, ok := staffFingerprint(r, proxy)
			if !ok {
				http.Error(w, "client certificate required", http.StatusForbidden)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
			defer cancel()
			id, ok := authorizeSubmission(ctx, w, r, pool)
			if !ok {
				return
			}
			staff := staffUser{id: id}
			err := pool.QueryRow(ctx, `
                select u.role = 'admin' from users u join staff_certificates c on c.user_id = u.id
                where u.id = $1 and c.fingerprint = $2 and c.revoked_at is null and
                (u.role = 'admin' or exists (select 1 from academic_groups g where g.reviewer_id = u.id))
            `, id, fingerprint[:]).Scan(&staff.admin)
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "staff access denied", http.StatusForbidden)
				return
			}
			if err != nil {
				writeWorkspaceError(ctx, w, err)
				return
			}
			result, err := fn(ctx, staff, r, w)
			switch {
			case errors.Is(err, errAdminInput):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.Is(err, errAdminForbidden):
				http.Error(w, err.Error(), http.StatusForbidden)
			case errors.Is(err, pgx.ErrNoRows), errors.Is(err, postgres.ErrTaskNotFound),
				errors.Is(err, postgres.ErrTopicNotFound), errors.Is(err, postgres.ErrSubmissionNotFound):
				http.Error(w, "record not found", http.StatusNotFound)
			case errors.Is(err, postgres.ErrCatalogConflict):
				http.Error(w, err.Error(), http.StatusConflict)
			case err != nil:
				writeWorkspaceError(ctx, w, err)
			case result == nil:
				w.WriteHeader(http.StatusNoContent)
			default:
				writeWorkspaceJSON(w, result)
			}
		})
	}
	registerGroupManagement(route, pool)
	type staffGroup struct {
		academicGroup
		Reviewer      string `json:"reviewer"`
		ReviewerEmail string `json:"reviewer_email,omitempty"`
	}
	route("GET /admin/groups", func(ctx context.Context, s staffUser, _ *http.Request, _ http.ResponseWriter) (any, error) {
		rows, err := pool.Query(ctx, `select g.id, g.course, g.name, u.username as reviewer, case when $1 then u.email else '' end
            from academic_groups g join users u on u.id = g.reviewer_id
            where $1 or g.reviewer_id = $2 order by g.course, g.name`, s.admin, s.id)
		if err != nil {
			return nil, err
		}
		groups := make([]staffGroup, 0)
		defer rows.Close()
		for rows.Next() {
			var group staffGroup
			if err := rows.Scan(&group.ID, &group.Course, &group.Name, &group.Reviewer, &group.ReviewerEmail); err != nil {
				return nil, err
			}
			groups = append(groups, group)
		}
		return groups, rows.Err()
	})
	route("GET /admin/groups/{id}/members", func(ctx context.Context, s staffUser, r *http.Request, _ http.ResponseWriter) (any, error) {
		groupID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || groupID < 1 {
			return nil, errAdminInput
		}
		rows, err := pool.Query(ctx, `
            select u.id, u.username, u.email, count(sub.id), count(sub.id) filter (where sub.verdict = 'accepted')
            from academic_groups g
            left join users u on u.group_id = g.id
            left join submissions sub on sub.user_id = u.id and sub.group_id = g.id
            where g.id = $1 and ($2 or g.reviewer_id = $3)
            group by u.id order by u.username, u.id
        `, groupID, s.admin, s.id)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		type member struct {
			ID          int64  `json:"id"`
			Email       string `json:"email"`
			Username    string `json:"username"`
			Submissions int64  `json:"submissions"`
			Accepted    int64  `json:"accepted"`
		}
		members := make([]member, 0)
		found := false
		for rows.Next() {
			found = true
			var id *int64
			var username, email *string
			var m member
			if err := rows.Scan(&id, &username, &email, &m.Submissions, &m.Accepted); err != nil {
				return nil, err
			}
			if id != nil {
				m.ID, m.Username, m.Email = *id, *username, *email
				members = append(members, m)
			}
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		if !found {
			return nil, pgx.ErrNoRows
		}
		return members, nil
	})
	route("GET /admin/me", func(_ context.Context, s staffUser, _ *http.Request, _ http.ResponseWriter) (any, error) {
		return map[string]bool{"admin": s.admin}, nil
	})
	route("PUT /admin/groups", func(ctx context.Context, s staffUser, r *http.Request, w http.ResponseWriter) (any, error) {
		if !s.admin {
			return nil, errAdminForbidden
		}
		var group staffGroup
		if !decodeAdmin(w, r, &group) {
			return nil, errAdminInput
		}
		group.Name = strings.TrimSpace(group.Name)
		email, valid := normalizeEmail(group.ReviewerEmail)
		if group.ID < 0 || group.Course < 1 || group.Course > 6 || !validAdminText(group.Name, 80) || !valid {
			return nil, errAdminInput
		}
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			var reviewerID int64
			if err := tx.QueryRow(ctx, `select id, username, email from users where lower(email collate "C") = $1
                and email_verified_at is not null`, email).Scan(&reviewerID, &group.Reviewer, &group.ReviewerEmail); err != nil {
				return err
			}
			if group.ID == 0 {
				err := tx.QueryRow(ctx, `insert into academic_groups (course, name, reviewer_id)
                    values ($1,$2,$3) on conflict do nothing returning id`, group.Course, group.Name, reviewerID).Scan(&group.ID)
				if errors.Is(err, pgx.ErrNoRows) {
					return postgres.ErrCatalogConflict
				}
				if err != nil {
					return err
				}
			} else {
				tag, err := tx.Exec(ctx, `update academic_groups set reviewer_id = $2 where id = $1 and course = $3 and name = $4`,
					group.ID, reviewerID, group.Course, group.Name)
				if err != nil {
					return err
				}
				if tag.RowsAffected() != 1 {
					return pgx.ErrNoRows
				}
			}
			return postgres.WriteAdminAudit(ctx, tx, s.id, "assign", "group", strconv.FormatInt(group.ID, 10))
		})
		return group, err
	})
	route("GET /admin/certificates", func(ctx context.Context, s staffUser, _ *http.Request, _ http.ResponseWriter) (any, error) {
		if !s.admin {
			return nil, errAdminForbidden
		}
		rows, err := pool.Query(ctx, `select u.username, u.email, encode(c.fingerprint, 'hex') as fingerprint
            from staff_certificates c join users u on u.id = c.user_id
            where c.revoked_at is null order by u.username, c.fingerprint`)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowToStructByName[staffCertificate])
	})
	route("PUT /admin/certificates", func(ctx context.Context, s staffUser, r *http.Request, w http.ResponseWriter) (any, error) {
		if !s.admin {
			return nil, errAdminForbidden
		}
		var req struct {
			Email       string `json:"email"`
			Certificate []byte `json:"certificate"`
			Fingerprint string `json:"fingerprint"`
			Revoke      bool   `json:"revoke"`
		}
		if !decodeAdmin(w, r, &req) {
			return nil, errAdminInput
		}
		email, valid := normalizeEmail(req.Email)
		if !valid {
			return nil, errAdminInput
		}
		var fingerprint []byte
		switch {
		case len(req.Certificate) > 0 && req.Fingerprint == "" && !req.Revoke:
			cert, err := parseStaffCertificate(req.Certificate)
			if err != nil || cert.IsCA || !certValidNow(cert) || !slices.Contains(cert.ExtKeyUsage, x509.ExtKeyUsageClientAuth) {
				return nil, errAdminInput
			}
			sum := sha256.Sum256(cert.Raw)
			fingerprint = sum[:]
		case len(req.Certificate) == 0:
			decoded, err := hex.DecodeString(strings.ReplaceAll(strings.TrimSpace(req.Fingerprint), ":", ""))
			if err != nil || len(decoded) != sha256.Size {
				return nil, errAdminInput
			}
			fingerprint = decoded
		default:
			return nil, errAdminInput
		}
		entry := staffCertificate{Fingerprint: hex.EncodeToString(fingerprint)}
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			var owner int64
			err := tx.QueryRow(ctx, `select u.id, u.username, u.email from users u where lower(u.email collate "C") = $1
                and ($2 or u.role = 'admin' or exists (select 1 from academic_groups where reviewer_id = u.id))`, email, req.Revoke).
				Scan(&owner, &entry.Username, &entry.Email)
			if err != nil {
				return err
			}
			action, sql := "enroll", `insert into staff_certificates (fingerprint, user_id) values ($1,$2)
                on conflict (fingerprint) do update set revoked_at = null where staff_certificates.user_id = excluded.user_id`
			if req.Revoke {
				action = "revoke"
				sql = "update staff_certificates set revoked_at = now() where fingerprint = $1 and user_id = $2 and revoked_at is null"
			}
			tag, err := tx.Exec(ctx, sql, fingerprint, owner)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return postgres.ErrCatalogConflict
			}
			return postgres.WriteAdminAudit(ctx, tx, s.id, action, "certificate", entry.Fingerprint)
		})
		if len(req.Certificate) == 0 {
			return nil, err
		}
		return entry, err
	})
	route("GET /admin/submissions", func(ctx context.Context, s staffUser, r *http.Request, _ http.ResponseWriter) (any, error) {
		var before pgtype.UUID
		if v := r.URL.Query().Get("before"); v != "" && before.Scan(v) != nil {
			return nil, errAdminInput
		}
		var groupID int64
		if v := r.URL.Query().Get("group"); v != "" {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n < 1 {
				return nil, errAdminInput
			}
			groupID = n
		}
		category := r.URL.Query().Get("category")
		switch category {
		case "", "accepted", "failed", "pending", "cancelled":
		default:
			return nil, errAdminInput
		}
		topic := r.URL.Query().Get("topic")
		if topic != "" && !validAdminSlug(topic) {
			return nil, errAdminInput
		}
		task := r.URL.Query().Get("task")
		student := strings.TrimSpace(r.URL.Query().Get("student"))
		if (task != "" && !validAdminSlug(task)) || (student != "" && !validAdminText(student, 254)) {
			return nil, errAdminInput
		}
		rows, err := pool.Query(ctx, `select s.id::text, u.username, u.email, coalesce(g.name, ''), coalesce(g.course, 0),
                v.title, s.status, s.verdict, s.created_at, s.finished_at, `+postgres.SubmissionPhaseSQL+`
            from submissions s join users u on u.id = s.user_id join task_versions v on v.id = s.task_version_id
            join tasks t on t.id = v.task_id join topics topic on topic.id = t.topic_id
            left join submission_attempts a on a.id = s.current_attempt_id
            left join academic_groups g on g.id = s.group_id
            where ($1 or g.reviewer_id = $2) and ($3::uuid is null or s.id < $3)
                and ($4::bigint = 0 or s.group_id = $4)
                and ($5::text = '' or
                    ($5 = 'accepted' and s.verdict = 'accepted') or
                    ($5 = 'failed' and (s.status = 'failed' or (s.status = 'finished' and s.verdict <> 'accepted'))) or
                    ($5 = 'pending' and s.status in ('queued', 'running')) or
                    ($5 = 'cancelled' and s.status = 'cancelled'))
                and ($6::text = '' or topic.slug = $6)
                and ($7::text = '' or t.slug = $7)
                and ($8::text = '' or strpos(lower(u.username), lower($8)) > 0 or strpos(lower(u.email), lower($8)) > 0)
            order by s.id desc limit 50`, s.admin, s.id, before, groupID, category, topic, task, student)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, func(row pgx.CollectableRow) (adminSubmission, error) {
			var item adminSubmission
			err := row.Scan(&item.ID, &item.Username, &item.Email, &item.Group, &item.Course, &item.TaskTitle, &item.Status, &item.Verdict, &item.CreatedAt, &item.FinishedAt, &item.Phase)
			return item, err
		})
	})
	route("GET /admin/submissions/{id}", func(ctx context.Context, s staffUser, r *http.Request, _ http.ResponseWriter) (any, error) {
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			return nil, errAdminInput
		}
		var owner int64
		var source string
		err := pool.QueryRow(ctx, `select sub.user_id, sub.source_code from submissions sub
            left join academic_groups g on g.id = sub.group_id where sub.id = $1 and ($2 or g.reviewer_id = $3)`,
			id, s.admin, s.id).Scan(&owner, &source)
		if err != nil {
			return nil, err
		}
		result, err := postgres.ReadStaffSubmission(ctx, pool, owner, id)
		return struct {
			postgres.SubmissionResult
			Source string `json:"source"`
		}{result, source}, err
	})
	route("GET /admin/tasks/{slug}", func(ctx context.Context, _ staffUser, r *http.Request, _ http.ResponseWriter) (any, error) {
		return postgres.GetAdminTask(ctx, pool, r.PathValue("slug"))
	})
	route("PUT /admin/tasks", func(ctx context.Context, s staffUser, r *http.Request, w http.ResponseWriter) (any, error) {
		var task postgres.AdminTask
		if !decodeAdmin(w, r, &task) || !validAdminTask(task) {
			return nil, errAdminInput
		}
		return nil, postgres.PublishAdminTask(ctx, pool, s.id, task)
	})
	route("PUT /admin/topics", func(ctx context.Context, s staffUser, r *http.Request, w http.ResponseWriter) (any, error) {
		var req struct {
			postgres.Topic
			Create bool `json:"create"`
		}
		if !decodeAdmin(w, r, &req) || !validAdminSlug(req.Slug) || !validAdminText(req.Title, 160) ||
			utf8.RuneCountInString(req.Description) > 3000 || strings.ContainsRune(req.Description, 0) {
			return nil, errAdminInput
		}
		return nil, postgres.SaveAdminTopic(ctx, pool, s.id, req.Topic, req.Create)
	})
	route("DELETE /admin/topics/{slug}", func(ctx context.Context, s staffUser, r *http.Request, _ http.ResponseWriter) (any, error) {
		return nil, postgres.ArchiveAdminTopic(ctx, pool, s.id, r.PathValue("slug"))
	})
}

type adminSubmission struct {
	Email      string     `json:"email"`
	ID         string     `json:"id"`
	Username   string     `json:"username"`
	Group      string     `json:"group"`
	Course     int        `json:"course"`
	TaskTitle  string     `json:"task_title"`
	Status     string     `json:"status"`
	Phase      *string    `json:"phase,omitempty"`
	Verdict    *string    `json:"verdict"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

func staffFingerprint(r *http.Request, proxy netip.Addr) ([32]byte, bool) {
	var zero [32]byte
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	headers := r.Header.Values("X-Judge-Client-Certificate")
	if err != nil || !proxy.IsValid() || peer.Addr().Unmap() != proxy.Unmap() || len(headers) != 1 {
		return zero, false
	}
	encoded, err := url.PathUnescape(headers[0])
	if err != nil {
		return zero, false
	}
	cert, err := parseStaffCertificate([]byte(encoded))
	if err != nil || !certValidNow(cert) {
		return zero, false
	}
	return sha256.Sum256(cert.Raw), true
}

type staffCertificate struct {
	Email       string `json:"email"`
	Username    string `json:"username"`
	Fingerprint string `json:"fingerprint"`
}

func parseStaffCertificate(data []byte) (*x509.Certificate, error) {
	const maxCertificateSize = 16 << 10
	if len(data) == 0 || len(data) > maxCertificateSize {
		return nil, errAdminInput
	}
	if trimmed := bytes.TrimSpace(data); bytes.HasPrefix(trimmed, []byte("-----BEGIN CERTIFICATE-----")) {
		block, rest := pem.Decode(trimmed)
		if block == nil || block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 {
			return nil, errAdminInput
		}
		data = block.Bytes
	}
	return x509.ParseCertificate(data)
}

func certValidNow(cert *x509.Certificate) bool {
	now := time.Now()
	return !now.Before(cert.NotBefore) && !now.After(cert.NotAfter)
}

func decodeAdmin(w http.ResponseWriter, r *http.Request, dest any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
	decoder.DisallowUnknownFields()
	return decoder.Decode(dest) == nil && decoder.Decode(new(json.RawMessage)) == io.EOF
}

func validAdminSlug(s string) bool { return len(s) <= 64 && adminSlug.MatchString(s) }

func validAdminText(s string, limit int) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= limit && !strings.ContainsRune(s, 0)
}

func validAdminTask(t postgres.AdminTask) bool {
	if !validAdminSlug(t.Slug) || !validAdminSlug(t.Topic) || !validAdminText(t.Title, 160) ||
		!validAdminText(t.Statement, 32000) || t.Version < 0 ||
		t.TimeLimitMS < 1 || t.TimeLimitMS > 5000 || t.MemoryLimitBytes < 16<<20 || t.MemoryLimitBytes > 512<<20 ||
		t.OutputLimitBytes < 1 || t.OutputLimitBytes > 1<<20 || len(t.Examples) > 30 || len(t.Tests) > 100 {
		return false
	}
	validIO := func(s string) bool { return len(s) <= 64<<10 && !strings.ContainsRune(s, 0) }
	for _, e := range t.Examples {
		if !validIO(e.Input) || !validIO(e.ExpectedOutput) {
			return false
		}
	}
	for _, test := range t.Tests {
		switch test.Comparison {
		case "exact", "text_equals_folded", "text_contains_folded", "numeric_sequence", "numeric_multiset":
		default:
			return false
		}
		if len(test.ExpectedOutputs) < 1 || len(test.ExpectedOutputs) > 12 || !validIO(test.Input) {
			return false
		}
		for _, output := range test.ExpectedOutputs {
			if !validIO(output) {
				return false
			}
		}
	}
	return true
}
